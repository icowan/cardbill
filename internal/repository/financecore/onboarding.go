package financecore

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *repository) CompleteOnboarding(ctx context.Context, accountID uint, idempotencyKey, bodyHash, policyVersion string, input OnboardingInput) (*OnboardingResult, error) {
	if idempotencyKey == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "Idempotency-Key 不能为空")
	}
	if bodyHash == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求体摘要不能为空")
	}
	if err := validateOnboardingInput(input); err != nil {
		return nil, err
	}
	var out *OnboardingResult
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		var existing model.FinanceIdempotencyRecord
		err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("account_id=? AND method='PUT' AND canonical_route=? AND key=?", accountID, "/api/v1/onboarding/complete", idempotencyKey).First(&existing).Error
		if err == nil {
			if existing.BodyHash != bodyHash {
				return conflict("同一幂等键不能用于不同请求")
			}
			if existing.Status == "completed" {
				return json.Unmarshal([]byte(existing.ResponseJSON), &out)
			}
			return conflict("请求正在处理中")
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now().UTC()
		record := model.FinanceIdempotencyRecord{AccountID: accountID, Method: "PUT", CanonicalRoute: "/api/v1/onboarding/complete", Key: idempotencyKey, BodyHash: bodyHash, OwnerToken: newPublicID(), Status: "processing", ResponseJSON: "{}", ExpiresAt: now.Add(time.Minute), CreatedAt: now, UpdatedAt: now}
		if err := rr.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&record).Error; err != nil {
			return err
		}
		if record.ID == 0 {
			if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("account_id=? AND method='PUT' AND canonical_route=? AND key=?", accountID, "/api/v1/onboarding/complete", idempotencyKey).First(&record).Error; err != nil {
				return err
			}
			if record.BodyHash != bodyHash {
				return conflict("同一幂等键不能用于不同请求")
			}
			if record.Status == "completed" {
				return json.Unmarshal([]byte(record.ResponseJSON), &out)
			}
			return conflict("请求正在处理中")
		}

		var user model.FinanceUser
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, accountID).Error; err != nil {
			return notFound("用户不存在")
		}
		var profile model.FinanceUserProfile
		if err := rr.db.Where("account_id=?", accountID).First(&profile).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return encode.NewFinanceError(encode.FinancePrivacyRequired, "请先完成隐私同意")
		} else if err != nil {
			return err
		}
		if profile.PrivacyConsentedAt == nil || profile.PrivacyPolicyVersion != policyVersion {
			return encode.NewFinanceError(encode.FinancePrivacyRequired, "请先完成隐私同意")
		}
		if user.Status == "active" && profile.OnboardingCompletedAt != nil {
			return conflict("用户引导已经完成")
		}

		book, err := rr.CreateBookWithKind(ctx, accountID, strings.TrimSpace(input.BookName), input.BookKind)
		if err != nil {
			return err
		}
		if _, err := rr.SaveBaseline(ctx, accountID, book.PublicID, input.MonthlyIncomeFen, input.MonthlyFixedCostsFen, input.MonthlyGoalFen); err != nil {
			return err
		}
		accounts := make([]OnboardingAccount, 0, len(input.Accounts))
		for _, accountInput := range input.Accounts {
			account, err := rr.CreateAccount(ctx, accountID, book.PublicID, accountInput)
			if err != nil {
				return err
			}
			accounts = append(accounts, OnboardingAccount{ID: account.ID, Name: account.Name, Type: account.Type, Institution: account.Institution, OpeningBalanceFen: accountInput.OpeningBalanceFen})
		}
		preference := model.FinanceNotificationPreference{BookID: book.ID, AccountID: accountID, WeeklyReportReminder: input.WeeklyReportReminder, CardDueReminder: input.CardDueReminder, CreatedAt: now, UpdatedAt: now}
		if err := rr.db.Create(&preference).Error; err != nil {
			return err
		}
		for _, templateCode := range []string{"weekly_report", "card_due"} {
			mode := input.SubscriptionModes[templateCode]
			if mode == "" {
				continue
			}
			decision := input.SubscriptionDecisions[templateCode]
			state := "requires_authorization"
			grants := 0
			requires := true
			if decision == "accept" {
				state = "authorized"
				if mode == "one_time" {
					grants = 1
				} else {
					requires = false
				}
			} else if decision == "reject" || decision == "ban" || decision == "filter" {
				state = decision
			}
			subscription := model.FinanceNotificationSubscription{AccountID: accountID, TemplateCode: templateCode, Mode: mode, State: state, AvailableGrants: grants, RequiresAuthorization: requires, CreatedAt: now, UpdatedAt: now}
			if err := rr.db.Create(&subscription).Error; err != nil {
				return err
			}
		}
		completedAt := now
		if err := rr.db.Model(&profile).Updates(map[string]any{"primary_goal": input.PrimaryGoal, "onboarding_completed_at": completedAt, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := rr.db.Model(&user).Updates(map[string]any{"status": "active", "updated_at": now}).Error; err != nil {
			return err
		}
		out = &OnboardingResult{BookID: book.PublicID, BookName: book.Name, BookKind: book.Kind, BookRole: "owner", PrimaryGoal: input.PrimaryGoal, Accounts: accounts}
		payload, err := json.Marshal(out)
		if err != nil {
			return err
		}
		return rr.db.Model(&record).Updates(map[string]any{"status": "completed", "response_json": string(payload), "expires_at": now.Add(24 * time.Hour), "updated_at": now}).Error
	})
	return out, err
}

func validateOnboardingInput(input OnboardingInput) error {
	allowedGoals := map[string]bool{"control_spending": true, "track_card_debt": true, "plan_repayment": true, "increase_savings": true}
	if !allowedGoals[input.PrimaryGoal] {
		return encode.NewFinanceError(encode.FinanceValidation, "主要目标无效")
	}
	name := strings.TrimSpace(input.BookName)
	if input.BookKind != "personal" && input.BookKind != "family" {
		return encode.NewFinanceError(encode.FinanceValidation, "账本类型无效")
	}
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return encode.NewFinanceError(encode.FinanceValidation, "账本名称长度无效")
	}
	if input.MonthlyIncomeFen < 0 || input.MonthlyFixedCostsFen < 0 || input.MonthlyGoalFen < 0 {
		return encode.NewFinanceError(encode.FinanceValidation, "基线金额不能为负数")
	}
	if len(input.Accounts) > 8 {
		return encode.NewFinanceError(encode.FinanceValidation, "最多添加 8 个账户")
	}
	seen := make(map[string]bool, len(input.Accounts))
	for _, account := range input.Accounts {
		accountName := strings.TrimSpace(account.Name)
		if accountName == "" || seen[strings.ToLower(accountName)] || !map[string]bool{"cash": true, "debit": true, "credit": true, "loan": true}[account.Type] || account.OpeningBalanceFen < 0 {
			return encode.NewFinanceError(encode.FinanceValidation, "初始账户无效")
		}
		seen[strings.ToLower(accountName)] = true
	}
	for templateCode, decision := range input.SubscriptionDecisions {
		if templateCode != "weekly_report" && templateCode != "card_due" {
			return encode.NewFinanceError(encode.FinanceValidation, "订阅模板无效")
		}
		if decision != "" && decision != "accept" && decision != "reject" && decision != "ban" && decision != "filter" {
			return encode.NewFinanceError(encode.FinanceValidation, "订阅结果无效")
		}
	}
	for templateCode, mode := range input.SubscriptionModes {
		if templateCode != "weekly_report" && templateCode != "card_due" {
			return encode.NewFinanceError(encode.FinanceValidation, "订阅模板无效")
		}
		if mode == "" {
			continue
		}
		if mode != "one_time" && mode != "long_term" {
			return encode.NewFinanceError(encode.FinanceValidation, "订阅模式无效")
		}
	}
	for templateCode, enabled := range map[string]bool{"weekly_report": input.WeeklyReportReminder, "card_due": input.CardDueReminder} {
		if enabled && (input.SubscriptionDecisions[templateCode] != "accept" || input.SubscriptionModes[templateCode] == "") {
			return encode.NewFinanceError(encode.FinanceConflict, "请先授权已开启的微信提醒")
		}
	}
	return nil
}
