package financerecurring

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxOccurrencesPerLease    = 512
	confirmationLeaseDuration = 5 * time.Minute
)

func projectOccurrence(ctx context.Context, db *gorm.DB, row *types.FinanceRecurringOccurrence, bookID string) (*Occurrence, error) {
	var rule types.FinanceRecurringRule
	if err := db.WithContext(ctx).First(&rule, row.RuleID).Error; err != nil {
		return nil, err
	}
	var account model.FinanceAccount
	if err := db.WithContext(ctx).Select("public_id").First(&account, rule.AccountID).Error; err != nil {
		return nil, err
	}
	var category model.FinanceCategory
	if err := db.WithContext(ctx).Select("public_id").First(&category, rule.CategoryID).Error; err != nil {
		return nil, err
	}
	return &Occurrence{ID: row.PublicID, BookID: bookID, RuleID: rule.PublicID, Kind: rule.Kind, Merchant: rule.Merchant, AmountFen: rule.AmountFen, AccountID: account.PublicID, CategoryID: category.PublicID, ScheduledAt: row.ScheduledAt.UTC(), IdempotencyKey: row.IdempotencyKey, Status: row.Status, Version: row.Version, TransactionPublicID: row.TransactionPublicID, ConfirmedBy: row.ConfirmedBy, ConfirmedAt: row.ConfirmedAt, SkippedAt: row.SkippedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}

func occurrenceEndDate(schedule RecurringSchedule) (time.Time, bool) {
	if schedule.EndDate == nil || strings.TrimSpace(*schedule.EndDate) == "" {
		return time.Time{}, false
	}
	loc, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return time.Time{}, false
	}
	value, err := time.ParseInLocation(dateLayout, *schedule.EndDate, loc)
	if err != nil {
		return time.Time{}, false
	}
	return dateOnly(value), true
}

func occurrenceIdempotencyKey(rulePublicID string, scheduledAt time.Time) string {
	return fmt.Sprintf("%s:%s", rulePublicID, scheduledAt.UTC().Format(time.RFC3339Nano))
}

func (r *repository) LeaseDueRecurringRules(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) ([]RecurringRule, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return nil, validation("租约所有者不能为空")
	}
	if !leaseUntil.After(now) {
		return nil, validation("租约到期时间必须晚于当前时间")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	now = now.UTC()
	leaseUntil = leaseUntil.UTC()
	var candidates []types.FinanceRecurringRule
	if err := r.db.WithContext(ctx).
		Where("enabled = ? AND next_occurrence_at IS NOT NULL AND next_occurrence_at <= ? AND (lease_until IS NULL OR lease_until < ?)", true, now, now).
		Order("next_occurrence_at ASC, id ASC").Limit(limit).Find(&candidates).Error; err != nil {
		return nil, err
	}
	result := make([]RecurringRule, 0, len(candidates))
	for i := range candidates {
		updated := r.db.WithContext(ctx).Model(&types.FinanceRecurringRule{}).
			Where("id = ? AND enabled = ? AND next_occurrence_at IS NOT NULL AND next_occurrence_at <= ? AND (lease_until IS NULL OR lease_until < ?)", candidates[i].ID, true, now, now).
			Updates(map[string]any{"lease_owner": owner, "lease_until": leaseUntil, "updated_at": time.Now().UTC()})
		if updated.Error != nil {
			return nil, updated.Error
		}
		if updated.RowsAffected != 1 {
			continue
		}
		candidates[i].LeaseOwner = owner
		candidates[i].LeaseUntil = &leaseUntil
		bookPublicID, err := bookPublicIDByInternalID(ctx, r.db, candidates[i].BookID)
		if err != nil {
			return nil, err
		}
		item, err := projectRecurringRule(ctx, r.db, &candidates[i], bookPublicID)
		if err != nil {
			return nil, err
		}
		result = append(result, *item)
	}
	return result, nil
}

func (r *repository) GeneratePendingOccurrences(ctx context.Context, owner, rulePublicID string, now time.Time) (generated int, err error) {
	owner = strings.TrimSpace(owner)
	if owner == "" || rulePublicID == "" {
		return 0, validation("租约所有者和规则不能为空")
	}
	now = now.UTC()
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rule types.FinanceRecurringRule
		if err := tx.WithContext(ctx).Where("public_id = ?", rulePublicID).First(&rule).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return notFound("周期规则不存在")
			}
			return err
		}
		if !rule.Enabled || rule.NextOccurrenceAt == nil {
			return tx.WithContext(ctx).Model(&rule).Where("lease_owner = ?", owner).Updates(map[string]any{"lease_owner": "", "lease_until": nil, "updated_at": time.Now().UTC()}).Error
		}
		if rule.LeaseOwner != owner || rule.LeaseUntil == nil || !rule.LeaseUntil.After(now) {
			return ErrLeaseLost
		}
		schedule := recurringSchedule(&rule)
		current := rule.NextOccurrenceAt.UTC()
		endDate, hasEndDate := occurrenceEndDate(schedule)
		for !current.After(now) && generated < maxOccurrencesPerLease {
			if hasEndDate && dateOnly(current.In(mustLocation(schedule.Timezone))).After(endDate) {
				current = time.Time{}
				break
			}
			key := occurrenceIdempotencyKey(rule.PublicID, current)
			occurrence := &types.FinanceRecurringOccurrence{PublicID: newPublicID(), BookID: rule.BookID, RuleID: rule.ID, ScheduledAt: current.UTC(), IdempotencyKey: key, Status: OccurrenceStatusPending, Version: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
			result := tx.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(occurrence)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 1 {
				generated++
			}
			next, nextErr := NextOccurrence(schedule, current)
			if nextErr != nil {
				return nextErr
			}
			if next.IsZero() {
				current = time.Time{}
				break
			}
			if !next.After(current) {
				return fmt.Errorf("recurring schedule did not advance")
			}
			current = next.UTC()
		}
		var nextPointer *time.Time
		if !current.IsZero() {
			nextPointer = &current
		}
		updated := tx.WithContext(ctx).Model(&rule).Where("id = ? AND lease_owner = ?", rule.ID, owner).Updates(map[string]any{"next_occurrence_at": nextPointer, "lease_owner": "", "lease_until": nil, "updated_at": time.Now().UTC()})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrLeaseLost
		}
		return nil
	})
	return generated, err
}

func mustLocation(timezone string) *time.Location {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

func validateOccurrenceStatus(status string) error {
	if status != "" && status != OccurrenceStatusPending && status != OccurrenceStatusConfirming && status != OccurrenceStatusConfirmed && status != OccurrenceStatusSkipped {
		return validation("occurrence 状态无效")
	}
	return nil
}

func canTransitionOccurrenceStatus(from, to string) bool {
	switch from {
	case OccurrenceStatusPending:
		return to == OccurrenceStatusConfirming || to == OccurrenceStatusSkipped
	case OccurrenceStatusConfirming:
		return to == OccurrenceStatusPending || to == OccurrenceStatusConfirmed
	default:
		return false
	}
}

func (r *repository) ListOccurrences(ctx context.Context, accountID uint, bookPublicID string, filter OccurrenceFilter) ([]Occurrence, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	if err := validateOccurrenceStatus(filter.Status); err != nil {
		return nil, err
	}
	query := r.db.WithContext(ctx).Where("book_id = ?", book.ID)
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	var rows []types.FinanceRecurringOccurrence
	if err := query.Order("scheduled_at DESC, public_id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]Occurrence, 0, len(rows))
	for i := range rows {
		item, err := projectOccurrence(ctx, r.db, &rows[i], bookPublicID)
		if err != nil {
			return nil, err
		}
		result = append(result, *item)
	}
	return result, nil
}

func (r *repository) GetOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string) (*Occurrence, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	var row types.FinanceRecurringOccurrence
	if err := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, occurrencePublicID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("周期发生实例不存在")
	} else if err != nil {
		return nil, err
	}
	return projectOccurrence(ctx, r.db, &row, bookPublicID)
}

type confirmCandidate struct {
	bookID     uint
	occurrence types.FinanceRecurringOccurrence
	rule       types.FinanceRecurringRule
	account    model.FinanceAccount
	category   model.FinanceCategory
}

func (r *repository) reserveConfirmCandidate(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string, writer LedgerWriter) (*confirmCandidate, error) {
	var candidate *confirmCandidate
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		book, err := authorizedBook(ctx, tx, accountID, bookPublicID, true)
		if err != nil {
			return err
		}
		var occurrence types.FinanceRecurringOccurrence
		if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ? AND public_id = ?", book.ID, occurrencePublicID).First(&occurrence).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("周期发生实例不存在")
		} else if err != nil {
			return err
		}
		switch occurrence.Status {
		case OccurrenceStatusConfirmed:
			candidate = &confirmCandidate{bookID: book.ID, occurrence: occurrence}
			return nil
		case OccurrenceStatusSkipped:
			return conflict("已跳过的周期实例不能确认")
		case OccurrenceStatusPending:
			if writer == nil {
				return validation("确认周期实例需要 ledger writer")
			}
			if !canTransitionOccurrenceStatus(occurrence.Status, OccurrenceStatusConfirming) {
				return conflict("周期实例状态已改变")
			}
			now := time.Now().UTC()
			expectedVersion := occurrence.Version
			updated := tx.WithContext(ctx).Model(&occurrence).Where("id = ? AND book_id = ? AND status = ? AND version = ?", occurrence.ID, book.ID, OccurrenceStatusPending, expectedVersion).Updates(map[string]any{
				"status":     OccurrenceStatusConfirming,
				"version":    expectedVersion + 1,
				"updated_at": now,
			})
			if updated.Error != nil {
				return updated.Error
			}
			if updated.RowsAffected != 1 {
				return conflict("周期实例状态已改变")
			}
			occurrence.Status = OccurrenceStatusConfirming
			occurrence.Version = expectedVersion + 1
		case OccurrenceStatusConfirming:
			if writer == nil {
				return validation("确认周期实例需要 ledger writer")
			}
			now := time.Now().UTC()
			if occurrence.UpdatedAt.After(now.Add(-confirmationLeaseDuration)) {
				return conflict("周期实例正在确认中")
			}
			expectedVersion := occurrence.Version
			updated := tx.WithContext(ctx).Model(&occurrence).
				Where("id = ? AND book_id = ? AND status = ? AND version = ? AND updated_at = ?", occurrence.ID, book.ID, OccurrenceStatusConfirming, expectedVersion, occurrence.UpdatedAt).
				Updates(map[string]any{"version": expectedVersion + 1, "updated_at": now})
			if updated.Error != nil {
				return updated.Error
			}
			if updated.RowsAffected != 1 {
				return conflict("周期实例状态已改变")
			}
			occurrence.Version = expectedVersion + 1
			occurrence.UpdatedAt = now
		default:
			return validation("occurrence 状态无效")
		}

		var rule types.FinanceRecurringRule
		if err := tx.WithContext(ctx).First(&rule, occurrence.RuleID).Error; err != nil {
			return err
		}
		var account model.FinanceAccount
		if err := tx.WithContext(ctx).First(&account, rule.AccountID).Error; err != nil {
			return err
		}
		var category model.FinanceCategory
		if err := tx.WithContext(ctx).First(&category, rule.CategoryID).Error; err != nil {
			return err
		}
		candidate = &confirmCandidate{bookID: book.ID, occurrence: occurrence, rule: rule, account: account, category: category}
		return nil
	})
	return candidate, err
}

func (r *repository) resetConfirmingOccurrence(ctx context.Context, candidate *confirmCandidate) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		updated := tx.WithContext(ctx).Model(&types.FinanceRecurringOccurrence{}).
			Where("id = ? AND book_id = ? AND status = ? AND version = ?", candidate.occurrence.ID, candidate.bookID, OccurrenceStatusConfirming, candidate.occurrence.Version).
			Updates(map[string]any{
				"status":                OccurrenceStatusPending,
				"version":               candidate.occurrence.Version + 1,
				"transaction_public_id": nil,
				"confirmed_by":          nil,
				"confirmed_at":          nil,
				"updated_at":            now,
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected == 1 {
			return nil
		}

		var row types.FinanceRecurringOccurrence
		if err := tx.WithContext(ctx).First(&row, candidate.occurrence.ID).Error; err != nil {
			return err
		}
		if row.Status == OccurrenceStatusConfirmed || row.Status == OccurrenceStatusPending {
			return nil
		}
		return conflict("周期实例状态已改变")
	})
}

func (r *repository) completeConfirmingOccurrence(ctx context.Context, accountID uint, bookPublicID string, candidate *confirmCandidate, transactionPublicID string) (result *Occurrence, err error) {
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row types.FinanceRecurringOccurrence
		if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ? AND public_id = ?", candidate.bookID, candidate.occurrence.PublicID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("周期发生实例不存在")
		} else if err != nil {
			return err
		}
		if row.Status == OccurrenceStatusConfirmed {
			result, err = projectOccurrence(ctx, tx, &row, bookPublicID)
			return err
		}
		if row.Status != OccurrenceStatusConfirming || row.Version != candidate.occurrence.Version {
			return conflict("周期实例状态已改变")
		}
		if !canTransitionOccurrenceStatus(row.Status, OccurrenceStatusConfirmed) {
			return conflict("周期实例状态已改变")
		}
		now := time.Now().UTC()
		updated := tx.WithContext(ctx).Model(&row).Where("id = ? AND book_id = ? AND status = ? AND version = ?", row.ID, candidate.bookID, OccurrenceStatusConfirming, candidate.occurrence.Version).Updates(map[string]any{
			"status":                OccurrenceStatusConfirmed,
			"version":               candidate.occurrence.Version + 1,
			"transaction_public_id": transactionPublicID,
			"confirmed_by":          accountID,
			"confirmed_at":          now,
			"updated_at":            now,
		})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return conflict("周期实例状态已改变")
		}
		if err := tx.WithContext(ctx).First(&row, row.ID).Error; err != nil {
			return err
		}
		result, err = projectOccurrence(ctx, tx, &row, bookPublicID)
		return err
	})
	return result, err
}

func (r *repository) ConfirmOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string, writer LedgerWriter) (*Occurrence, error) {
	candidate, err := r.reserveConfirmCandidate(ctx, accountID, bookPublicID, occurrencePublicID, writer)
	if err != nil {
		return nil, err
	}
	if candidate.occurrence.Status == OccurrenceStatusConfirmed {
		return projectOccurrence(ctx, r.db, &candidate.occurrence, bookPublicID)
	}

	writeResult, err := writer.Write(ctx, accountID, LedgerWriteRequest{
		BookID:         bookPublicID,
		RuleID:         candidate.rule.PublicID,
		OccurrenceID:   candidate.occurrence.PublicID,
		IdempotencyKey: candidate.occurrence.IdempotencyKey,
		Kind:           candidate.rule.Kind,
		Merchant:       candidate.rule.Merchant,
		AmountFen:      candidate.rule.AmountFen,
		AccountID:      candidate.account.PublicID,
		CategoryID:     candidate.category.PublicID,
		OccurredAt:     candidate.occurrence.ScheduledAt.UTC(),
	})
	if err != nil {
		if resetErr := r.resetConfirmingOccurrence(ctx, candidate); resetErr != nil {
			return nil, errors.Join(err, resetErr)
		}
		return nil, err
	}
	transactionPublicID := strings.TrimSpace(writeResult.TransactionPublicID)
	if transactionPublicID == "" {
		writeErr := validation("ledger writer 未返回交易标识")
		if resetErr := r.resetConfirmingOccurrence(ctx, candidate); resetErr != nil {
			return nil, errors.Join(writeErr, resetErr)
		}
		return nil, writeErr
	}
	return r.completeConfirmingOccurrence(ctx, accountID, bookPublicID, candidate, transactionPublicID)
}

func (r *repository) SkipOccurrence(ctx context.Context, accountID uint, bookPublicID, occurrencePublicID string) (*Occurrence, error) {
	var result *Occurrence
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		book, err := authorizedBook(ctx, tx, accountID, bookPublicID, true)
		if err != nil {
			return err
		}
		var row types.FinanceRecurringOccurrence
		if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ? AND public_id = ?", book.ID, occurrencePublicID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("周期发生实例不存在")
		} else if err != nil {
			return err
		}
		if row.Status == OccurrenceStatusSkipped {
			result, err = projectOccurrence(ctx, tx, &row, bookPublicID)
			return err
		}
		if row.Status != OccurrenceStatusPending {
			return conflict("已确认或确认中的周期实例不能跳过")
		}
		if !canTransitionOccurrenceStatus(row.Status, OccurrenceStatusSkipped) {
			return conflict("周期实例状态已改变")
		}
		now := time.Now().UTC()
		expectedVersion := row.Version
		updated := tx.WithContext(ctx).Model(&row).Where("id = ? AND book_id = ? AND status = ? AND version = ?", row.ID, book.ID, OccurrenceStatusPending, expectedVersion).Updates(map[string]any{"status": OccurrenceStatusSkipped, "version": expectedVersion + 1, "skipped_by": accountID, "skipped_at": now, "updated_at": now})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return conflict("周期实例状态已改变")
		}
		if err := tx.WithContext(ctx).First(&row, row.ID).Error; err != nil {
			return err
		}
		result, err = projectOccurrence(ctx, tx, &row, bookPublicID)
		return err
	})
	return result, err
}
