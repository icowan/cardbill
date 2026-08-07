package financecore

import (
	"context"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) ScheduleNotificationDeliveries(ctx context.Context, now time.Time) error {
	weekStart, weeklyAt, weeklyUntil := weeklyNotificationWindow(now)
	rows := make([]model.FinanceNotificationDelivery, 0)
	var weekly []struct {
		BookID    uint
		AccountID uint
	}
	err := error(nil)
	weeklyNow := !now.UTC().Before(weeklyAt) && now.UTC().Before(weeklyUntil)
	if weeklyNow {
		err = r.db.WithContext(ctx).Table("finance_notification_preferences AS p").
			Select("p.book_id, p.account_id").
			Joins("JOIN finance_book_members AS m ON m.book_id=p.book_id AND m.account_id=p.account_id").
			Joins("JOIN finance_notification_subscriptions AS n ON n.account_id=p.account_id AND n.template_code='weekly_report'").
			Where("p.weekly_report_reminder = ? AND n.state = 'authorized' AND (n.mode = 'long_term' OR n.available_grants > 0)", true).
			Scan(&weekly).Error
		if err != nil {
			return err
		}
	}
	for _, candidate := range weekly {
		rows = append(rows, model.FinanceNotificationDelivery{BookID: candidate.BookID, AccountID: candidate.AccountID, TemplateCode: "weekly_report", Kind: "weekly_report", SubjectKey: weekStart, ScheduledAt: weeklyAt, Status: "pending", CreatedAt: now.UTC(), UpdatedAt: now.UTC()})
	}

	var cardDue []struct {
		BookID      uint
		AccountID   uint
		StatementID string
		DueAt       time.Time
	}
	from := now.UTC().Add(-72 * time.Hour)
	to := now.UTC().Add(72 * time.Hour)
	err = r.db.WithContext(ctx).Table("finance_notification_preferences AS p").
		Select("p.book_id, p.account_id, s.public_id AS statement_id, s.due_at").
		Joins("JOIN finance_book_members AS m ON m.book_id=p.book_id AND m.account_id=p.account_id").
		Joins("JOIN finance_credit_card_statements AS s ON s.book_id=p.book_id").
		Joins("JOIN finance_notification_subscriptions AS n ON n.account_id=p.account_id AND n.template_code='card_due'").
		Where("p.card_due_reminder = ? AND s.status IN ? AND s.due_at > ? AND s.due_at <= ? AND n.state = 'authorized' AND (n.mode = 'long_term' OR n.available_grants > 0)", true, []string{"open", "partial", "overdue"}, from, to).
		Scan(&cardDue).Error
	if err != nil {
		return err
	}
	for _, candidate := range cardDue {
		scheduledAt := cardNotificationAt(candidate.DueAt)
		rows = append(rows, model.FinanceNotificationDelivery{BookID: candidate.BookID, AccountID: candidate.AccountID, TemplateCode: "card_due", Kind: "card_due", SubjectKey: candidate.StatementID, ScheduledAt: scheduledAt, Status: "pending", CreatedAt: now.UTC(), UpdatedAt: now.UTC()})
	}
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}

func notificationLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*60*60)
	}
	return location
}

func weeklyNotificationWindow(now time.Time) (string, time.Time, time.Time) {
	localNow := now.In(notificationLocation())
	daysSinceMonday := (int(localNow.Weekday()) + 6) % 7
	weekStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day()-daysSinceMonday, 0, 0, 0, 0, localNow.Location())
	target := weekStart.AddDate(0, 0, 6).Add(18 * time.Hour)
	return weekStart.Format("2006-01-02"), target.UTC(), target.UTC().Add(24 * time.Hour)
}

func cardNotificationAt(dueAt time.Time) time.Time {
	localDue := dueAt.In(notificationLocation())
	return time.Date(localDue.Year(), localDue.Month(), localDue.Day()-3, 9, 0, 0, 0, localDue.Location()).UTC()
}

func (r *repository) LeaseNotificationDeliveries(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) ([]NotificationDelivery, error) {
	if owner == "" || limit < 1 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "通知租约参数无效")
	}
	var out []NotificationDelivery
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&model.FinanceNotificationDelivery{}).
			Where("scheduled_at <= ? AND ((status = 'pending') OR (status = 'failed' AND next_attempt_at IS NOT NULL AND next_attempt_at <= ?) OR (status = 'leased' AND lease_until IS NOT NULL AND lease_until < ?))", now, now, now).
			Order("scheduled_at, id").Limit(limit)
		if tx.Dialector.Name() == "postgres" {
			query = query.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		} else {
			query = query.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		var rows []model.FinanceNotificationDelivery
		if err := query.Find(&rows).Error; err != nil {
			return err
		}
		out = make([]NotificationDelivery, 0, len(rows))
		for _, row := range rows {
			attempts := row.Attempts + 1
			if err := tx.Model(&model.FinanceNotificationDelivery{}).Where("id=?", row.ID).Updates(map[string]any{"status": "leased", "lease_owner": owner, "lease_until": leaseUntil, "attempts": attempts, "updated_at": now}).Error; err != nil {
				return err
			}
			out = append(out, NotificationDelivery{ID: row.ID, BookID: row.BookID, AccountID: row.AccountID, TemplateCode: row.TemplateCode, Kind: row.Kind, SubjectKey: row.SubjectKey, ScheduledAt: row.ScheduledAt, Attempts: attempts})
		}
		return nil
	})
	return out, err
}

func (r *repository) GetNotificationDispatchTarget(ctx context.Context, deliveryID uint) (*NotificationDispatchTarget, error) {
	var target NotificationDispatchTarget
	result := r.db.WithContext(ctx).Table("finance_notification_deliveries AS d").
		Select("d.id AS delivery_id, d.account_id, d.template_code, i.openid_ciphertext, i.openid_key_version, n.mode, n.state, n.available_grants, n.requires_authorization").
		Joins("LEFT JOIN finance_wechat_identities AS i ON i.user_id=d.account_id").
		Joins("LEFT JOIN finance_notification_subscriptions AS n ON n.account_id=d.account_id AND n.template_code=d.template_code").
		Where("d.id = ?", deliveryID).Limit(1).Scan(&target)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "通知投递不存在")
	}
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "通知投递不存在")
	}
	return &target, nil
}

func (r *repository) FinishNotificationDelivery(ctx context.Context, deliveryID uint, owner, status, lastError string, nextAttemptAt *time.Time) error {
	if owner == "" || !map[string]bool{"sent": true, "skipped": true, "unknown": true, "pending": true, "failed": true}[status] {
		return encode.NewFinanceError(encode.FinanceValidation, "通知投递结果无效")
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var delivery model.FinanceNotificationDelivery
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND status='leased' AND lease_owner=?", deliveryID, owner).First(&delivery).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return encode.NewFinanceError(encode.FinanceConflict, "通知租约已失效")
		} else if err != nil {
			return err
		}
		if len(lastError) > 512 {
			lastError = lastError[:512]
		}
		updates := map[string]any{"status": status, "lease_owner": "", "lease_until": nil, "last_error": lastError, "updated_at": now}
		if status == "pending" {
			updates["next_attempt_at"] = nextAttemptAt
		} else {
			updates["next_attempt_at"] = nil
		}
		if err := tx.Model(&delivery).Updates(updates).Error; err != nil {
			return err
		}
		var subscription model.FinanceNotificationSubscription
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("account_id=? AND template_code=?", delivery.AccountID, delivery.TemplateCode).First(&subscription).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		switch status {
		case "sent":
			subscriptionUpdates := map[string]any{"last_sent_at": now, "updated_at": now}
			if subscription.Mode == "one_time" {
				if subscription.AvailableGrants <= 1 {
					subscriptionUpdates["available_grants"] = 0
					subscriptionUpdates["requires_authorization"] = true
				} else {
					subscriptionUpdates["available_grants"] = gorm.Expr("available_grants - 1")
				}
			}
			return tx.Model(&subscription).Updates(subscriptionUpdates).Error
		case "skipped", "unknown":
			return tx.Model(&subscription).Updates(map[string]any{"state": "requires_authorization", "available_grants": 0, "requires_authorization": true, "updated_at": now}).Error
		default:
			return nil
		}
	})
}
