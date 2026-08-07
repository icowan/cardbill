package financecore

import (
	"context"
	"errors"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"gorm.io/gorm"
)

func (r *repository) GetNotificationPreferences(ctx context.Context, accountID uint, bookPublicID string) (*NotificationPreferences, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	result := &NotificationPreferences{}
	var preference model.FinanceNotificationPreference
	err = r.db.WithContext(ctx).Where("book_id=? AND account_id=?", book.ID, accountID).First(&preference).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	} else if err != nil {
		return nil, err
	} else {
		result.WeeklyReportReminder = preference.WeeklyReportReminder
		result.CardDueReminder = preference.CardDueReminder
	}
	var subscriptions []model.FinanceNotificationSubscription
	if err := r.db.WithContext(ctx).Where("account_id=?", accountID).Order("template_code").Find(&subscriptions).Error; err != nil {
		return nil, err
	}
	result.Subscriptions = make([]NotificationSubscription, len(subscriptions))
	for i, subscription := range subscriptions {
		result.Subscriptions[i] = NotificationSubscription{TemplateCode: subscription.TemplateCode, Mode: subscription.Mode, State: subscription.State, AvailableGrants: subscription.AvailableGrants, RequiresAuthorization: subscription.RequiresAuthorization}
	}
	return result, err
}

func (r *repository) UpdateNotificationPreferences(ctx context.Context, accountID uint, bookPublicID string, weeklyReportReminder, cardDueReminder bool) (*NotificationPreferences, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	if weeklyReportReminder {
		if err := r.requireNotificationGrant(ctx, accountID, "weekly_report"); err != nil {
			return nil, err
		}
	}
	if cardDueReminder {
		if err := r.requireNotificationGrant(ctx, accountID, "card_due"); err != nil {
			return nil, err
		}
	}
	now := time.Now().UTC()
	preference := model.FinanceNotificationPreference{BookID: book.ID, AccountID: accountID, WeeklyReportReminder: weeklyReportReminder, CardDueReminder: cardDueReminder, CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Where("book_id=? AND account_id=?", book.ID, accountID).Assign(map[string]any{"weekly_report_reminder": weeklyReportReminder, "card_due_reminder": cardDueReminder, "updated_at": now}).FirstOrCreate(&preference).Error; err != nil {
		return nil, err
	}
	return r.GetNotificationPreferences(ctx, accountID, bookPublicID)
}

func (r *repository) requireNotificationGrant(ctx context.Context, accountID uint, templateCode string) error {
	var subscription model.FinanceNotificationSubscription
	if err := r.db.WithContext(ctx).Where("account_id=? AND template_code=?", accountID, templateCode).First(&subscription).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return encode.NewFinanceError(encode.FinanceConflict, "请先授权提醒")
	} else if err != nil {
		return err
	}
	if subscription.RequiresAuthorization || (subscription.Mode == "one_time" && subscription.AvailableGrants <= 0) || subscription.State != "authorized" {
		return encode.NewFinanceError(encode.FinanceConflict, "请先授权提醒")
	}
	return nil
}

func (r *repository) RecordNotificationSubscriptions(ctx context.Context, accountID uint, decisions, modes map[string]string) ([]NotificationSubscription, error) {
	if len(decisions) == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "订阅结果不能为空")
	}
	now := time.Now().UTC()
	for templateCode, decision := range decisions {
		mode := modes[templateCode]
		if (templateCode != "weekly_report" && templateCode != "card_due") || (mode != "one_time" && mode != "long_term") {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "订阅模板配置无效")
		}
		if decision != "accept" && decision != "reject" && decision != "ban" && decision != "filter" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "订阅结果无效")
		}
		var existing model.FinanceNotificationSubscription
		err := r.db.WithContext(ctx).Where("account_id=? AND template_code=?", accountID, templateCode).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			existing = model.FinanceNotificationSubscription{AccountID: accountID, TemplateCode: templateCode, Mode: mode, CreatedAt: now}
		} else if err != nil {
			return nil, err
		}
		state := decision
		grants := 0
		requires := true
		if decision == "accept" {
			state = "authorized"
			requires = false
			if mode == "one_time" {
				grants = existing.AvailableGrants + 1
			}
		}
		updates := map[string]any{"mode": mode, "state": state, "available_grants": grants, "last_authorized_at": now, "requires_authorization": requires, "updated_at": now}
		if decision != "accept" {
			updates["last_authorized_at"] = existing.LastAuthorizedAt
		}
		if err := r.db.WithContext(ctx).Where("account_id=? AND template_code=?", accountID, templateCode).Assign(updates).FirstOrCreate(&existing).Error; err != nil {
			return nil, err
		}
	}
	var rows []model.FinanceNotificationSubscription
	if err := r.db.WithContext(ctx).Where("account_id=?", accountID).Order("template_code").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]NotificationSubscription, len(rows))
	for i, row := range rows {
		out[i] = NotificationSubscription{TemplateCode: row.TemplateCode, Mode: row.Mode, State: row.State, AvailableGrants: row.AvailableGrants, RequiresAuthorization: row.RequiresAuthorization}
	}
	return out, nil
}

func (r *repository) UpdateWechatIdentity(ctx context.Context, accountID uint, openID, ciphertext, keyVersion string) error {
	if openID == "" || ciphertext == "" || keyVersion == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "微信身份信息不完整")
	}
	identity, err := r.GetWechatIdentity(ctx, accountID)
	if err != nil {
		return err
	}
	if identity.OpenIDHash != identityHash(openID) {
		return encode.NewFinanceError(encode.FinanceUnauthorized, "微信身份与当前账户不匹配")
	}
	return r.db.WithContext(ctx).Model(identity).Updates(map[string]any{"openid_ciphertext": ciphertext, "openid_key_version": keyVersion}).Error
}
