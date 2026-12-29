package financeexport

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, accountID uint, input CreateInput, now time.Time) (*types.FinanceExportTask, error)
	Get(ctx context.Context, accountID uint, publicID string, now time.Time) (*types.FinanceExportTask, error)
	GetByID(ctx context.Context, publicID string, now time.Time) (*types.FinanceExportTask, error)
	ListPreparing(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error)
	ListPreparingPage(ctx context.Context, now time.Time, cursor PreparingCursor, limit int) ([]types.FinanceExportTask, error)
	ListExpired(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error)
	MarkReady(ctx context.Context, publicID, objectKey string, readyAt time.Time) error
	MarkFailed(ctx context.Context, publicID, message string, failedAt time.Time) error
	MarkExpired(ctx context.Context, publicID string, expiredAt time.Time) error
	GenerateDownloadToken(ctx context.Context, accountID uint, publicID string, now time.Time) (string, error)
	ConsumeDownloadToken(ctx context.Context, accountID uint, publicID, tokenHash string, now time.Time) (*types.FinanceExportTask, error)
	BuildProfile(ctx context.Context, accountID uint) (*Snapshot, error)
	BuildBook(ctx context.Context, accountID uint, bookPublicID string) (*Snapshot, error)
	BuildBookByID(ctx context.Context, accountID, bookID uint) (*Snapshot, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository { return &repository{db: db} }

func NewRepository(db *gorm.DB) Repository { return New(db) }

func (r *repository) Create(ctx context.Context, accountID uint, input CreateInput, now time.Time) (*types.FinanceExportTask, error) {
	if accountID == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "用户ID无效")
	}
	if input.Scope != ScopeProfile && input.Scope != ScopeBook {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "导出范围无效")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	var bookID *uint
	if input.Scope == ScopeBook {
		if input.BookID == "" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "bookId不能为空")
		}
		book, err := r.ownerBook(ctx, accountID, input.BookID)
		if err != nil {
			return nil, err
		}
		bookID = &book.ID
	} else if input.BookID != "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "profile导出不能指定bookId")
	}

	publicID, err := newPublicID()
	if err != nil {
		return nil, err
	}
	task := &types.FinanceExportTask{
		PublicID:  publicID,
		AccountID: accountID,
		Scope:     input.Scope,
		BookID:    bookID,
		Status:    StatusPreparing,
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
		return nil, err
	}
	return task, nil
}

func (r *repository) Get(ctx context.Context, accountID uint, publicID string, now time.Time) (*types.FinanceExportTask, error) {
	task, err := r.getTask(ctx, publicID)
	if err != nil {
		return nil, err
	}
	if task.AccountID != accountID {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该导出任务")
	}
	return taskAt(task, now), nil
}

func (r *repository) GetByID(ctx context.Context, publicID string, now time.Time) (*types.FinanceExportTask, error) {
	task, err := r.getTask(ctx, publicID)
	if err != nil {
		return nil, err
	}
	return taskAt(task, now), nil
}

func (r *repository) ListPreparing(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error) {
	return r.ListPreparingPage(ctx, now, PreparingCursor{}, limit)
}

func (r *repository) ListPreparingPage(ctx context.Context, now time.Time, cursor PreparingCursor, limit int) ([]types.FinanceExportTask, error) {
	if limit <= 0 || limit > 100 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "恢复导出任务数量必须在1到100之间")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	query := r.db.WithContext(ctx).Where("status = ? AND expires_at > ?", StatusPreparing, now)
	if !cursor.CreatedAt.IsZero() || cursor.ID != 0 {
		query = query.Where("(created_at > ? OR (created_at = ? AND id > ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	var tasks []types.FinanceExportTask
	if err := query.Order("created_at ASC, id ASC").Limit(limit).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *repository) ListExpired(ctx context.Context, now time.Time, limit int) ([]types.FinanceExportTask, error) {
	if limit <= 0 || limit > 100 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "清理导出任务数量必须在1到100之间")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	var tasks []types.FinanceExportTask
	if err := r.db.WithContext(ctx).
		Where("((status IN ? AND expires_at <= ?) OR (status = ? AND object_key <> ''))", []string{StatusPreparing, StatusReady}, now, StatusExpired).
		Order("expires_at ASC, created_at ASC, id ASC").
		Limit(limit).
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *repository) MarkReady(ctx context.Context, publicID, objectKey string, readyAt time.Time) error {
	if publicID == "" || objectKey == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "导出任务或归档键不能为空")
	}
	if readyAt.IsZero() {
		readyAt = time.Now().UTC()
	} else {
		readyAt = readyAt.UTC()
	}
	result := r.db.WithContext(ctx).Model(&types.FinanceExportTask{}).
		Where("public_id = ? AND status = ? AND expires_at > ?", publicID, StatusPreparing, readyAt).
		Updates(map[string]interface{}{"status": StatusReady, "object_key": objectKey, "ready_at": readyAt, "updated_at": readyAt})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return encode.NewFinanceError(encode.FinanceConflict, "导出任务不可标记为就绪")
	}
	return nil
}

func (r *repository) MarkFailed(ctx context.Context, publicID, message string, failedAt time.Time) error {
	if publicID == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "导出任务不能为空")
	}
	if message == "" {
		message = "导出失败"
	}
	if len(message) > 512 {
		message = message[:512]
	}
	if failedAt.IsZero() {
		failedAt = time.Now().UTC()
	} else {
		failedAt = failedAt.UTC()
	}
	result := r.db.WithContext(ctx).Model(&types.FinanceExportTask{}).
		Where("public_id = ? AND status = ? AND expires_at > ?", publicID, StatusPreparing, failedAt).
		Updates(map[string]interface{}{"status": StatusFailed, "failure_message": message, "updated_at": failedAt})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return encode.NewFinanceError(encode.FinanceConflict, "导出任务不可标记为失败")
	}
	return nil
}

func (r *repository) MarkExpired(ctx context.Context, publicID string, expiredAt time.Time) error {
	if publicID == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "导出任务不能为空")
	}
	if expiredAt.IsZero() {
		expiredAt = time.Now().UTC()
	} else {
		expiredAt = expiredAt.UTC()
	}
	result := r.db.WithContext(ctx).Model(&types.FinanceExportTask{}).
		Where("public_id = ? AND ((status IN ? AND expires_at <= ?) OR (status = ? AND object_key <> ''))", publicID, []string{StatusPreparing, StatusReady}, expiredAt, StatusExpired).
		Updates(map[string]interface{}{
			"status":                     StatusExpired,
			"object_key":                 "",
			"download_token_hash":        "",
			"download_token_consumed_at": nil,
			"updated_at":                 expiredAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 1 {
		return nil
	}
	var task types.FinanceExportTask
	if err := r.db.WithContext(ctx).Where("public_id = ?", publicID).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return encode.NewFinanceError(encode.FinanceNotFound, "导出任务不存在")
		}
		return err
	}
	if task.Status == StatusExpired && task.ObjectKey == "" {
		return nil
	}
	return encode.NewFinanceError(encode.FinanceConflict, "导出任务尚未过期或不可清理")
}

func (r *repository) GenerateDownloadToken(ctx context.Context, accountID uint, publicID string, now time.Time) (string, error) {
	if accountID == 0 || publicID == "" {
		return "", encode.NewFinanceError(encode.FinanceValidation, "下载令牌参数无效")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	task, err := r.Get(ctx, accountID, publicID, now)
	if err != nil {
		return "", err
	}
	if task.Status == StatusExpired || !task.ExpiresAt.After(now) {
		return "", encode.NewFinanceError(encode.FinanceConflict, "导出已过期")
	}
	if task.Status != StatusReady {
		return "", encode.NewFinanceError(encode.FinanceConflict, "导出尚未就绪")
	}
	if task.DownloadTokenConsumedAt != nil {
		return "", encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用")
	}
	if task.DownloadTokenHash != "" {
		return "", encode.NewFinanceError(encode.FinanceConflict, "下载令牌已签发")
	}
	plainToken, tokenHash, err := newDownloadToken()
	if err != nil {
		return "", err
	}
	result := r.db.WithContext(ctx).Model(&types.FinanceExportTask{}).
		Where("id = ? AND account_id = ? AND status = ? AND expires_at > ? AND download_token_hash = '' AND download_token_consumed_at IS NULL", task.ID, accountID, StatusReady, now).
		Updates(map[string]interface{}{"download_token_hash": tokenHash, "updated_at": now})
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected != 1 {
		var current types.FinanceExportTask
		readErr := r.db.WithContext(ctx).Select("download_token_hash, download_token_consumed_at, status, expires_at").Where("id = ?", task.ID).First(&current).Error
		if readErr == nil {
			if current.DownloadTokenHash != "" {
				return "", encode.NewFinanceError(encode.FinanceConflict, "下载令牌已签发")
			}
			if current.DownloadTokenConsumedAt != nil {
				return "", encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用")
			}
		} else if !errors.Is(readErr, gorm.ErrRecordNotFound) {
			return "", readErr
		}
		return "", encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用或导出已失效")
	}
	return plainToken, nil
}

func (r *repository) ConsumeDownloadToken(ctx context.Context, accountID uint, publicID, tokenHash string, now time.Time) (*types.FinanceExportTask, error) {
	if accountID == 0 || publicID == "" || tokenHash == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "下载参数无效")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	task, err := r.Get(ctx, accountID, publicID, now)
	if err != nil {
		return nil, err
	}
	if task.Status == StatusExpired || !task.ExpiresAt.After(now) {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "导出已过期")
	}
	if task.Status != StatusReady {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "导出尚未就绪")
	}
	if task.DownloadTokenConsumedAt != nil {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用")
	}
	if task.DownloadTokenHash != tokenHash {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "下载令牌无效")
	}
	consumedAt := now
	result := r.db.WithContext(ctx).Model(&types.FinanceExportTask{}).
		Where("id = ? AND account_id = ? AND status = ? AND expires_at > ? AND download_token_hash = ? AND download_token_consumed_at IS NULL", task.ID, accountID, StatusReady, consumedAt, tokenHash).
		Updates(map[string]interface{}{"download_token_consumed_at": consumedAt, "updated_at": consumedAt})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected != 1 {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用或导出已失效")
	}
	task.DownloadTokenConsumedAt = &consumedAt
	task.UpdatedAt = consumedAt
	return task, nil
}

func (r *repository) BuildProfile(ctx context.Context, accountID uint) (*Snapshot, error) {
	if accountID == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "用户ID无效")
	}
	type row struct {
		ID                     string     `gorm:"column:id"`
		DisplayName            string     `gorm:"column:display_name"`
		Status                 string     `gorm:"column:status"`
		PrivacyPolicyVersion   string     `gorm:"column:privacy_policy_version"`
		PrivacyConsentedAt     *time.Time `gorm:"column:privacy_consented_at"`
		PrimaryGoal            string     `gorm:"column:primary_goal"`
		OnboardingCompletedAt  *time.Time `gorm:"column:onboarding_completed_at"`
		OnboardingPath         string     `gorm:"column:onboarding_path"`
		OriginalImageRetention string     `gorm:"column:original_image_retention"`
		AnalyticsConsent       bool       `gorm:"column:analytics_consent"`
	}
	var value row
	result := r.db.WithContext(ctx).Table("finance_users AS u").Select(`
		u.public_id AS id, u.display_name, u.status,
		COALESCE(p.privacy_policy_version, '') AS privacy_policy_version,
		p.privacy_consented_at, COALESCE(p.primary_goal, '') AS primary_goal,
		p.onboarding_completed_at, COALESCE(p.onboarding_path, '') AS onboarding_path,
		COALESCE(pp.original_image_retention, 'delete_after_processing') AS original_image_retention,
		COALESCE(pp.analytics_consent, FALSE) AS analytics_consent`).
		Joins("LEFT JOIN finance_user_profiles AS p ON p.account_id = u.id").
		Joins("LEFT JOIN finance_privacy_preferences AS pp ON pp.account_id = u.id").
		Where("u.id = ?", accountID).Scan(&value)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "用户不存在")
	}
	return &Snapshot{Scope: ScopeProfile, Profile: &ProfileData{
		ID:                    value.ID,
		DisplayName:           value.DisplayName,
		Status:                value.Status,
		PrivacyPolicyVersion:  value.PrivacyPolicyVersion,
		PrivacyConsentedAt:    formatTime(value.PrivacyConsentedAt),
		PrimaryGoal:           value.PrimaryGoal,
		OnboardingCompletedAt: formatTime(value.OnboardingCompletedAt),
		OnboardingPath:        value.OnboardingPath,
		Preferences: PrivacyPreferenceData{
			OriginalImageRetention: value.OriginalImageRetention,
			AnalyticsConsent:       value.AnalyticsConsent,
		},
	}}, nil
}

func (r *repository) BuildBook(ctx context.Context, accountID uint, bookPublicID string) (*Snapshot, error) {
	book, err := r.ownerBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	bookData := &BookData{
		ID: book.PublicID, Name: book.Name, Kind: book.Kind, Timezone: book.Timezone, Currency: book.Currency, Version: book.Version,
		Accounts: []AccountData{}, Categories: []CategoryData{}, MerchantRules: []MerchantRuleData{}, Transactions: []TransactionData{},
		Budgets: []BudgetData{}, Goals: []GoalData{}, Statements: []StatementData{}, Liabilities: []LiabilityData{},
		RecurringRules: []RecurringRuleData{}, RecurringOccurrences: []RecurringOccurrenceData{},
	}

	var accounts []struct {
		ID                string `gorm:"column:id"`
		Name              string `gorm:"column:name"`
		Type              string `gorm:"column:type"`
		Institution       string `gorm:"column:institution"`
		IncludeInNetWorth bool   `gorm:"column:include_in_net_worth"`
		BalanceFen        int64  `gorm:"column:balance_fen"`
	}
	err = r.db.WithContext(ctx).Raw(`SELECT a.public_id AS id, a.name, a.type, a.institution, a.include_in_net_worth,
		a.opening_balance_fen + COALESCE(SUM(CASE WHEN p.side='debit' THEN p.amount_fen ELSE -p.amount_fen END), 0) AS balance_fen
		FROM finance_accounts a LEFT JOIN finance_current_postings p ON p.account_id = a.id
		WHERE a.book_id = ? GROUP BY a.id, a.public_id, a.name, a.type, a.institution, a.include_in_net_worth, a.opening_balance_fen ORDER BY a.id`, book.ID).Scan(&accounts).Error
	if err != nil {
		return nil, err
	}
	for _, value := range accounts {
		bookData.Accounts = append(bookData.Accounts, AccountData{ID: value.ID, Name: value.Name, Type: value.Type, Institution: value.Institution, IncludeInNetWorth: value.IncludeInNetWorth, BalanceFen: value.BalanceFen})
	}

	var categories []CategoryData
	if err := r.db.WithContext(ctx).Raw(`SELECT public_id AS id, name, kind FROM finance_categories WHERE book_id = ? ORDER BY kind, name`, book.ID).Scan(&categories).Error; err != nil {
		return nil, err
	}
	bookData.Categories = categories

	var merchantRules []struct {
		ID         string    `gorm:"column:id"`
		Merchant   string    `gorm:"column:merchant"`
		CategoryID string    `gorm:"column:category_id"`
		Priority   int       `gorm:"column:priority"`
		Enabled    bool      `gorm:"column:enabled"`
		CreatedAt  time.Time `gorm:"column:created_at"`
		UpdatedAt  time.Time `gorm:"column:updated_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT r.public_id AS id, r.normalized_merchant AS merchant, c.public_id AS category_id,
		r.priority, r.enabled, r.created_at, r.updated_at
		FROM finance_merchant_rules r JOIN finance_categories c ON c.id = r.category_id
		WHERE r.book_id = ? ORDER BY r.priority, r.created_at, r.id`, book.ID).Scan(&merchantRules).Error; err != nil {
		return nil, err
	}
	for _, value := range merchantRules {
		bookData.MerchantRules = append(bookData.MerchantRules, MerchantRuleData{
			ID: value.ID, Merchant: value.Merchant, CategoryID: value.CategoryID, Priority: value.Priority, Enabled: value.Enabled,
			CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: value.UpdatedAt.UTC().Format(time.RFC3339Nano),
		})
	}

	var recurringRules []struct {
		ID               string     `gorm:"column:id"`
		Kind             string     `gorm:"column:kind"`
		Frequency        string     `gorm:"column:frequency"`
		IntervalCount    int        `gorm:"column:interval_count"`
		LocalTime        string     `gorm:"column:local_time"`
		Weekday          *int       `gorm:"column:weekday"`
		Monthday         *int       `gorm:"column:monthday"`
		Timezone         string     `gorm:"column:timezone"`
		Merchant         string     `gorm:"column:merchant"`
		AmountFen        int64      `gorm:"column:amount_fen"`
		AccountID        string     `gorm:"column:account_id"`
		CategoryID       string     `gorm:"column:category_id"`
		StartDate        time.Time  `gorm:"column:start_date"`
		EndDate          *time.Time `gorm:"column:end_date"`
		Enabled          bool       `gorm:"column:enabled"`
		NextOccurrenceAt *time.Time `gorm:"column:next_occurrence_at"`
		CreatedAt        time.Time  `gorm:"column:created_at"`
		UpdatedAt        time.Time  `gorm:"column:updated_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT r.public_id AS id, r.kind, r.frequency, r.interval_count, r.local_time,
		r.weekday, r.monthday, r.timezone, r.merchant, r.amount_fen, a.public_id AS account_id, c.public_id AS category_id,
		r.start_date, r.end_date, r.enabled, r.next_occurrence_at, r.created_at, r.updated_at
		FROM finance_recurring_rules r JOIN finance_accounts a ON a.id = r.account_id
		JOIN finance_categories c ON c.id = r.category_id
		WHERE r.book_id = ? ORDER BY r.created_at, r.id`, book.ID).Scan(&recurringRules).Error; err != nil {
		return nil, err
	}
	for _, value := range recurringRules {
		bookData.RecurringRules = append(bookData.RecurringRules, RecurringRuleData{
			ID: value.ID, Kind: value.Kind, Frequency: value.Frequency, Interval: value.IntervalCount, LocalTime: value.LocalTime,
			Weekday: value.Weekday, Monthday: value.Monthday, Timezone: value.Timezone, Merchant: value.Merchant,
			AmountFen: value.AmountFen, AccountID: value.AccountID, CategoryID: value.CategoryID, StartDate: formatDate(value.StartDate),
			EndDate: formatDatePointer(value.EndDate), Enabled: value.Enabled, NextOccurrenceAt: formatTime(value.NextOccurrenceAt),
			CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: value.UpdatedAt.UTC().Format(time.RFC3339Nano),
		})
	}

	var recurringOccurrences []struct {
		ID                  string     `gorm:"column:id"`
		RuleID              string     `gorm:"column:rule_id"`
		ScheduledAt         time.Time  `gorm:"column:scheduled_at"`
		IdempotencyKey      string     `gorm:"column:idempotency_key"`
		Status              string     `gorm:"column:status"`
		Version             int64      `gorm:"column:version"`
		TransactionPublicID *string    `gorm:"column:transaction_public_id"`
		ConfirmedAt         *time.Time `gorm:"column:confirmed_at"`
		SkippedAt           *time.Time `gorm:"column:skipped_at"`
		CreatedAt           time.Time  `gorm:"column:created_at"`
		UpdatedAt           time.Time  `gorm:"column:updated_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT o.public_id AS id, r.public_id AS rule_id, o.scheduled_at, o.idempotency_key,
		o.status, o.version, o.transaction_public_id, o.confirmed_at, o.skipped_at, o.created_at, o.updated_at
		FROM finance_recurring_occurrences o JOIN finance_recurring_rules r ON r.id = o.rule_id
		WHERE o.book_id = ? ORDER BY o.scheduled_at DESC, o.public_id DESC`, book.ID).Scan(&recurringOccurrences).Error; err != nil {
		return nil, err
	}
	for _, value := range recurringOccurrences {
		bookData.RecurringOccurrences = append(bookData.RecurringOccurrences, RecurringOccurrenceData{
			ID: value.ID, RuleID: value.RuleID, ScheduledAt: value.ScheduledAt.UTC().Format(time.RFC3339Nano),
			IdempotencyKey: value.IdempotencyKey, Status: value.Status, Version: value.Version,
			TransactionPublicID: value.TransactionPublicID, ConfirmedAt: formatTime(value.ConfirmedAt), SkippedAt: formatTime(value.SkippedAt),
			CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), UpdatedAt: value.UpdatedAt.UTC().Format(time.RFC3339Nano),
		})
	}

	var transactions []struct {
		ID                   string    `gorm:"column:id"`
		Merchant             string    `gorm:"column:merchant"`
		Note                 string    `gorm:"column:note"`
		Kind                 string    `gorm:"column:kind"`
		Status               string    `gorm:"column:status"`
		AmountFen            int64     `gorm:"column:amount_fen"`
		SourceAccountID      string    `gorm:"column:source_account_id"`
		DestinationAccountID *string   `gorm:"column:destination_account_id"`
		CategoryID           *string   `gorm:"column:category_id"`
		OccurredAt           time.Time `gorm:"column:occurred_at"`
		CreatedAt            time.Time `gorm:"column:created_at"`
		Version              int64     `gorm:"column:version"`
	}
	err = r.db.WithContext(ctx).Raw(`SELECT t.public_id AS id, t.merchant, t.note, t.kind, t.status, t.amount_fen,
		sa.public_id AS source_account_id, da.public_id AS destination_account_id, c.public_id AS category_id,
		t.occurred_at, t.created_at, t.version
		FROM finance_transactions t JOIN finance_accounts sa ON sa.id=t.source_account_id
		LEFT JOIN finance_accounts da ON da.id=t.destination_account_id LEFT JOIN finance_categories c ON c.id=t.category_id
		WHERE t.book_id = ? AND t.deleted_at IS NULL ORDER BY t.occurred_at DESC, t.public_id DESC`, book.ID).Scan(&transactions).Error
	if err != nil {
		return nil, err
	}
	for _, value := range transactions {
		bookData.Transactions = append(bookData.Transactions, TransactionData{ID: value.ID, Merchant: value.Merchant, Note: value.Note, Kind: value.Kind, Status: value.Status, AmountFen: value.AmountFen, SourceAccountID: value.SourceAccountID, DestinationAccountID: value.DestinationAccountID, CategoryID: value.CategoryID, OccurredAt: value.OccurredAt.UTC().Format(time.RFC3339Nano), CreatedAt: value.CreatedAt.UTC().Format(time.RFC3339Nano), Version: value.Version})
	}

	var budgets []BudgetData
	if err := r.db.WithContext(ctx).Raw(`SELECT b.public_id AS id, c.name AS category, b.period, b.limit_fen
		FROM finance_budgets b JOIN finance_categories c ON c.id=b.category_id WHERE b.book_id = ? ORDER BY b.period DESC, c.name`, book.ID).Scan(&budgets).Error; err != nil {
		return nil, err
	}
	bookData.Budgets = budgets

	var goals []struct {
		ID        string    `gorm:"column:id"`
		Name      string    `gorm:"column:name"`
		TargetFen int64     `gorm:"column:target_fen"`
		SavedFen  int64     `gorm:"column:saved_fen"`
		DueAt     time.Time `gorm:"column:due_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT public_id AS id, name, target_fen, saved_fen, due_at FROM finance_savings_goals WHERE book_id = ? ORDER BY due_at, public_id`, book.ID).Scan(&goals).Error; err != nil {
		return nil, err
	}
	for _, value := range goals {
		bookData.Goals = append(bookData.Goals, GoalData{ID: value.ID, Name: value.Name, TargetFen: value.TargetFen, SavedFen: value.SavedFen, DueAt: value.DueAt.UTC().Format(time.RFC3339Nano)})
	}

	var statements []struct {
		ID               string    `gorm:"column:id"`
		AccountID        string    `gorm:"column:account_id"`
		Period           string    `gorm:"column:period"`
		DueAt            time.Time `gorm:"column:due_at"`
		OpeningAmountFen int64     `gorm:"column:opening_amount_fen"`
		TotalFen         int64     `gorm:"column:total_fen"`
		PaidFen          int64     `gorm:"column:paid_fen"`
		Status           string    `gorm:"column:status"`
		Version          int64     `gorm:"column:version"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT s.public_id AS id, a.public_id AS account_id, s.period, s.due_at, s.opening_amount_fen, s.total_fen, s.paid_fen, s.status, s.version
		FROM finance_credit_card_statements s JOIN finance_accounts a ON a.id=s.account_id WHERE s.book_id = ? ORDER BY s.due_at, s.public_id`, book.ID).Scan(&statements).Error; err != nil {
		return nil, err
	}
	for _, value := range statements {
		bookData.Statements = append(bookData.Statements, StatementData{ID: value.ID, AccountID: value.AccountID, Period: value.Period, DueAt: value.DueAt.UTC().Format(time.RFC3339Nano), OpeningAmountFen: value.OpeningAmountFen, TotalFen: value.TotalFen, PaidFen: value.PaidFen, Status: value.Status, Version: value.Version})
	}

	var liabilities []struct {
		ID                string    `gorm:"column:id"`
		Name              string    `gorm:"column:name"`
		BalanceFen        int64     `gorm:"column:balance_fen"`
		MonthlyPaymentFen int64     `gorm:"column:monthly_payment_fen"`
		NextDueAt         time.Time `gorm:"column:next_due_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT public_id AS id, name, balance_fen, monthly_payment_fen, next_due_at FROM finance_liabilities WHERE book_id = ? ORDER BY next_due_at, public_id`, book.ID).Scan(&liabilities).Error; err != nil {
		return nil, err
	}
	for _, value := range liabilities {
		bookData.Liabilities = append(bookData.Liabilities, LiabilityData{ID: value.ID, Name: value.Name, BalanceFen: value.BalanceFen, MonthlyPaymentFen: value.MonthlyPaymentFen, NextDueAt: value.NextDueAt.UTC().Format(time.RFC3339Nano)})
	}

	var baseline struct {
		MonthlyIncomeFen     int64     `gorm:"column:monthly_income_fen"`
		MonthlyFixedCostsFen int64     `gorm:"column:monthly_fixed_costs_fen"`
		MonthlyGoalFen       int64     `gorm:"column:monthly_goal_fen"`
		UpdatedAt            time.Time `gorm:"column:updated_at"`
	}
	baselineResult := r.db.WithContext(ctx).Where("book_id = ?", book.ID).Table("finance_cashflow_baselines").First(&baseline)
	if baselineResult.Error == nil {
		bookData.Baseline = &BaselineData{MonthlyIncomeFen: baseline.MonthlyIncomeFen, MonthlyFixedCostsFen: baseline.MonthlyFixedCostsFen, MonthlyGoalFen: baseline.MonthlyGoalFen, UpdatedAt: baseline.UpdatedAt.UTC().Format(time.RFC3339Nano)}
	} else if !errors.Is(baselineResult.Error, gorm.ErrRecordNotFound) {
		return nil, baselineResult.Error
	}
	return &Snapshot{Scope: ScopeBook, Book: bookData}, nil
}

func (r *repository) BuildBookByID(ctx context.Context, accountID, bookID uint) (*Snapshot, error) {
	if accountID == 0 || bookID == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "导出账本参数无效")
	}
	var publicID string
	result := r.db.WithContext(ctx).Table("finance_books").Select("public_id").Where("id = ?", bookID).Scan(&publicID)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 || publicID == "" {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "账本不存在")
	}
	return r.BuildBook(ctx, accountID, publicID)
}

type bookRow struct {
	ID             uint      `gorm:"column:id"`
	PublicID       string    `gorm:"column:public_id"`
	OwnerAccountID uint      `gorm:"column:owner_account_id"`
	Name           string    `gorm:"column:name"`
	Kind           string    `gorm:"column:kind"`
	Timezone       string    `gorm:"column:timezone"`
	Currency       string    `gorm:"column:currency"`
	Version        int64     `gorm:"column:version"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (r *repository) ownerBook(ctx context.Context, accountID uint, publicID string) (*bookRow, error) {
	var book bookRow
	result := r.db.WithContext(ctx).Table("finance_books").Where("public_id = ?", publicID).First(&book)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "账本不存在")
	}
	if result.Error != nil {
		return nil, result.Error
	}
	if book.OwnerAccountID != accountID {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "只有账本所有者可以导出整本账本")
	}
	var member struct {
		Role string `gorm:"column:role"`
	}
	memberResult := r.db.WithContext(ctx).Table("finance_book_members").Select("role").Where("book_id = ? AND account_id = ?", book.ID, accountID).First(&member)
	if memberResult.Error != nil || member.Role != "owner" {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "只有账本所有者可以导出整本账本")
	}
	return &book, nil
}

func (r *repository) getTask(ctx context.Context, publicID string) (*types.FinanceExportTask, error) {
	if publicID == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "导出任务ID不能为空")
	}
	var task types.FinanceExportTask
	result := r.db.WithContext(ctx).Where("public_id = ?", publicID).First(&task)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "导出任务不存在")
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &task, nil
}

func taskAt(task *types.FinanceExportTask, now time.Time) *types.FinanceExportTask {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	if (task.Status == StatusPreparing || task.Status == StatusReady) && !task.ExpiresAt.After(now) {
		view := *task
		view.Status = StatusExpired
		return &view
	}
	return task
}

func newPublicID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

func newDownloadToken() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	plain := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	return plain, hex.EncodeToString(sum[:]), nil
}
