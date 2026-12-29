package financerecurring

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

// New creates a recurring repository backed by the supplied database.
func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func newPublicID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}

func validation(message string) error {
	return encode.NewFinanceError(encode.FinanceValidation, message)
}
func notFound(message string) error { return encode.NewFinanceError(encode.FinanceNotFound, message) }
func conflict(message string) error { return encode.NewFinanceError(encode.FinanceConflict, message) }

func authorizedBook(ctx context.Context, db *gorm.DB, accountID uint, publicID string, write bool) (*model.FinanceBook, error) {
	roles := []string{"owner", "editor", "viewer"}
	if write {
		roles = []string{"owner", "editor"}
	}
	var book model.FinanceBook
	err := db.WithContext(ctx).
		Select("finance_books.*, finance_book_members.role AS role").
		Joins("JOIN finance_book_members ON finance_book_members.book_id = finance_books.id AND finance_book_members.account_id = ?", accountID).
		Where("finance_books.public_id = ? AND finance_book_members.role IN ?", publicID, roles).
		First(&book).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
	}
	return &book, err
}

// NormalizeMerchant converts a merchant to the stable form used for contains matching.
func NormalizeMerchant(value string) string {
	var builder strings.Builder
	lastSpace := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			builder.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(builder.String())
}

func projectMerchantRule(ctx context.Context, db *gorm.DB, row *types.FinanceMerchantRule, bookID string) (*MerchantRule, error) {
	var category model.FinanceCategory
	if err := db.WithContext(ctx).First(&category, row.CategoryID).Error; err != nil {
		return nil, err
	}
	return &MerchantRule{
		ID:         row.PublicID,
		BookID:     bookID,
		Merchant:   row.NormalizedMerchant,
		CategoryID: category.PublicID,
		Priority:   row.Priority,
		Enabled:    row.Enabled,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

func loadCategory(ctx context.Context, db *gorm.DB, bookID uint, publicID string) (*model.FinanceCategory, error) {
	if strings.TrimSpace(publicID) == "" {
		return nil, validation("分类不能为空")
	}
	var category model.FinanceCategory
	err := db.WithContext(ctx).Where("book_id = ? AND public_id = ?", bookID, publicID).First(&category).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, validation("分类无效")
	}
	return &category, err
}

func loadAccount(ctx context.Context, db *gorm.DB, bookID uint, publicID string) (*model.FinanceAccount, error) {
	if strings.TrimSpace(publicID) == "" {
		return nil, validation("账户不能为空")
	}
	var account model.FinanceAccount
	err := db.WithContext(ctx).Where("book_id = ? AND public_id = ?", bookID, publicID).First(&account).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, validation("账户无效")
	}
	return &account, err
}

func (r *repository) ListMerchantRules(ctx context.Context, accountID uint, bookPublicID string) ([]MerchantRule, error) {
	if _, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false); err != nil {
		return nil, err
	}
	var rows []types.FinanceMerchantRule
	if err := r.db.WithContext(ctx).Where("book_id = (SELECT id FROM finance_books WHERE public_id = ?)", bookPublicID).
		Order("priority ASC, created_at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]MerchantRule, 0, len(rows))
	for i := range rows {
		item, err := projectMerchantRule(ctx, r.db, &rows[i], bookPublicID)
		if err != nil {
			return nil, err
		}
		result = append(result, *item)
	}
	return result, nil
}

func (r *repository) GetMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) (*MerchantRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	var row types.FinanceMerchantRule
	err = r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("分类规则不存在")
	}
	if err != nil {
		return nil, err
	}
	return projectMerchantRule(ctx, r.db, &row, bookPublicID)
}

func validateMerchantRule(input MerchantRuleInput) (string, error) {
	normalized := NormalizeMerchant(input.Merchant)
	if normalized == "" {
		return "", validation("商户关键字不能为空")
	}
	if len([]rune(normalized)) > 128 {
		return "", validation("商户关键字过长")
	}
	if input.Priority < 0 {
		return "", validation("priority 不能为负数")
	}
	return normalized, nil
}

func (r *repository) CreateMerchantRule(ctx context.Context, accountID uint, bookPublicID string, input MerchantRuleInput) (*MerchantRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	normalized, err := validateMerchantRule(input)
	if err != nil {
		return nil, err
	}
	category, err := loadCategory(ctx, r.db, book.ID, input.CategoryID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	row := &types.FinanceMerchantRule{PublicID: newPublicID(), BookID: book.ID, NormalizedMerchant: normalized, CategoryID: category.ID, Priority: input.Priority, Enabled: input.Enabled, CreatedBy: accountID, CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return projectMerchantRule(ctx, r.db, row, bookPublicID)
}

func (r *repository) UpdateMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string, input MerchantRuleInput) (*MerchantRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	normalized, err := validateMerchantRule(input)
	if err != nil {
		return nil, err
	}
	category, err := loadCategory(ctx, r.db, book.ID, input.CategoryID)
	if err != nil {
		return nil, err
	}
	var row types.FinanceMerchantRule
	if err := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("分类规则不存在")
	} else if err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&row).Updates(map[string]any{
		"normalized_merchant": normalized,
		"category_id":         category.ID,
		"priority":            input.Priority,
		"enabled":             input.Enabled,
		"updated_at":          time.Now().UTC(),
	}).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).First(&row, row.ID).Error; err != nil {
		return nil, err
	}
	return projectMerchantRule(ctx, r.db, &row, bookPublicID)
}

func (r *repository) DeleteMerchantRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) error {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).Delete(&types.FinanceMerchantRule{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return notFound("分类规则不存在")
	}
	return nil
}

func (r *repository) MatchMerchantCategory(ctx context.Context, accountID uint, bookPublicID, merchant string) (*CategoryMatch, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	normalized := NormalizeMerchant(merchant)
	if normalized == "" {
		return nil, nil
	}
	var rows []types.FinanceMerchantRule
	if err := r.db.WithContext(ctx).Where("book_id = ? AND enabled = ?", book.ID, true).
		Order("priority ASC, created_at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		if !strings.Contains(normalized, rows[i].NormalizedMerchant) {
			continue
		}
		var category model.FinanceCategory
		if err := r.db.WithContext(ctx).First(&category, rows[i].CategoryID).Error; err != nil {
			return nil, err
		}
		return &CategoryMatch{RuleID: rows[i].PublicID, CategoryID: category.PublicID}, nil
	}
	return nil, nil
}

func normalizeDatePointer(value *string) (*string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(dateLayout, strings.TrimSpace(*value))
	if err != nil {
		return nil, validation("结束日期格式必须是 YYYY-MM-DD")
	}
	formatted := parsed.Format(dateLayout)
	return &formatted, nil
}

func normalizeLocalTime(value string) (string, error) {
	hour, minute, second, err := parseLocalTime(value)
	if err != nil {
		return "", validation(err.Error())
	}
	return fmt.Sprintf("%02d:%02d:%02d", hour, minute, second), nil
}

func normalizedRecurringInput(input RecurringRuleInput, timezone string) (RecurringRuleInput, RecurringSchedule, error) {
	if input.Kind != "expense" && input.Kind != "income" {
		return RecurringRuleInput{}, RecurringSchedule{}, validation("交易类型必须是 expense 或 income")
	}
	if strings.TrimSpace(input.Merchant) == "" {
		return RecurringRuleInput{}, RecurringSchedule{}, validation("商户或摘要不能为空")
	}
	if len([]rune(input.Merchant)) > 128 {
		return RecurringRuleInput{}, RecurringSchedule{}, validation("商户或摘要过长")
	}
	if input.AmountFen <= 0 {
		return RecurringRuleInput{}, RecurringSchedule{}, validation("金额必须为正数")
	}
	if input.Interval == 0 {
		input.Interval = 1
	}
	if input.Interval < 1 {
		return RecurringRuleInput{}, RecurringSchedule{}, validation("interval 必须为正数")
	}
	localTime, err := normalizeLocalTime(input.LocalTime)
	if err != nil {
		return RecurringRuleInput{}, RecurringSchedule{}, err
	}
	endDate, err := normalizeDatePointer(input.EndDate)
	if err != nil {
		return RecurringRuleInput{}, RecurringSchedule{}, err
	}
	input.Merchant = strings.TrimSpace(input.Merchant)
	input.LocalTime = localTime
	input.StartDate = strings.TrimSpace(input.StartDate)
	input.EndDate = endDate
	schedule := RecurringSchedule{Frequency: input.Frequency, Interval: input.Interval, LocalTime: input.LocalTime, Weekday: input.Weekday, Monthday: input.Monthday, Timezone: timezone, StartDate: input.StartDate, EndDate: input.EndDate}
	if _, err := FirstOccurrence(schedule); err != nil {
		return RecurringRuleInput{}, RecurringSchedule{}, validation(err.Error())
	}
	return input, schedule, nil
}

func recurringSchedule(row *types.FinanceRecurringRule) RecurringSchedule {
	var endDate *string
	if row.EndDate != nil {
		value := row.EndDate.Format(dateLayout)
		endDate = &value
	}
	return RecurringSchedule{Frequency: row.Frequency, Interval: row.IntervalCount, LocalTime: row.LocalTime, Weekday: row.Weekday, Monthday: row.Monthday, Timezone: row.Timezone, StartDate: row.StartDate.Format(dateLayout), EndDate: endDate}
}

func projectRecurringRule(ctx context.Context, db *gorm.DB, row *types.FinanceRecurringRule, bookID string) (*RecurringRule, error) {
	var account model.FinanceAccount
	if err := db.WithContext(ctx).First(&account, row.AccountID).Error; err != nil {
		return nil, err
	}
	var category model.FinanceCategory
	if err := db.WithContext(ctx).First(&category, row.CategoryID).Error; err != nil {
		return nil, err
	}
	result := &RecurringRule{InternalID: row.ID, ID: row.PublicID, BookID: bookID, Kind: row.Kind, Frequency: row.Frequency, Interval: row.IntervalCount, LocalTime: row.LocalTime, Weekday: row.Weekday, Monthday: row.Monthday, Timezone: row.Timezone, Merchant: row.Merchant, AmountFen: row.AmountFen, AccountID: account.PublicID, CategoryID: category.PublicID, StartDate: row.StartDate.Format(dateLayout), Enabled: row.Enabled, NextOccurrenceAt: row.NextOccurrenceAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
	if row.EndDate != nil {
		value := row.EndDate.Format(dateLayout)
		result.EndDate = &value
	}
	return result, nil
}

func bookPublicIDByInternalID(ctx context.Context, db *gorm.DB, bookID uint) (string, error) {
	var book model.FinanceBook
	if err := db.WithContext(ctx).Select("public_id").First(&book, bookID).Error; err != nil {
		return "", err
	}
	return book.PublicID, nil
}

func (r *repository) ListRecurringRules(ctx context.Context, accountID uint, bookPublicID string) ([]RecurringRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	var rows []types.FinanceRecurringRule
	if err := r.db.WithContext(ctx).Where("book_id = ?", book.ID).Order("created_at ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	result := make([]RecurringRule, 0, len(rows))
	for i := range rows {
		item, err := projectRecurringRule(ctx, r.db, &rows[i], bookPublicID)
		if err != nil {
			return nil, err
		}
		result = append(result, *item)
	}
	return result, nil
}

func (r *repository) GetRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) (*RecurringRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, false)
	if err != nil {
		return nil, err
	}
	var row types.FinanceRecurringRule
	if err := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).First(&row).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("周期规则不存在")
	} else if err != nil {
		return nil, err
	}
	return projectRecurringRule(ctx, r.db, &row, bookPublicID)
}

func (r *repository) createRecurringRow(ctx context.Context, book *model.FinanceBook, accountID uint, input RecurringRuleInput) (*types.FinanceRecurringRule, error) {
	input, schedule, err := normalizedRecurringInput(input, book.Timezone)
	if err != nil {
		return nil, err
	}
	account, err := loadAccount(ctx, r.db, book.ID, input.AccountID)
	if err != nil {
		return nil, err
	}
	category, err := loadCategory(ctx, r.db, book.ID, input.CategoryID)
	if err != nil {
		return nil, err
	}
	if category.Kind != input.Kind {
		return nil, validation("分类类型与交易类型不匹配")
	}
	next, err := FirstOccurrence(schedule)
	if err != nil {
		return nil, validation(err.Error())
	}
	var nextPointer *time.Time
	if !next.IsZero() {
		next = next.UTC()
		nextPointer = &next
	}
	start, err := time.ParseInLocation(dateLayout, input.StartDate, time.UTC)
	if err != nil {
		return nil, validation("开始日期格式必须是 YYYY-MM-DD")
	}
	var end *time.Time
	if input.EndDate != nil {
		value, parseErr := time.ParseInLocation(dateLayout, *input.EndDate, time.UTC)
		if parseErr != nil {
			return nil, validation("结束日期格式必须是 YYYY-MM-DD")
		}
		end = &value
	}
	now := time.Now().UTC()
	return &types.FinanceRecurringRule{PublicID: newPublicID(), BookID: book.ID, Kind: input.Kind, Frequency: input.Frequency, IntervalCount: input.Interval, LocalTime: input.LocalTime, Weekday: input.Weekday, Monthday: input.Monthday, Timezone: book.Timezone, Merchant: input.Merchant, AmountFen: input.AmountFen, AccountID: account.ID, CategoryID: category.ID, StartDate: start, EndDate: end, Enabled: input.Enabled, NextOccurrenceAt: nextPointer, CreatedBy: accountID, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *repository) CreateRecurringRule(ctx context.Context, accountID uint, bookPublicID string, input RecurringRuleInput) (*RecurringRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	row, err := r.createRecurringRow(ctx, book, accountID, input)
	if err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, err
	}
	return projectRecurringRule(ctx, r.db, row, bookPublicID)
}

func (r *repository) UpdateRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string, input RecurringRuleInput) (*RecurringRule, error) {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return nil, err
	}
	var existing types.FinanceRecurringRule
	if err := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("周期规则不存在")
	} else if err != nil {
		return nil, err
	}
	row, err := r.createRecurringRow(ctx, book, accountID, input)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"kind":               row.Kind,
		"frequency":          row.Frequency,
		"interval_count":     row.IntervalCount,
		"local_time":         row.LocalTime,
		"weekday":            row.Weekday,
		"monthday":           row.Monthday,
		"timezone":           row.Timezone,
		"merchant":           row.Merchant,
		"amount_fen":         row.AmountFen,
		"account_id":         row.AccountID,
		"category_id":        row.CategoryID,
		"start_date":         row.StartDate,
		"end_date":           row.EndDate,
		"enabled":            row.Enabled,
		"next_occurrence_at": row.NextOccurrenceAt,
		"lease_owner":        "",
		"lease_until":        nil,
		"updated_at":         time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Model(&existing).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).First(&existing, existing.ID).Error; err != nil {
		return nil, err
	}
	return projectRecurringRule(ctx, r.db, &existing, bookPublicID)
}

func (r *repository) DeleteRecurringRule(ctx context.Context, accountID uint, bookPublicID, rulePublicID string) error {
	book, err := authorizedBook(ctx, r.db, accountID, bookPublicID, true)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Where("book_id = ? AND public_id = ?", book.ID, rulePublicID).Delete(&types.FinanceRecurringRule{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return notFound("周期规则不存在")
	}
	return nil
}
