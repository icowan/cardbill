package financecore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	WithinTransaction(ctx context.Context, fn func(Repository) error) error
	FindOrCreateDevUser(ctx context.Context, identity, displayName string) (*model.FinanceUser, error)
	FindOrCreateWechatUser(ctx context.Context, openID, displayName, policyVersion, ciphertext, keyVersion string, consentedAt *time.Time) (*model.FinanceUser, error)
	GetUser(ctx context.Context, accountID uint) (*model.FinanceUser, error)
	UpdateUser(ctx context.Context, accountID uint, displayName string) (*model.FinanceUser, error)
	GetUserProfile(ctx context.Context, accountID uint) (*model.FinanceUserProfile, error)
	UpdatePrivacyConsent(ctx context.Context, accountID uint, policyVersion string, consentedAt time.Time) (*model.FinanceUserProfile, error)
	GetWechatIdentity(ctx context.Context, accountID uint) (*model.FinanceWechatIdentity, error)
	CompleteOnboarding(ctx context.Context, accountID uint, idempotencyKey, bodyHash, policyVersion string, input OnboardingInput) (*OnboardingResult, error)
	CreateRefreshToken(ctx context.Context, token *model.FinanceRefreshToken) error
	RotateRefreshToken(ctx context.Context, tokenHash, nextHash string, nextExpiry time.Time) (*model.FinanceRefreshToken, error)
	RevokeTokenFamily(ctx context.Context, familyID string) error
	ListBooks(ctx context.Context, accountID uint) ([]model.FinanceBook, error)
	CreateBook(ctx context.Context, accountID uint, name string) (*model.FinanceBook, error)
	CreateBookWithKind(ctx context.Context, accountID uint, name, kind string) (*model.FinanceBook, error)
	GetAuthorizedBook(ctx context.Context, accountID uint, publicID string) (*model.FinanceBook, error)
	GetWritableBook(ctx context.Context, accountID uint, publicID string) (*model.FinanceBook, error)
	ListBookMembers(ctx context.Context, accountID uint, bookPublicID string) ([]BookMember, error)
	CreateBookInvitation(ctx context.Context, accountID uint, bookPublicID, role string) (*BookInvitation, error)
	PreviewInvitation(ctx context.Context, accountID uint, token string) (*InvitationPreview, error)
	AcceptInvitation(ctx context.Context, accountID uint, token string) (*model.FinanceBook, error)
	UpdateBookMemberRole(ctx context.Context, accountID uint, bookPublicID, memberPublicID, role string) error
	RemoveBookMember(ctx context.Context, accountID uint, bookPublicID, memberPublicID string) error
	TransferBookOwnership(ctx context.Context, accountID uint, bookPublicID, memberPublicID string) error
	LeaveBook(ctx context.Context, accountID uint, bookPublicID string) error
	GetNotificationPreferences(ctx context.Context, accountID uint, bookPublicID string) (*NotificationPreferences, error)
	UpdateNotificationPreferences(ctx context.Context, accountID uint, bookPublicID string, weeklyReportReminder, cardDueReminder bool) (*NotificationPreferences, error)
	RecordNotificationSubscriptions(ctx context.Context, accountID uint, decisions, modes map[string]string) ([]NotificationSubscription, error)
	UpdateWechatIdentity(ctx context.Context, accountID uint, openID, ciphertext, keyVersion string) error
	ScheduleNotificationDeliveries(ctx context.Context, now time.Time) error
	LeaseNotificationDeliveries(ctx context.Context, owner string, now, leaseUntil time.Time, limit int) ([]NotificationDelivery, error)
	GetNotificationDispatchTarget(ctx context.Context, deliveryID uint) (*NotificationDispatchTarget, error)
	FinishNotificationDelivery(ctx context.Context, deliveryID uint, owner, status, lastError string, nextAttemptAt *time.Time) error
	ListAccounts(ctx context.Context, accountID uint, bookPublicID string) ([]AccountBalance, error)
	CreateAccount(ctx context.Context, accountID uint, bookPublicID string, input AccountInput) (*AccountBalance, error)
	UpdateAccount(ctx context.Context, accountID uint, bookPublicID, publicID string, includeInNetWorth bool) (*AccountBalance, error)
	UpdateAccountDetails(ctx context.Context, accountID uint, bookPublicID, publicID string, input AccountPatchInput) (*AccountBalance, error)
	ListCategories(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceCategory, error)
	CreateCategory(ctx context.Context, accountID uint, bookPublicID string, input CategoryInput) (*model.FinanceCategory, error)
	CreateTransaction(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input TransactionInput) (*TransactionDTO, error)
	ListTransactions(ctx context.Context, accountID uint, bookPublicID string, filter TransactionFilter) (*TransactionPage, error)
	ListDeletedTransactions(ctx context.Context, accountID uint, bookPublicID string) ([]TransactionDTO, error)
	GetTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string) (*TransactionDTO, error)
	UpdateTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, input TransactionInput, expectedVersion int64) (*TransactionDTO, error)
	DeleteTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64) error
	RestoreTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64) (*TransactionDTO, error)
	GetBaseline(ctx context.Context, accountID uint, bookPublicID string) (*model.FinanceCashflowBaseline, error)
	SaveBaseline(ctx context.Context, accountID uint, bookPublicID string, income, fixed, goal int64) (*model.FinanceCashflowBaseline, error)
	ListBudgets(ctx context.Context, accountID uint, bookPublicID string) ([]BudgetDTO, error)
	SaveBudget(ctx context.Context, accountID uint, bookPublicID string, input BudgetInput) (*BudgetDTO, error)
	UpdateBudget(ctx context.Context, accountID uint, bookPublicID, publicID string, input BudgetUpdateInput) (*BudgetDTO, error)
	ListGoals(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceSavingsGoal, error)
	SaveGoal(ctx context.Context, accountID uint, bookPublicID string, input GoalInput) (*model.FinanceSavingsGoal, error)
	ListStatements(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceCreditCardStatement, error)
	ListLiabilities(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceLiability, error)
	CreateLiability(ctx context.Context, accountID uint, bookPublicID string, input LiabilityInput) (*model.FinanceLiability, error)
	UpdateLiability(ctx context.Context, accountID uint, bookPublicID, publicID string, input LiabilityPatchInput) (*model.FinanceLiability, error)
	DeleteLiability(ctx context.Context, accountID uint, bookPublicID, publicID string) error
	SaveStatement(ctx context.Context, accountID uint, bookPublicID string, input StatementInput) (*model.FinanceCreditCardStatement, error)
	RecordRepayment(ctx context.Context, accountID uint, bookPublicID, statementPublicID string, input RepaymentInput) (*RepaymentResult, error)
	ValidateRecognitionTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []RecognitionTransactionInput, requireExisting bool) error
	RecordRecognitionRepayment(ctx context.Context, accountID uint, bookPublicID string, input RecognitionRepaymentInput) (*TransactionDTO, error)
	Report(ctx context.Context, accountID uint, bookPublicID string, from, to time.Time) (*ReportData, error)
	GetReportAction(ctx context.Context, accountID uint, bookPublicID, weekStart string) (string, error)
	SaveReportAction(ctx context.Context, accountID uint, bookPublicID, weekStart, action string) error
	IsTaskDismissed(ctx context.Context, accountID uint, bookPublicID, taskKey string) (bool, error)
	DismissTask(ctx context.Context, accountID uint, bookPublicID, taskKey string) error
}

type AccountInput struct {
	Name, Type, Institution string
	OpeningBalanceFen       int64
	LastFour                string
	RecognitionAliases      []string
}
type AccountPatchInput struct {
	Name               *string
	Type               *string
	Institution        *string
	BalanceFen         *int64
	LastFour           *string
	RecognitionAliases *[]string
	IncludeInNetWorth  *bool
}
type AccountBalance struct {
	InternalID                            uint
	ID, Name, Type, Institution, LastFour string
	RecognitionAliases                    []string
	IncludeInNetWorth, TypeEditable       bool
	BalanceFen                            int64
}
type TransactionInput struct {
	Merchant, Note, Kind, SourceAccountID, DestinationAccountID, CategoryID string
	AmountFen                                                               int64
	OccurredAt                                                              time.Time
}
type CategoryInput struct {
	Name, Kind string
}
type TransactionFilter struct {
	Status, Category, CategoryID, Month string
	BeforeOccurredAt                    *time.Time
	BeforePublicID                      string
	Limit                               int
}
type TransactionPage struct {
	Items               []TransactionDTO
	Next                string
	IncomeFen, SpentFen int64
}
type TransactionDTO struct {
	RepaymentLink, StatementID                              string
	ID, Merchant, Note, Kind, Status, AccountName, Category string
	SourceAccountID, DestinationAccountID, CategoryID       string
	AmountFen                                               int64
	OccurredAt, CreatedAt                                   time.Time
	DeletedAt                                               *time.Time
	Version                                                 int64
}
type BudgetInput struct {
	ID, CategoryID, Category, Period string
	LimitFen                         int64
}
type BudgetDTO struct {
	ID, CategoryID, Category, Period string
	LimitFen, SpentFen               int64
}
type BudgetUpdateInput struct {
	CategoryID, Category, Period string
	LimitFen                     int64
}
type GoalInput struct {
	ID, Name            string
	TargetFen, SavedFen int64
	DueAt               time.Time
}
type StatementInput struct {
	ID, AccountID, Period      string
	DueAt                      time.Time
	OpeningAmountFen, TotalFen int64
}
type RecognitionRepaymentInput struct {
	StatementPublicID    string
	SourceAccountID      string
	DestinationAccountID string
	IdempotencyKey       string
	BodyHash             string
	Merchant             string
	Note                 string
	AmountFen            int64
	OccurredAt           time.Time
}

type RecognitionTransactionInput struct {
	TransactionInput
	StatementPublicID string
	IdempotencyKey    string
	BodyHash          string
}
type LiabilityInput struct {
	ID, Name                      string
	BalanceFen, MonthlyPaymentFen int64
	NextDueAt                     time.Time
}
type LiabilityPatchInput struct {
	Name              *string
	BalanceFen        *int64
	MonthlyPaymentFen *int64
	NextDueAt         *time.Time
}
type CategoryAmount struct {
	Name      string
	AmountFen int64
}
type ReportData struct {
	Daily               map[string]int64
	SpentFen, IncomeFen int64
	TransactionCount    int64
	Categories          []CategoryAmount
	Recent              []TransactionDTO
}

type OnboardingInput struct {
	PrimaryGoal           string
	BookName              string
	BookKind              string
	MonthlyIncomeFen      int64
	MonthlyFixedCostsFen  int64
	MonthlyGoalFen        int64
	Accounts              []AccountInput
	WeeklyReportReminder  bool
	CardDueReminder       bool
	SubscriptionDecisions map[string]string
	SubscriptionModes     map[string]string
}

type OnboardingAccount struct {
	ID                string
	Name              string
	Type              string
	Institution       string
	OpeningBalanceFen int64
}

type OnboardingResult struct {
	BookID      string
	BookName    string
	BookKind    string
	BookRole    string
	PrimaryGoal string
	Accounts    []OnboardingAccount
}

type BookMember struct {
	ID        string
	AccountID string
	Name      string
	Role      string
}

type BookInvitation struct {
	ID        string
	BookID    string
	Role      string
	Token     string
	ExpiresAt time.Time
}

type InvitationPreview struct {
	BookID    string
	BookName  string
	Role      string
	ExpiresAt time.Time
}

type NotificationSubscription struct {
	TemplateCode          string
	Mode                  string
	State                 string
	AvailableGrants       int
	RequiresAuthorization bool
}

type NotificationPreferences struct {
	WeeklyReportReminder bool
	CardDueReminder      bool
	Subscriptions        []NotificationSubscription
}

type NotificationDelivery struct {
	ID           uint
	BookID       uint
	AccountID    uint
	TemplateCode string
	Kind         string
	SubjectKey   string
	ScheduledAt  time.Time
	Attempts     int
}

type NotificationDispatchTarget struct {
	DeliveryID            uint   `gorm:"column:delivery_id"`
	AccountID             uint   `gorm:"column:account_id"`
	TemplateCode          string `gorm:"column:template_code"`
	OpenIDCiphertext      string `gorm:"column:openid_ciphertext"`
	OpenIDKeyVersion      string `gorm:"column:openid_key_version"`
	Mode                  string `gorm:"column:mode"`
	State                 string `gorm:"column:state"`
	AvailableGrants       int    `gorm:"column:available_grants"`
	RequiresAuthorization bool   `gorm:"column:requires_authorization"`
}

type repository struct{ db *gorm.DB }

func New(db *gorm.DB) Repository { return &repository{db: db} }

func (r *repository) WithinTransaction(ctx context.Context, fn func(Repository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(&repository{db: tx}) })
}

func newPublicID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}
func identityHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func notFound(message string) error { return encode.NewFinanceError(encode.FinanceNotFound, message) }
func conflict(message string) error { return encode.NewFinanceError(encode.FinanceConflict, message) }

func (r *repository) FindOrCreateDevUser(ctx context.Context, identity, displayName string) (*model.FinanceUser, error) {
	var result model.FinanceUser
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		tx := repo.(*repository).db
		var binding model.FinanceWechatIdentity
		hash := identityHash(identity)
		err := tx.Where("openid_hash = ?", hash).First(&binding).Error
		if err == nil {
			return tx.First(&result, binding.UserID).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now().UTC()
		result = model.FinanceUser{PublicID: newPublicID(), DisplayName: displayName, Status: "active", CreatedAt: now, UpdatedAt: now}
		if err := tx.Create(&result).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.FinanceWechatIdentity{UserID: result.ID, OpenIDHash: hash, CreatedAt: now}).Error; err != nil {
			return err
		}
		_, err = repo.CreateBook(ctx, result.ID, "我的明账")
		return err
	})
	return &result, err
}

func (r *repository) FindOrCreateWechatUser(ctx context.Context, openID, displayName, policyVersion, ciphertext, keyVersion string, consentedAt *time.Time) (*model.FinanceUser, error) {
	if openID == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "微信身份不能为空")
	}
	var result model.FinanceUser
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		tx := repo.(*repository).db
		hash := identityHash(openID)
		var binding model.FinanceWechatIdentity
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("openid_hash = ?", hash).First(&binding).Error
		now := time.Now().UTC()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			name := displayName
			if name == "" {
				name = "明账用户"
			}
			result = model.FinanceUser{PublicID: newPublicID(), DisplayName: name, Status: "onboarding", CreatedAt: now, UpdatedAt: now}
			if err := tx.Create(&result).Error; err != nil {
				return err
			}
			binding = model.FinanceWechatIdentity{UserID: result.ID, OpenIDHash: hash, OpenIDCiphertext: ciphertext, OpenIDKeyVersion: keyVersion, CreatedAt: now}
			if err := tx.Create(&binding).Error; err != nil {
				return err
			}
			profile := model.FinanceUserProfile{AccountID: result.ID, PrivacyPolicyVersion: policyVersion, PrivacyConsentedAt: consentedAt, OnboardingPath: "organizer", CreatedAt: now, UpdatedAt: now}
			return tx.Create(&profile).Error
		}
		if err != nil {
			return err
		}
		if err := tx.First(&result, binding.UserID).Error; err != nil {
			return err
		}
		if displayName != "" && displayName != result.DisplayName {
			if err := tx.Model(&result).Updates(map[string]any{"display_name": displayName, "updated_at": now}).Error; err != nil {
				return err
			}
			result.DisplayName = displayName
		}
		if ciphertext != "" {
			if err := tx.Model(&binding).Updates(map[string]any{"openid_ciphertext": ciphertext, "openid_key_version": keyVersion}).Error; err != nil {
				return err
			}
		}
		var profile model.FinanceUserProfile
		profileErr := tx.Where("account_id = ?", result.ID).First(&profile).Error
		if errors.Is(profileErr, gorm.ErrRecordNotFound) {
			profile = model.FinanceUserProfile{AccountID: result.ID, OnboardingPath: "organizer", CreatedAt: now, UpdatedAt: now}
			if consentedAt != nil {
				profile.PrivacyPolicyVersion = policyVersion
				profile.PrivacyConsentedAt = consentedAt
			}
			if err := tx.Create(&profile).Error; err != nil {
				return err
			}
		} else if profileErr != nil {
			return profileErr
		} else if consentedAt != nil {
			if err := tx.Model(&profile).Updates(map[string]any{"privacy_policy_version": policyVersion, "privacy_consented_at": consentedAt, "updated_at": now}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return &result, err
}

func (r *repository) GetUser(ctx context.Context, accountID uint) (*model.FinanceUser, error) {
	var v model.FinanceUser
	if err := r.db.WithContext(ctx).First(&v, accountID).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("用户不存在")
	} else if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *repository) UpdateUser(ctx context.Context, accountID uint, displayName string) (*model.FinanceUser, error) {
	if displayName == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "显示名称不能为空")
	}
	if err := r.db.WithContext(ctx).Model(&model.FinanceUser{}).Where("id = ?", accountID).Updates(map[string]any{"display_name": displayName, "updated_at": time.Now().UTC()}).Error; err != nil {
		return nil, err
	}
	return r.GetUser(ctx, accountID)
}

func (r *repository) GetUserProfile(ctx context.Context, accountID uint) (*model.FinanceUserProfile, error) {
	var profile model.FinanceUserProfile
	err := r.db.WithContext(ctx).Where("account_id = ?", accountID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &profile, err
}

func (r *repository) UpdatePrivacyConsent(ctx context.Context, accountID uint, policyVersion string, consentedAt time.Time) (*model.FinanceUserProfile, error) {
	if policyVersion == "" || consentedAt.IsZero() {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "隐私政策版本或同意时间无效")
	}
	if _, err := r.GetUser(ctx, accountID); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	var profile model.FinanceUserProfile
	err := r.db.WithContext(ctx).Where("account_id = ?", accountID).Assign(map[string]any{
		"privacy_policy_version": policyVersion,
		"privacy_consented_at":   consentedAt.UTC(),
		"updated_at":             now,
	}).Attrs(model.FinanceUserProfile{AccountID: accountID, OnboardingPath: "organizer", CreatedAt: now}).FirstOrCreate(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *repository) GetWechatIdentity(ctx context.Context, accountID uint) (*model.FinanceWechatIdentity, error) {
	var identity model.FinanceWechatIdentity
	err := r.db.WithContext(ctx).Where("user_id = ?", accountID).First(&identity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("微信身份不存在")
	}
	return &identity, err
}

func (r *repository) CreateRefreshToken(ctx context.Context, token *model.FinanceRefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}
func (r *repository) RotateRefreshToken(ctx context.Context, tokenHash, nextHash string, nextExpiry time.Time) (*model.FinanceRefreshToken, error) {
	var next model.FinanceRefreshToken
	var reusedFamily string
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		tx := repo.(*repository).db
		var current model.FinanceRefreshToken
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", tokenHash).First(&current).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return encode.NewFinanceError(encode.FinanceUnauthorized, "刷新令牌无效")
		} else if err != nil {
			return err
		}
		if current.Status != "active" {
			reusedFamily = current.FamilyID
			return encode.NewFinanceError(encode.FinanceUnauthorized, "检测到刷新令牌重用，会话已撤销")
		}
		now := time.Now().UTC()
		if current.ExpiresAt.Before(now) {
			return encode.NewFinanceError(encode.FinanceUnauthorized, "刷新令牌已过期")
		}
		if err := tx.Model(&current).Updates(map[string]any{"status": "rotated", "rotated_at": now}).Error; err != nil {
			return err
		}
		next = model.FinanceRefreshToken{UserID: current.UserID, FamilyID: current.FamilyID, Generation: current.Generation + 1, TokenHash: nextHash, Status: "active", ExpiresAt: nextExpiry, CreatedAt: now}
		return tx.Create(&next).Error
	})
	if reusedFamily != "" {
		if revokeErr := r.RevokeTokenFamily(ctx, reusedFamily); revokeErr != nil {
			return nil, revokeErr
		}
	}
	return &next, err
}
func (r *repository) RevokeTokenFamily(ctx context.Context, familyID string) error {
	return r.db.WithContext(ctx).Model(&model.FinanceRefreshToken{}).Where("family_id = ?", familyID).Update("status", "revoked").Error
}

func (r *repository) ListBooks(ctx context.Context, accountID uint) ([]model.FinanceBook, error) {
	var out []model.FinanceBook
	err := r.db.WithContext(ctx).
		Select("finance_books.*, finance_book_members.role AS role").
		Joins("JOIN finance_book_members ON finance_book_members.book_id = finance_books.id AND finance_book_members.account_id = ?", accountID).
		Order("finance_books.created_at").Find(&out).Error
	return out, err
}
func (r *repository) CreateBook(ctx context.Context, accountID uint, name string) (*model.FinanceBook, error) {
	return r.CreateBookWithKind(ctx, accountID, name, "personal")
}

func (r *repository) CreateBookWithKind(ctx context.Context, accountID uint, name, kind string) (*model.FinanceBook, error) {
	if name == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "账本名称不能为空")
	}
	if kind != "personal" && kind != "family" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "账本类型无效")
	}
	now := time.Now().UTC()
	v := model.FinanceBook{PublicID: newPublicID(), OwnerAccountID: accountID, Name: name, Kind: kind, Timezone: "Asia/Shanghai", Currency: "CNY", Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Create(&v).Error; err != nil {
		return nil, err
	}
	member := model.FinanceBookMember{PublicID: newPublicID(), BookID: v.ID, AccountID: accountID, Role: "owner", CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Create(&member).Error; err != nil {
		return nil, err
	}
	defaults := []model.FinanceCategory{{PublicID: newPublicID(), BookID: v.ID, Name: "餐饮", Kind: "expense", CreatedAt: now}, {PublicID: newPublicID(), BookID: v.ID, Name: "交通", Kind: "expense", CreatedAt: now}, {PublicID: newPublicID(), BookID: v.ID, Name: "居住", Kind: "expense", CreatedAt: now}, {PublicID: newPublicID(), BookID: v.ID, Name: "工资", Kind: "income", CreatedAt: now}}
	if err := r.db.WithContext(ctx).Create(&defaults).Error; err != nil {
		return nil, err
	}
	v.Role = "owner"
	return &v, nil
}
func (r *repository) GetAuthorizedBook(ctx context.Context, accountID uint, publicID string) (*model.FinanceBook, error) {
	return r.getBookWithCapability(ctx, accountID, publicID, "read")
}

func (r *repository) GetWritableBook(ctx context.Context, accountID uint, publicID string) (*model.FinanceBook, error) {
	return r.getBookWithCapability(ctx, accountID, publicID, "write")
}

func (r *repository) getBookWithCapability(ctx context.Context, accountID uint, publicID, capability string) (*model.FinanceBook, error) {
	var v model.FinanceBook
	roles := []string{"owner", "editor", "viewer"}
	if capability == "write" {
		roles = []string{"owner", "editor"}
	} else if capability == "manage" {
		roles = []string{"owner"}
	}
	err := r.db.WithContext(ctx).
		Select("finance_books.*, finance_book_members.role AS role").
		Joins("JOIN finance_book_members ON finance_book_members.book_id = finance_books.id AND finance_book_members.account_id = ?", accountID).
		Where("finance_books.public_id = ? AND finance_book_members.role IN ?", publicID, roles).
		First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
	}
	return &v, err
}

func (r *repository) ListAccounts(ctx context.Context, accountID uint, bookPublicID string) ([]AccountBalance, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	type row struct {
		ID                                                       uint
		PublicID, Name, Type, Institution, LastFour, AliasesJSON string
		IncludeInNetWorth, TypeEditable                          bool
		OpeningBalanceFen, Delta                                 int64
	}
	var rows []row
	err = r.db.WithContext(ctx).Raw(`SELECT a.id,a.public_id,a.name,a.type,a.institution,a.last_four,a.recognition_aliases aliases_json,a.include_in_net_worth,a.opening_balance_fen,COALESCE(SUM(CASE WHEN p.side='debit' THEN p.amount_fen ELSE -p.amount_fen END),0) delta,(NOT EXISTS (SELECT 1 FROM finance_journal_lines jl WHERE jl.account_id=a.id) AND NOT EXISTS (SELECT 1 FROM finance_credit_card_statements cs WHERE cs.account_id=a.id) AND NOT EXISTS (SELECT 1 FROM finance_recurring_rules rr WHERE rr.account_id=a.id)) type_editable FROM finance_accounts a LEFT JOIN finance_current_postings p ON p.account_id=a.id WHERE a.book_id=? GROUP BY a.id,a.public_id,a.name,a.type,a.institution,a.last_four,a.recognition_aliases,a.include_in_net_worth,a.opening_balance_fen ORDER BY a.id`, book.ID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]AccountBalance, 0, len(rows))
	for _, v := range rows {
		aliases := []string{}
		if err := json.Unmarshal([]byte(v.AliasesJSON), &aliases); err != nil {
			return nil, fmt.Errorf("decode account recognition aliases: %w", err)
		}
		out = append(out, AccountBalance{InternalID: v.ID, ID: v.PublicID, Name: v.Name, Type: v.Type, Institution: v.Institution, LastFour: v.LastFour, RecognitionAliases: aliases, IncludeInNetWorth: v.IncludeInNetWorth, TypeEditable: v.TypeEditable, BalanceFen: v.OpeningBalanceFen + v.Delta})
	}
	return out, nil
}
func (r *repository) CreateAccount(ctx context.Context, accountID uint, bookPublicID string, input AccountInput) (*AccountBalance, error) {
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	institution := strings.TrimSpace(input.Institution)
	lastFour, aliases, aliasesJSON, err := validateAccountRecognitionMetadata(input.LastFour, input.RecognitionAliases)
	if err != nil || name == "" || len([]rune(name)) > 64 || len([]rune(institution)) > 128 || !validFinanceAccountType(input.Type) {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "账户资料无效")
	}
	now := time.Now().UTC()
	v := model.FinanceAccount{PublicID: newPublicID(), BookID: book.ID, Name: name, Type: input.Type, Institution: institution, LastFour: lastFour, RecognitionAliases: aliasesJSON, IncludeInNetWorth: true, OpeningBalanceFen: input.OpeningBalanceFen, CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Create(&v).Error; err != nil {
		return nil, err
	}
	return &AccountBalance{InternalID: v.ID, ID: v.PublicID, Name: v.Name, Type: v.Type, Institution: v.Institution, LastFour: lastFour, RecognitionAliases: aliases, IncludeInNetWorth: v.IncludeInNetWorth, TypeEditable: true, BalanceFen: v.OpeningBalanceFen}, nil
}
func (r *repository) UpdateAccount(ctx context.Context, accountID uint, bookPublicID, publicID string, includeInNetWorth bool) (*AccountBalance, error) {
	return r.UpdateAccountDetails(ctx, accountID, bookPublicID, publicID, AccountPatchInput{IncludeInNetWorth: &includeInNetWorth})
}

var accountLastFourPattern = regexp.MustCompile(`^[0-9]{4}$`)

func validFinanceAccountType(value string) bool {
	return map[string]bool{"cash": true, "debit": true, "credit": true, "loan": true}[value]
}

func containsPotentialFullAccountNumber(value string) bool {
	digits := 0
	for _, char := range value {
		if unicode.IsDigit(char) {
			digits++
			if digits >= 8 {
				return true
			}
		}
	}
	return false
}

func validateAccountRecognitionMetadata(lastFour string, aliases []string) (string, []string, string, error) {
	lastFour = strings.TrimSpace(lastFour)
	if lastFour != "" && !accountLastFourPattern.MatchString(lastFour) {
		return "", nil, "", encode.NewFinanceError(encode.FinanceValidation, "账户尾号必须是四位数字")
	}
	if len(aliases) > 10 {
		return "", nil, "", encode.NewFinanceError(encode.FinanceValidation, "账户识别别名不能超过 10 个")
	}
	normalized := make([]string, 0, len(aliases))
	seen := map[string]bool{}
	for _, value := range aliases {
		alias := strings.TrimSpace(value)
		if alias == "" {
			continue
		}
		if len([]rune(alias)) > 32 || containsPotentialFullAccountNumber(alias) {
			return "", nil, "", encode.NewFinanceError(encode.FinanceValidation, "账户识别别名无效")
		}
		key := strings.ToLower(alias)
		if seen[key] {
			continue
		}
		seen[key] = true
		normalized = append(normalized, alias)
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return "", nil, "", err
	}
	return lastFour, normalized, string(encoded), nil
}

func (r *repository) UpdateAccountDetails(ctx context.Context, accountID uint, bookPublicID, publicID string, input AccountPatchInput) (*AccountBalance, error) {
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	publicID = strings.TrimSpace(publicID)
	if publicID == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "账户参数无效")
	}
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var account model.FinanceAccount
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=?", book.ID, publicID).First(&account).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("账户不存在")
		}
		if err != nil {
			return err
		}
		updates := map[string]any{}
		if input.Name != nil {
			value := strings.TrimSpace(*input.Name)
			if value == "" || len([]rune(value)) > 64 {
				return encode.NewFinanceError(encode.FinanceValidation, "账户名称无效")
			}
			updates["name"] = value
		}
		if input.Institution != nil {
			value := strings.TrimSpace(*input.Institution)
			if len([]rune(value)) > 128 {
				return encode.NewFinanceError(encode.FinanceValidation, "金融机构名称无效")
			}
			updates["institution"] = value
		}
		if input.Type != nil {
			value := strings.TrimSpace(*input.Type)
			if !validFinanceAccountType(value) {
				return encode.NewFinanceError(encode.FinanceValidation, "账户类型无效")
			}
			if value != account.Type {
				var dependencies int64
				if err := tx.Raw(`SELECT (SELECT COUNT(1) FROM finance_journal_lines WHERE account_id=?) + (SELECT COUNT(1) FROM finance_credit_card_statements WHERE account_id=?) + (SELECT COUNT(1) FROM finance_recurring_rules WHERE account_id=?)`, account.ID, account.ID, account.ID).Scan(&dependencies).Error; err != nil {
					return err
				}
				if dependencies != 0 {
					return conflict("已有流水、账单或周期规则的账户不能更改类型")
				}
				updates["type"] = value
			}
		}
		if input.LastFour != nil || input.RecognitionAliases != nil {
			lastFour := account.LastFour
			aliases := []string{}
			if err := json.Unmarshal([]byte(account.RecognitionAliases), &aliases); err != nil {
				return fmt.Errorf("decode account recognition aliases: %w", err)
			}
			if input.LastFour != nil {
				lastFour = *input.LastFour
			}
			if input.RecognitionAliases != nil {
				aliases = *input.RecognitionAliases
			}
			lastFour, _, encoded, err := validateAccountRecognitionMetadata(lastFour, aliases)
			if err != nil {
				return err
			}
			updates["last_four"] = lastFour
			updates["recognition_aliases"] = encoded
		}
		if input.IncludeInNetWorth != nil {
			updates["include_in_net_worth"] = *input.IncludeInNetWorth
		}
		if input.BalanceFen != nil {
			var delta int64
			if err := tx.Raw(`SELECT COALESCE(SUM(CASE WHEN side='debit' THEN amount_fen ELSE -amount_fen END),0) FROM finance_current_postings WHERE account_id=?`, account.ID).Scan(&delta).Error; err != nil {
				return err
			}
			updates["opening_balance_fen"] = *input.BalanceFen - delta
		}
		if len(updates) == 0 {
			return nil
		}
		updates["updated_at"] = time.Now().UTC()
		return tx.Model(&account).Updates(updates).Error
	})
	if err != nil {
		return nil, err
	}
	accounts, err := r.ListAccounts(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	for i := range accounts {
		if accounts[i].ID == publicID {
			return &accounts[i], nil
		}
	}
	return nil, notFound("账户不存在")
}
func (r *repository) ListCategories(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceCategory, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var out []model.FinanceCategory
	err = r.db.WithContext(ctx).Where("book_id = ?", book.ID).Order("kind,name").Find(&out).Error
	return out, err
}

func (r *repository) CreateCategory(ctx context.Context, accountID uint, bookPublicID string, input CategoryInput) (*model.FinanceCategory, error) {
	name := strings.TrimSpace(input.Name)
	kind := strings.TrimSpace(input.Kind)
	if name == "" || len([]rune(name)) > 64 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "分类名称无效")
	}
	if kind != "expense" && kind != "income" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "分类类型无效")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	category := model.FinanceCategory{PublicID: newPublicID(), BookID: book.ID, Name: name, Kind: kind, CreatedAt: time.Now().UTC()}
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "book_id"}, {Name: "name"}, {Name: "kind"}},
		DoNothing: true,
	}).Create(&category).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Where("book_id=? AND name=? AND kind=?", book.ID, name, kind).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *repository) resolveTransactionRefs(ctx context.Context, bookID uint, input TransactionInput) (model.FinanceAccount, *model.FinanceAccount, *model.FinanceCategory, error) {
	var src model.FinanceAccount
	if err := r.db.WithContext(ctx).Where("public_id=? AND book_id=?", input.SourceAccountID, bookID).First(&src).Error; err != nil {
		return src, nil, nil, encode.NewFinanceError(encode.FinanceValidation, "来源账户无效")
	}
	var dst *model.FinanceAccount
	if input.DestinationAccountID != "" {
		var v model.FinanceAccount
		if err := r.db.WithContext(ctx).Where("public_id=? AND book_id=?", input.DestinationAccountID, bookID).First(&v).Error; err != nil {
			return src, nil, nil, encode.NewFinanceError(encode.FinanceValidation, "目标账户无效")
		}
		dst = &v
	}
	var cat *model.FinanceCategory
	if input.CategoryID != "" {
		var v model.FinanceCategory
		if err := r.db.WithContext(ctx).Where("public_id=? AND book_id=?", input.CategoryID, bookID).First(&v).Error; err != nil {
			return src, nil, nil, encode.NewFinanceError(encode.FinanceValidation, "分类无效")
		}
		cat = &v
	}
	if dst != nil && dst.ID == src.ID {
		return src, nil, nil, encode.NewFinanceError(encode.FinanceValidation, "来源账户和目标账户不能相同")
	}
	if cat != nil {
		expectedKind := input.Kind
		if input.Kind == "refund" {
			expectedKind = "expense"
		}
		if (input.Kind == "expense" || input.Kind == "income" || input.Kind == "refund") && cat.Kind != expectedKind {
			return src, dst, nil, encode.NewFinanceError(encode.FinanceValidation, "分类类型与交易类型不匹配")
		}
	}
	if input.Kind == "repayment" {
		if src.Type != "cash" && src.Type != "debit" {
			return src, dst, cat, encode.NewFinanceError(encode.FinanceValidation, "还款来源必须是现金或储蓄账户")
		}
		if dst == nil || (dst.Type != "credit" && dst.Type != "loan") {
			return src, dst, cat, encode.NewFinanceError(encode.FinanceValidation, "还款目标必须是信用卡或贷款账户")
		}
	}
	return src, dst, cat, nil
}
func validateTransaction(input TransactionInput) error {
	if input.AmountFen <= 0 || input.Merchant == "" || input.OccurredAt.IsZero() {
		return encode.NewFinanceError(encode.FinanceValidation, "金额、摘要和发生时间不能为空")
	}
	if !map[string]bool{"expense": true, "income": true, "transfer": true, "repayment": true, "refund": true}[input.Kind] {
		return encode.NewFinanceError(encode.FinanceValidation, "交易类型无效")
	}
	if (input.Kind == "transfer" || input.Kind == "repayment") && input.DestinationAccountID == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "转账和还款需要目标账户")
	}
	if (input.Kind == "expense" || input.Kind == "income" || input.Kind == "refund") && input.CategoryID == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "收支交易需要分类")
	}
	if input.DestinationAccountID != "" && input.SourceAccountID == input.DestinationAccountID {
		return encode.NewFinanceError(encode.FinanceValidation, "来源账户和目标账户不能相同")
	}
	return nil
}

func (r *repository) CreateTransaction(ctx context.Context, accountID uint, bookPublicID, idempotencyKey, bodyHash string, input TransactionInput) (*TransactionDTO, error) {
	if err := validateTransaction(input); err != nil {
		return nil, err
	}
	if idempotencyKey == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "Idempotency-Key 不能为空")
	}
	var out *TransactionDTO
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		var existing model.FinanceIdempotencyRecord
		err := rr.db.Where("account_id=? AND method='POST' AND canonical_route=? AND key=?", accountID, "/api/v1/books/{bookId}/transactions", idempotencyKey).First(&existing).Error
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
		record := model.FinanceIdempotencyRecord{AccountID: accountID, Method: "POST", CanonicalRoute: "/api/v1/books/{bookId}/transactions", Key: idempotencyKey, BodyHash: bodyHash, OwnerToken: newPublicID(), Status: "processing", ResponseJSON: "{}", ExpiresAt: now.Add(time.Minute), CreatedAt: now, UpdatedAt: now}
		if err := rr.db.Create(&record).Error; err != nil {
			return err
		}
		created, err := rr.createTransaction(ctx, accountID, bookPublicID, input, nil)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(created)
		if err != nil {
			return err
		}
		if err := rr.db.Model(&record).Updates(map[string]any{"status": "completed", "response_json": string(payload), "expires_at": now.Add(24 * time.Hour), "updated_at": now}).Error; err != nil {
			return err
		}
		out = created
		return nil
	})
	return out, err
}

func (r *repository) createTransaction(ctx context.Context, accountID uint, bookPublicID string, input TransactionInput, repaymentID *uint) (*TransactionDTO, error) {
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	src, dst, cat, err := r.resolveTransactionRefs(ctx, book.ID, input)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	txModel := model.FinanceTransaction{PublicID: newPublicID(), BookID: book.ID, Merchant: input.Merchant, Note: input.Note, Kind: input.Kind, Status: "confirmed", AmountFen: input.AmountFen, SourceAccountID: src.ID, Version: 1, OccurredAt: input.OccurredAt.UTC(), CreatedBy: accountID, CreatedAt: now, UpdatedAt: now}
	if dst != nil {
		txModel.DestinationAccountID = &dst.ID
	}
	if cat != nil {
		txModel.CategoryID = &cat.ID
	}
	if err := r.db.WithContext(ctx).Create(&txModel).Error; err != nil {
		return nil, err
	}
	if input.Kind == "repayment" {
		if err := r.db.WithContext(ctx).Create(&types.FinanceRepaymentLink{TransactionID: txModel.ID, BookID: book.ID, StatementRepaymentID: repaymentID, CreatedAt: now}).Error; err != nil {
			return nil, err
		}
	}
	entry := model.FinanceJournalEntry{PublicID: newPublicID(), BookID: book.ID, TransactionID: txModel.ID, Status: "draft", EntryType: "original", CreatedAt: now}
	if err := r.db.WithContext(ctx).Create(&entry).Error; err != nil {
		return nil, err
	}
	lines, err := buildLines(entry.ID, src, dst, cat, input)
	if err != nil {
		return nil, err
	}
	if err := ensureBalanced(lines); err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Create(&lines).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&entry).Update("status", "posted").Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&txModel).Update("current_journal_entry_id", entry.ID).Error; err != nil {
		return nil, err
	}
	txModel.CurrentJournalEntryID = &entry.ID
	snapshot, err := json.Marshal(txModel)
	if err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Exec("INSERT INTO finance_transaction_versions(transaction_id,version,snapshot_json,actor_id,reason,created_at) VALUES(?,?,?,?,?,?)", txModel.ID, 1, string(snapshot), accountID, "create", now).Error; err != nil {
		return nil, err
	}
	return r.projectTransaction(ctx, &txModel)
}
func buildLines(entryID uint, src model.FinanceAccount, dst *model.FinanceAccount, cat *model.FinanceCategory, input TransactionInput) ([]model.FinanceJournalLine, error) {
	now := time.Now().UTC()
	line := func(account *uint, category *uint, side string) model.FinanceJournalLine {
		return model.FinanceJournalLine{EntryID: entryID, AccountID: account, CategoryID: category, Side: side, AmountFen: input.AmountFen, CreatedAt: now}
	}
	switch input.Kind {
	case "expense":
		return []model.FinanceJournalLine{line(nil, &cat.ID, "debit"), line(&src.ID, nil, "credit")}, nil
	case "income":
		return []model.FinanceJournalLine{line(&src.ID, nil, "debit"), line(nil, &cat.ID, "credit")}, nil
	case "refund":
		return []model.FinanceJournalLine{line(&src.ID, nil, "debit"), line(nil, &cat.ID, "credit")}, nil
	case "transfer", "repayment":
		return []model.FinanceJournalLine{line(&dst.ID, nil, "debit"), line(&src.ID, nil, "credit")}, nil
	}
	return nil, encode.NewFinanceError(encode.FinanceValidation, "不支持的交易类型")
}
func ensureBalanced(lines []model.FinanceJournalLine) error {
	var debit, credit int64
	for _, v := range lines {
		if v.Side == "debit" {
			debit += v.AmountFen
		} else if v.Side == "credit" {
			credit += v.AmountFen
		} else {
			return fmt.Errorf("invalid journal side")
		}
	}
	if debit != credit || debit <= 0 {
		return fmt.Errorf("unbalanced journal entry: debit=%d credit=%d", debit, credit)
	}
	return nil
}
func (r *repository) projectTransaction(ctx context.Context, v *model.FinanceTransaction) (*TransactionDTO, error) {
	var account model.FinanceAccount
	if err := r.db.WithContext(ctx).First(&account, v.SourceAccountID).Error; err != nil {
		return nil, err
	}
	destinationAccountID := ""
	if v.DestinationAccountID != nil {
		var destination model.FinanceAccount
		if err := r.db.WithContext(ctx).First(&destination, *v.DestinationAccountID).Error; err != nil {
			return nil, err
		}
		destinationAccountID = destination.PublicID
	}
	category, categoryID := "", ""
	if v.CategoryID != nil {
		var c model.FinanceCategory
		if err := r.db.WithContext(ctx).First(&c, *v.CategoryID).Error; err != nil {
			return nil, err
		}
		category = c.Name
		categoryID = c.PublicID
	}
	var deletedAt *time.Time
	if v.DeletedAt.Valid {
		value := v.DeletedAt.Time
		deletedAt = &value
	}
	link, statementID, err := r.repaymentInfo(ctx, v)
	if err != nil {
		return nil, err
	}
	return &TransactionDTO{RepaymentLink: link, StatementID: statementID, ID: v.PublicID, Merchant: v.Merchant, Note: v.Note, Kind: v.Kind, Status: v.Status, AccountName: account.Name, Category: category, SourceAccountID: account.PublicID, DestinationAccountID: destinationAccountID, CategoryID: categoryID, AmountFen: v.AmountFen, OccurredAt: v.OccurredAt, CreatedAt: v.CreatedAt, DeletedAt: deletedAt, Version: v.Version}, nil
}

func (r *repository) ListTransactions(ctx context.Context, accountID uint, bookPublicID string, filter TransactionFilter) (*TransactionPage, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	return r.listTransactions(ctx, book, filter, true)
}
func (r *repository) listTransactions(ctx context.Context, book *model.FinanceBook, filter TransactionFilter, includeSummary bool) (*TransactionPage, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := r.db.WithContext(ctx).Model(&model.FinanceTransaction{}).Where("book_id=? AND deleted_at IS NULL", book.ID)
	if filter.Status != "" {
		q = q.Where("status=?", filter.Status)
	}
	if filter.Month != "" {
		loc, err := time.LoadLocation(book.Timezone)
		if err != nil {
			return nil, err
		}
		start, err := time.ParseInLocation("2006-01", filter.Month, loc)
		if err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "month 必须是 YYYY-MM")
		}
		q = q.Where("occurred_at>=? AND occurred_at<?", start.UTC(), start.AddDate(0, 1, 0).UTC())
	}
	if filter.CategoryID != "" || filter.Category != "" {
		cats := r.db.WithContext(ctx).Model(&model.FinanceCategory{}).Select("id").Where("book_id=?", book.ID)
		if filter.CategoryID != "" {
			cats = cats.Where("public_id=?", filter.CategoryID)
		}
		if filter.Category != "" {
			cats = cats.Where("name=?", filter.Category)
		}
		q = q.Where("category_id IN (?)", cats)
	}
	page := &TransactionPage{}
	if includeSummary {
		var totals struct{ IncomeFen, SpentFen int64 }
		if err := q.Session(&gorm.Session{}).Select(`COALESCE(SUM(CASE WHEN kind='expense' THEN amount_fen WHEN kind='refund' THEN -amount_fen ELSE 0 END),0) spent_fen,
 COALESCE(SUM(CASE WHEN kind='income' THEN amount_fen ELSE 0 END),0) income_fen`).Scan(&totals).Error; err != nil {
			return nil, err
		}
		page.SpentFen, page.IncomeFen = totals.SpentFen, totals.IncomeFen
	}
	if filter.BeforeOccurredAt != nil {
		q = q.Where("occurred_at < ? OR (occurred_at = ? AND public_id < ?)", *filter.BeforeOccurredAt, *filter.BeforeOccurredAt, filter.BeforePublicID)
	}
	var rows []model.FinanceTransaction
	if err := q.Order("occurred_at DESC, public_id DESC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, err
	}
	next := ""
	if len(rows) > limit {
		last := rows[limit-1]
		next = last.OccurredAt.UTC().Format(time.RFC3339Nano) + "|" + last.PublicID
		rows = rows[:limit]
	}
	out := make([]TransactionDTO, 0, len(rows))
	for i := range rows {
		v, err := r.projectTransaction(ctx, &rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	page.Items, page.Next = out, next
	return page, nil
}
func (r *repository) GetTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string) (*TransactionDTO, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var v model.FinanceTransaction
	err = r.db.WithContext(ctx).Where("book_id=? AND public_id=? AND deleted_at IS NULL", book.ID, publicID).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, notFound("交易不存在")
	}
	if err != nil {
		return nil, err
	}
	return r.projectTransaction(ctx, &v)
}
func (r *repository) ListDeletedTransactions(ctx context.Context, accountID uint, bookPublicID string) ([]TransactionDTO, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	cutoff := time.Now().UTC().Add(-30 * 24 * time.Hour)
	var rows []model.FinanceTransaction
	if err := r.db.WithContext(ctx).Unscoped().Where("book_id=? AND deleted_at IS NOT NULL AND deleted_at >= ?", book.ID, cutoff).Order("deleted_at DESC, public_id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]TransactionDTO, 0, len(rows))
	for i := range rows {
		v, err := r.projectTransaction(ctx, &rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, nil
}
func (r *repository) UpdateTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, input TransactionInput, expectedVersion int64) (*TransactionDTO, error) {
	if err := validateTransaction(input); err != nil {
		return nil, err
	}
	var out *TransactionDTO
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		book, err := rr.GetWritableBook(ctx, accountID, bookPublicID)
		if err != nil {
			return err
		}
		var old model.FinanceTransaction
		if err := rr.db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=? AND deleted_at IS NULL", book.ID, publicID).First(&old).Error; err != nil {
			return notFound("交易不存在")
		}
		if old.Version != expectedVersion {
			return conflict("交易已被其他设备修改")
		}
		if old.Kind == "repayment" {
			existing, err := rr.projectTransaction(ctx, &old)
			if err != nil {
				return err
			}
			if existing.RepaymentLink != "standalone" {
				if input.Kind != old.Kind || input.AmountFen != old.AmountFen || input.SourceAccountID != existing.SourceAccountID || input.DestinationAccountID != existing.DestinationAccountID || input.CategoryID != existing.CategoryID || (!input.OccurredAt.Equal(old.OccurredAt) && !input.OccurredAt.Equal(old.OccurredAt.Truncate(time.Second))) {
					return conflict("关联或历史还款只能修改摘要和备注")
				}
				input.OccurredAt = old.OccurredAt
			} else if input.Kind != "repayment" {
				if err := rr.db.Where("transaction_id=? AND book_id=? AND statement_repayment_id IS NULL", old.ID, book.ID).Delete(&types.FinanceRepaymentLink{}).Error; err != nil {
					return err
				}
			}
		} else if input.Kind == "repayment" {
			if err := rr.db.Create(&types.FinanceRepaymentLink{TransactionID: old.ID, BookID: book.ID, CreatedAt: time.Now().UTC()}).Error; err != nil {
				return err
			}
		}
		src, dst, cat, err := rr.resolveTransactionRefs(ctx, book.ID, input)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		reversal := model.FinanceJournalEntry{PublicID: newPublicID(), BookID: book.ID, TransactionID: old.ID, Status: "posted", EntryType: "reversal", ReversesEntryID: old.CurrentJournalEntryID, CreatedAt: now}
		if err := rr.db.Create(&reversal).Error; err != nil {
			return err
		}
		var oldLines []model.FinanceJournalLine
		if err := rr.db.Where("entry_id = ?", old.CurrentJournalEntryID).Find(&oldLines).Error; err != nil {
			return err
		}
		reversalLines := make([]model.FinanceJournalLine, len(oldLines))
		for i, oldLine := range oldLines {
			side := "debit"
			if oldLine.Side == "debit" {
				side = "credit"
			}
			reversalLines[i] = model.FinanceJournalLine{EntryID: reversal.ID, AccountID: oldLine.AccountID, CategoryID: oldLine.CategoryID, Side: side, AmountFen: oldLine.AmountFen, CreatedAt: now}
		}
		if err := ensureBalanced(reversalLines); err != nil {
			return err
		}
		if err := rr.db.Create(&reversalLines).Error; err != nil {
			return err
		}
		entry := model.FinanceJournalEntry{PublicID: newPublicID(), BookID: book.ID, TransactionID: old.ID, Status: "draft", EntryType: "original", CreatedAt: now}
		if err := rr.db.Create(&entry).Error; err != nil {
			return err
		}
		lines, err := buildLines(entry.ID, src, dst, cat, input)
		if err != nil {
			return err
		}
		if err := ensureBalanced(lines); err != nil {
			return err
		}
		if err := rr.db.Create(&lines).Error; err != nil {
			return err
		}
		if err := rr.db.Model(&entry).Update("status", "posted").Error; err != nil {
			return err
		}
		updates := map[string]any{"merchant": input.Merchant, "note": input.Note, "kind": input.Kind, "amount_fen": input.AmountFen, "source_account_id": src.ID, "destination_account_id": nil, "category_id": nil, "occurred_at": input.OccurredAt.UTC(), "current_journal_entry_id": entry.ID, "version": expectedVersion + 1, "updated_at": now}
		if dst != nil {
			updates["destination_account_id"] = dst.ID
		}
		if cat != nil {
			updates["category_id"] = cat.ID
		}
		res := rr.db.Model(&old).Where("version=?", expectedVersion).Updates(updates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return conflict("交易已被其他设备修改")
		}
		if err := rr.db.First(&old, old.ID).Error; err != nil {
			return err
		}
		snapshot, err := json.Marshal(old)
		if err != nil {
			return err
		}
		if err := rr.db.Exec("INSERT INTO finance_transaction_versions(transaction_id,version,snapshot_json,actor_id,reason,created_at) VALUES(?,?,?,?,?,?)", old.ID, old.Version, string(snapshot), accountID, "update", now).Error; err != nil {
			return err
		}
		out, err = rr.projectTransaction(ctx, &old)
		return err
	})
	return out, err
}
func (r *repository) DeleteTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64) error {
	_, err := r.changeDeletion(ctx, accountID, bookPublicID, publicID, expectedVersion, false)
	return err
}
func (r *repository) RestoreTransaction(ctx context.Context, accountID uint, bookPublicID, publicID string, expectedVersion int64) (*TransactionDTO, error) {
	return r.changeDeletion(ctx, accountID, bookPublicID, publicID, expectedVersion, true)
}

func (r *repository) GetBaseline(ctx context.Context, accountID uint, bookPublicID string) (*model.FinanceCashflowBaseline, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var v model.FinanceCashflowBaseline
	err = r.db.WithContext(ctx).Where("book_id=?", book.ID).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &model.FinanceCashflowBaseline{BookID: book.ID}, nil
	}
	return &v, err
}
func (r *repository) SaveBaseline(ctx context.Context, accountID uint, bookPublicID string, income, fixed, goal int64) (*model.FinanceCashflowBaseline, error) {
	if income < 0 || fixed < 0 || goal < 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "基线金额不能为负数")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	v := model.FinanceCashflowBaseline{BookID: book.ID, MonthlyIncomeFen: income, MonthlyFixedCostsFen: fixed, MonthlyGoalFen: goal, UpdatedAt: time.Now().UTC()}
	if err := r.db.WithContext(ctx).Where("book_id=?", book.ID).Assign(v).FirstOrCreate(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// All ledger timestamps are stored in UTC. SQLite stores the offset suffix
// as text, so use just the whole seconds before applying Shanghai time.
func (r *repository) postingDateSQL() string {
	if r.db.Dialector.Name() == "sqlite" {
		return "date(substr(p.occurred_at,1,19),'+8 hours')"
	}
	return "to_char(p.occurred_at AT TIME ZONE 'Asia/Shanghai','YYYY-MM-DD')"
}

func (r *repository) ListBudgets(ctx context.Context, accountID uint, bookPublicID string) ([]BudgetDTO, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	type row struct {
		PublicID, CategoryID, Category, Period string
		LimitFen, SpentFen                     int64
	}
	var rows []row
	err = r.db.WithContext(ctx).Raw(`SELECT b.public_id,c.public_id category_id,c.name category,b.period,b.limit_fen,COALESCE(SUM(CASE WHEN p.side='debit' THEN p.amount_fen ELSE -p.amount_fen END),0) spent_fen FROM finance_budgets b JOIN finance_categories c ON c.id=b.category_id LEFT JOIN finance_current_postings p ON p.category_id=c.id AND p.kind IN ('expense','refund') AND p.book_id=b.book_id AND substr(`+r.postingDateSQL()+`,1,7)=b.period WHERE b.book_id=? GROUP BY b.id,b.public_id,c.public_id,c.name,b.period,b.limit_fen ORDER BY b.period DESC,c.name`, book.ID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]BudgetDTO, len(rows))
	for i, v := range rows {
		out[i] = BudgetDTO{ID: v.PublicID, CategoryID: v.CategoryID, Category: v.Category, Period: v.Period, LimitFen: v.LimitFen, SpentFen: v.SpentFen}
	}
	return out, nil
}
func (r *repository) SaveBudget(ctx context.Context, accountID uint, bookPublicID string, input BudgetInput) (*BudgetDTO, error) {
	if input.ID != "" {
		return r.UpdateBudget(ctx, accountID, bookPublicID, input.ID, BudgetUpdateInput{CategoryID: input.CategoryID, Category: input.Category, Period: input.Period, LimitFen: input.LimitFen})
	}
	if input.LimitFen < 0 || !validBudgetPeriod(input.Period) {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "预算金额或周期无效")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var c model.FinanceCategory
	categoryQuery := r.db.WithContext(ctx).Where("book_id=? AND kind='expense'", book.ID)
	if input.CategoryID != "" {
		categoryQuery = categoryQuery.Where("public_id=?", input.CategoryID)
	} else {
		categoryQuery = categoryQuery.Where("name=?", input.Category)
	}
	if err := categoryQuery.First(&c).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "预算分类无效")
	} else if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	v := model.FinanceBudget{PublicID: newPublicID(), BookID: book.ID, CategoryID: c.ID, LimitFen: input.LimitFen, Period: input.Period, CreatedAt: now, UpdatedAt: now}
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "book_id"}, {Name: "category_id"}, {Name: "period"}},
		DoUpdates: clause.Assignments(map[string]any{"limit_fen": input.LimitFen, "updated_at": now}),
	}).Create(&v).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Where("book_id=? AND category_id=? AND period=?", book.ID, c.ID, input.Period).First(&v).Error; err != nil {
		return nil, err
	}
	return &BudgetDTO{ID: v.PublicID, CategoryID: c.PublicID, Category: c.Name, Period: v.Period, LimitFen: v.LimitFen}, nil
}

func validBudgetPeriod(period string) bool {
	_, err := time.Parse("2006-01", period)
	return err == nil
}

func (r *repository) UpdateBudget(ctx context.Context, accountID uint, bookPublicID, publicID string, input BudgetUpdateInput) (*BudgetDTO, error) {
	if input.LimitFen < 0 || strings.TrimSpace(publicID) == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "预算参数无效")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	publicID = strings.TrimSpace(publicID)
	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var budget model.FinanceBudget
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id=? AND public_id=?", book.ID, publicID).First(&budget).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return notFound("预算不存在")
		} else if err != nil {
			return err
		}
		var category model.FinanceCategory
		if err := tx.Where("id=? AND book_id=?", budget.CategoryID, book.ID).First(&category).Error; err != nil {
			return err
		}
		if input.CategoryID != "" && input.CategoryID != category.PublicID {
			return encode.NewFinanceError(encode.FinanceValidation, "预算分类不可修改")
		}
		if input.Category != "" && strings.TrimSpace(input.Category) != category.Name {
			return encode.NewFinanceError(encode.FinanceValidation, "预算分类不可修改")
		}
		if input.Period != "" && input.Period != budget.Period {
			return encode.NewFinanceError(encode.FinanceValidation, "预算月份不可修改")
		}
		return tx.Model(&budget).Updates(map[string]any{"limit_fen": input.LimitFen, "updated_at": time.Now().UTC()}).Error
	})
	if err != nil {
		return nil, err
	}
	rows, err := r.ListBudgets(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].ID == publicID {
			return &rows[i], nil
		}
	}
	return nil, notFound("预算不存在")
}
func (r *repository) ListGoals(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceSavingsGoal, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var out []model.FinanceSavingsGoal
	err = r.db.WithContext(ctx).Where("book_id=?", book.ID).Order("due_at").Find(&out).Error
	return out, err
}
func (r *repository) SaveGoal(ctx context.Context, accountID uint, bookPublicID string, input GoalInput) (*model.FinanceSavingsGoal, error) {
	if input.Name == "" || input.TargetFen <= 0 || input.SavedFen < 0 || input.DueAt.IsZero() {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "储蓄目标无效")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	v := model.FinanceSavingsGoal{PublicID: input.ID, BookID: book.ID, Name: input.Name, TargetFen: input.TargetFen, SavedFen: input.SavedFen, DueAt: input.DueAt.UTC(), CreatedAt: now, UpdatedAt: now}
	if v.PublicID == "" {
		v.PublicID = newPublicID()
		if err := r.db.WithContext(ctx).Create(&v).Error; err != nil {
			return nil, err
		}
		return &v, nil
	}
	result := r.db.WithContext(ctx).Model(&model.FinanceSavingsGoal{}).
		Where("public_id=? AND book_id=?", v.PublicID, book.ID).
		Updates(map[string]any{"name": v.Name, "target_fen": v.TargetFen, "saved_fen": v.SavedFen, "due_at": v.DueAt, "updated_at": now})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, notFound("储蓄目标不存在")
	}
	if err := r.db.WithContext(ctx).Where("public_id=? AND book_id=?", v.PublicID, book.ID).First(&v).Error; err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *repository) ListStatements(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceCreditCardStatement, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var out []model.FinanceCreditCardStatement
	err = r.db.WithContext(ctx).Where("book_id=?", book.ID).Order("due_at").Find(&out).Error
	return out, err
}
func (r *repository) ListLiabilities(ctx context.Context, accountID uint, bookPublicID string) ([]model.FinanceLiability, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var out []model.FinanceLiability
	err = r.db.WithContext(ctx).Where("book_id = ?", book.ID).Order("next_due_at, public_id").Find(&out).Error
	return out, err
}
func validateLiabilityInput(input LiabilityInput) error {
	if input.Name == "" || input.BalanceFen < 0 || input.MonthlyPaymentFen < 0 || input.NextDueAt.IsZero() {
		return encode.NewFinanceError(encode.FinanceValidation, "贷款信息无效")
	}
	return nil
}

func (r *repository) CreateLiability(ctx context.Context, accountID uint, bookPublicID string, input LiabilityInput) (*model.FinanceLiability, error) {
	if err := validateLiabilityInput(input); err != nil {
		return nil, err
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	value := model.FinanceLiability{PublicID: input.ID, BookID: book.ID, Name: input.Name, BalanceFen: input.BalanceFen, MonthlyPaymentFen: input.MonthlyPaymentFen, NextDueAt: input.NextDueAt.UTC(), CreatedAt: now, UpdatedAt: now}
	if value.PublicID == "" {
		value.PublicID = newPublicID()
	}
	if err := r.db.WithContext(ctx).Create(&value).Error; err != nil {
		return nil, err
	}
	return &value, nil
}

func (r *repository) UpdateLiability(ctx context.Context, accountID uint, bookPublicID, publicID string, input LiabilityPatchInput) (*model.FinanceLiability, error) {
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var value model.FinanceLiability
	if err := r.db.WithContext(ctx).Where("book_id=? AND public_id=?", book.ID, publicID).First(&value).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, notFound("贷款不存在")
		}
		return nil, err
	}
	updates := map[string]any{}
	if input.Name != nil {
		if *input.Name == "" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "贷款名称不能为空")
		}
		updates["name"] = *input.Name
	}
	if input.BalanceFen != nil {
		if *input.BalanceFen < 0 {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "贷款余额不能为负数")
		}
		updates["balance_fen"] = *input.BalanceFen
	}
	if input.MonthlyPaymentFen != nil {
		if *input.MonthlyPaymentFen < 0 {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "月还款额不能为负数")
		}
		updates["monthly_payment_fen"] = *input.MonthlyPaymentFen
	}
	if input.NextDueAt != nil {
		if input.NextDueAt.IsZero() {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "下次到期时间不能为空")
		}
		updates["next_due_at"] = input.NextDueAt.UTC()
	}
	if len(updates) == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "至少需要修改一项贷款信息")
	}
	updates["updated_at"] = time.Now().UTC()
	if err := r.db.WithContext(ctx).Model(&value).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Where("id=?", value.ID).First(&value).Error; err != nil {
		return nil, err
	}
	return &value, nil
}

func (r *repository) DeleteLiability(ctx context.Context, accountID uint, bookPublicID, publicID string) error {
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Where("book_id=? AND public_id=?", book.ID, publicID).Delete(&model.FinanceLiability{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return notFound("贷款不存在")
	}
	return nil
}
func (r *repository) SaveStatement(ctx context.Context, accountID uint, bookPublicID string, input StatementInput) (*model.FinanceCreditCardStatement, error) {
	if input.TotalFen < 0 || input.OpeningAmountFen < 0 || input.Period == "" || input.DueAt.IsZero() {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "信用卡账单无效")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	var account model.FinanceAccount
	if err := r.db.WithContext(ctx).Where("book_id=? AND public_id=? AND type='credit'", book.ID, input.AccountID).First(&account).Error; err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "信用卡账户无效")
	}
	now := time.Now().UTC()
	v := model.FinanceCreditCardStatement{PublicID: input.ID, BookID: book.ID, AccountID: account.ID, Period: input.Period, DueAt: input.DueAt.UTC(), OpeningAmountFen: input.OpeningAmountFen, TotalFen: input.TotalFen, Status: "open", Version: 1, CreatedAt: now, UpdatedAt: now}
	if v.PublicID == "" {
		v.PublicID = newPublicID()
		err = r.db.WithContext(ctx).Create(&v).Error
	} else {
		err = r.db.WithContext(ctx).Where("public_id=? AND book_id=?", v.PublicID, book.ID).Updates(map[string]any{"due_at": v.DueAt, "opening_amount_fen": v.OpeningAmountFen, "total_fen": v.TotalFen, "updated_at": now}).Error
	}
	return &v, err
}
func (r *repository) ValidateRecognitionTransactions(ctx context.Context, accountID uint, bookPublicID string, inputs []RecognitionTransactionInput, requireExisting bool) error {
	if len(inputs) == 0 {
		return encode.NewFinanceError(encode.FinanceValidation, "至少需要一笔识别交易")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	plannedStatementRepayments := make(map[uint]int64)
	for _, input := range inputs {
		if strings.TrimSpace(input.IdempotencyKey) == "" || strings.TrimSpace(input.BodyHash) == "" {
			return encode.NewFinanceError(encode.FinanceValidation, "识别交易幂等信息不能为空")
		}
		var existing []model.FinanceIdempotencyRecord
		if err := r.db.WithContext(ctx).
			Where("account_id=? AND method='POST' AND canonical_route IN ? AND key=?", accountID, []string{"/api/v1/books/{bookId}/transactions", "/api/v1/books/{bookId}/recognition/repayments"}, input.IdempotencyKey).
			Find(&existing).Error; err != nil {
			return err
		}
		if len(existing) != 0 {
			for _, record := range existing {
				if record.BodyHash != input.BodyHash {
					return conflict("同一幂等键不能用于不同请求")
				}
				if record.Status != "completed" {
					return conflict("请求正在处理中")
				}
			}
			continue
		}
		if requireExisting {
			return conflict("已完成的识别任务不能新增流水")
		}
		if err := validateTransaction(input.TransactionInput); err != nil {
			return err
		}
		_, destination, _, err := r.resolveTransactionRefs(ctx, book.ID, input.TransactionInput)
		if err != nil {
			return err
		}
		if input.StatementPublicID == "" {
			continue
		}
		if input.Kind != "repayment" || destination == nil || destination.Type != "credit" {
			return encode.NewFinanceError(encode.FinanceValidation, "只有信用卡还款可以关联账单")
		}
		var statement model.FinanceCreditCardStatement
		if err := r.db.WithContext(ctx).Where("book_id=? AND public_id=?", book.ID, input.StatementPublicID).First(&statement).Error; err != nil {
			return encode.NewFinanceError(encode.FinanceValidation, "关联账单无效")
		}
		if statement.AccountID != destination.ID {
			return encode.NewFinanceError(encode.FinanceValidation, "账单与目标信用卡不匹配")
		}
		plannedStatementRepayments[statement.ID] += input.AmountFen
		if plannedStatementRepayments[statement.ID] > statement.TotalFen-statement.PaidFen {
			return encode.NewFinanceError(encode.FinanceValidation, "还款金额超过未还金额")
		}
	}
	return nil
}

func (r *repository) RecordRecognitionRepayment(ctx context.Context, accountID uint, bookPublicID string, input RecognitionRepaymentInput) (*TransactionDTO, error) {
	if strings.TrimSpace(input.StatementPublicID) == "" || strings.TrimSpace(input.IdempotencyKey) == "" || strings.TrimSpace(input.BodyHash) == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "关联账单和幂等信息不能为空")
	}
	transactionInput := TransactionInput{Merchant: input.Merchant, Note: input.Note, Kind: "repayment", AmountFen: input.AmountFen, SourceAccountID: input.SourceAccountID, DestinationAccountID: input.DestinationAccountID, OccurredAt: input.OccurredAt}
	if err := validateTransaction(transactionInput); err != nil {
		return nil, err
	}
	var out *TransactionDTO
	err := r.WithinTransaction(ctx, func(repo Repository) error {
		rr := repo.(*repository)
		const route = "/api/v1/books/{bookId}/recognition/repayments"
		var existing model.FinanceIdempotencyRecord
		err := rr.db.Where("account_id=? AND method='POST' AND canonical_route=? AND key=?", accountID, route, input.IdempotencyKey).First(&existing).Error
		if err == nil {
			if existing.BodyHash != input.BodyHash {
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
		book, err := rr.GetWritableBook(ctx, accountID, bookPublicID)
		if err != nil {
			return err
		}
		var statement model.FinanceCreditCardStatement
		query := rr.db.Where("book_id=? AND public_id=?", book.ID, input.StatementPublicID)
		if rr.db.Dialector.Name() != "sqlite" {
			query = query.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := query.First(&statement).Error; err != nil {
			return notFound("账单不存在")
		}
		var destination model.FinanceAccount
		if err := rr.db.Where("book_id=? AND public_id=? AND type='credit'", book.ID, input.DestinationAccountID).First(&destination).Error; err != nil || destination.ID != statement.AccountID {
			return encode.NewFinanceError(encode.FinanceValidation, "账单与目标信用卡不匹配")
		}
		remaining := statement.TotalFen - statement.PaidFen
		if input.AmountFen > remaining {
			return encode.NewFinanceError(encode.FinanceValidation, "还款金额超过未还金额")
		}
		now := time.Now().UTC()
		record := model.FinanceIdempotencyRecord{AccountID: accountID, Method: "POST", CanonicalRoute: route, Key: input.IdempotencyKey, BodyHash: input.BodyHash, OwnerToken: newPublicID(), Status: "processing", ResponseJSON: "{}", ExpiresAt: now.Add(time.Minute), CreatedAt: now, UpdatedAt: now}
		if err := rr.db.Create(&record).Error; err != nil {
			return err
		}
		created, err := rr.createLinkedRepayment(ctx, accountID, bookPublicID, &statement, transactionInput)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(created)
		if err != nil {
			return err
		}
		if err := rr.db.Model(&record).Updates(map[string]any{"status": "completed", "response_json": string(payload), "expires_at": now.Add(24 * time.Hour), "updated_at": now}).Error; err != nil {
			return err
		}
		out = created
		return nil
	})
	return out, err
}
func (r *repository) Report(ctx context.Context, accountID uint, bookPublicID string, from, to time.Time) (*ReportData, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return nil, err
	}
	out := &ReportData{}
	type totals struct{ SpentFen, IncomeFen, TransactionCount int64 }
	var t totals
	err = r.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(CASE WHEN kind='expense' AND side='debit' THEN amount_fen WHEN kind='refund' AND side='credit' THEN -amount_fen ELSE 0 END),0) spent_fen,COALESCE(SUM(CASE WHEN kind='income' AND side='credit' THEN amount_fen ELSE 0 END),0) income_fen,COUNT(DISTINCT transaction_id) transaction_count FROM finance_current_postings WHERE book_id=? AND occurred_at>=? AND occurred_at<?`, book.ID, from.UTC(), to.UTC()).Scan(&t).Error
	if err != nil {
		return nil, err
	}
	out.SpentFen = t.SpentFen
	out.IncomeFen = t.IncomeFen
	out.TransactionCount = t.TransactionCount
	err = r.db.WithContext(ctx).Raw(`SELECT c.name,COALESCE(SUM(CASE WHEN p.kind='expense' AND p.side='debit' THEN p.amount_fen WHEN p.kind='refund' AND p.side='credit' THEN -p.amount_fen ELSE 0 END),0) amount_fen FROM finance_current_postings p JOIN finance_categories c ON c.id=p.category_id WHERE p.book_id=? AND p.kind IN ('expense','refund') AND p.occurred_at>=? AND p.occurred_at<? GROUP BY c.id,c.name ORDER BY amount_fen DESC`, book.ID, from.UTC(), to.UTC()).Scan(&out.Categories).Error
	if err != nil {
		return nil, err
	}
	if to.Equal(from.AddDate(0, 0, 7)) {
		var days []struct {
			Day       string
			AmountFen int64
		}
		err = r.db.WithContext(ctx).Raw(`SELECT `+r.postingDateSQL()+` AS day,
 SUM(CASE WHEN p.side='debit' THEN p.amount_fen ELSE -p.amount_fen END) amount_fen
 FROM finance_current_postings p WHERE p.book_id=? AND p.category_id IS NOT NULL AND p.kind IN ('expense','refund') AND p.occurred_at>=? AND p.occurred_at<? GROUP BY 1`, book.ID, from.UTC(), to.UTC()).Scan(&days).Error
		if err != nil {
			return nil, err
		}
		out.Daily = make(map[string]int64, len(days))
		for _, day := range days {
			out.Daily[day.Day] = day.AmountFen
		}
	}
	recent, err := r.listTransactions(ctx, book, TransactionFilter{Limit: 5}, false)
	if err != nil {
		return nil, err
	}
	out.Recent = recent.Items
	return out, nil
}
func (r *repository) GetReportAction(ctx context.Context, accountID uint, bookPublicID, weekStart string) (string, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return "", err
	}
	var v model.FinanceReportAction
	err = r.db.WithContext(ctx).Where("book_id=? AND week_start=?", book.ID, weekStart).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return v.Action, err
}
func (r *repository) SaveReportAction(ctx context.Context, accountID uint, bookPublicID, weekStart, action string) error {
	if action == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "周报行动不能为空")
	}
	book, err := r.GetWritableBook(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	v := model.FinanceReportAction{BookID: book.ID, WeekStart: weekStart, Action: action, UpdatedBy: accountID, UpdatedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Where("book_id=? AND week_start=?", book.ID, weekStart).Assign(v).FirstOrCreate(&v).Error
}
func (r *repository) IsTaskDismissed(ctx context.Context, accountID uint, bookPublicID, taskKey string) (bool, error) {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return false, err
	}
	var count int64
	err = r.db.WithContext(ctx).Model(&model.FinanceUserTask{}).Where("book_id=? AND account_id=? AND task_key=?", book.ID, accountID, taskKey).Count(&count).Error
	return count > 0, err
}
func (r *repository) DismissTask(ctx context.Context, accountID uint, bookPublicID, taskKey string) error {
	book, err := r.GetAuthorizedBook(ctx, accountID, bookPublicID)
	if err != nil {
		return err
	}
	if taskKey != "complete-baseline" {
		return notFound("任务不存在")
	}
	v := model.FinanceUserTask{BookID: book.ID, AccountID: accountID, TaskKey: taskKey, DismissedAt: time.Now().UTC()}
	return r.db.WithContext(ctx).Where("book_id=? AND account_id=? AND task_key=?", book.ID, accountID, taskKey).FirstOrCreate(&v).Error
}
