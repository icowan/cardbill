package model

import (
	"time"

	"gorm.io/gorm"
)

type FinanceUser struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部用户ID'"`
	PublicID    string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	DisplayName string    `gorm:"column:display_name;size:64;not null;COMMENT:'用户显示名称'"`
	Status      string    `gorm:"column:status;size:16;not null;COMMENT:'用户状态'"`
	CreatedAt   time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceUser) TableName() string    { return "finance_users" }
func (FinanceUser) TableComment() string { return "明账用户" }

type FinanceWechatIdentity struct {
	ID               uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部主键'"`
	UserID           uint      `gorm:"column:user_id;not null;uniqueIndex;COMMENT:'用户ID'"`
	OpenIDHash       string    `gorm:"column:openid_hash;size:64;not null;uniqueIndex;COMMENT:'微信OpenID哈希'"`
	OpenIDCiphertext string    `gorm:"column:openid_ciphertext;type:text;COMMENT:'AES-GCM加密的微信OpenID'"`
	OpenIDKeyVersion string    `gorm:"column:openid_key_version;size:64;COMMENT:'OpenID加密密钥版本'"`
	CreatedAt        time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceWechatIdentity) TableName() string    { return "finance_wechat_identities" }
func (FinanceWechatIdentity) TableComment() string { return "微信身份绑定" }

type FinanceUserProfile struct {
	ID                    uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'用户档案ID'"`
	AccountID             uint       `gorm:"column:account_id;not null;uniqueIndex;COMMENT:'用户ID'"`
	PrivacyPolicyVersion  string     `gorm:"column:privacy_policy_version;size:32;not null;COMMENT:'隐私政策版本'"`
	PrivacyConsentedAt    *time.Time `gorm:"column:privacy_consented_at;COMMENT:'隐私同意时间'"`
	PrimaryGoal           string     `gorm:"column:primary_goal;size:32;COMMENT:'主要财务目标'"`
	OnboardingCompletedAt *time.Time `gorm:"column:onboarding_completed_at;COMMENT:'引导完成时间'"`
	OnboardingPath        string     `gorm:"column:onboarding_path;size:32;not null;COMMENT:'引导路径:organizer/invited_member'"`
	CreatedAt             time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt             time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceUserProfile) TableName() string    { return "finance_user_profiles" }
func (FinanceUserProfile) TableComment() string { return "明账用户档案" }

type FinanceBookMember struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'成员关系ID'"`
	PublicID  string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID    uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	AccountID uint      `gorm:"column:account_id;not null;index;COMMENT:'用户ID'"`
	Role      string    `gorm:"column:role;size:16;not null;COMMENT:'角色:owner/editor/viewer'"`
	CreatedAt time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceBookMember) TableName() string    { return "finance_book_members" }
func (FinanceBookMember) TableComment() string { return "明账账本成员" }

type FinanceBookInvitation struct {
	ID         uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'邀请ID'"`
	PublicID   string     `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID     uint       `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	TokenHash  string     `gorm:"column:token_hash;size:64;not null;uniqueIndex;COMMENT:'邀请令牌哈希'"`
	Role       string     `gorm:"column:role;size:16;not null;COMMENT:'加入角色:editor/viewer'"`
	Status     string     `gorm:"column:status;size:16;not null;COMMENT:'状态:active/accepted/expired/revoked'"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;not null;COMMENT:'失效时间'"`
	AcceptedBy *uint      `gorm:"column:accepted_by;COMMENT:'接受用户ID'"`
	AcceptedAt *time.Time `gorm:"column:accepted_at;COMMENT:'接受时间'"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceBookInvitation) TableName() string    { return "finance_book_invitations" }
func (FinanceBookInvitation) TableComment() string { return "明账账本邀请" }

type FinanceNotificationPreference struct {
	ID                   uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'提醒偏好ID'"`
	BookID               uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	AccountID            uint      `gorm:"column:account_id;not null;index;COMMENT:'用户ID'"`
	WeeklyReportReminder bool      `gorm:"column:weekly_report_reminder;not null;COMMENT:'是否提醒查看周报'"`
	CardDueReminder      bool      `gorm:"column:card_due_reminder;not null;COMMENT:'是否提醒信用卡还款'"`
	CreatedAt            time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceNotificationPreference) TableName() string    { return "finance_notification_preferences" }
func (FinanceNotificationPreference) TableComment() string { return "明账提醒偏好" }

type FinanceNotificationSubscription struct {
	ID                    uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'订阅授权ID'"`
	AccountID             uint       `gorm:"column:account_id;not null;index;COMMENT:'用户ID'"`
	TemplateCode          string     `gorm:"column:template_code;size:64;not null;COMMENT:'模板业务编码'"`
	Mode                  string     `gorm:"column:mode;size:16;not null;COMMENT:'授权模式:one_time/long_term'"`
	State                 string     `gorm:"column:state;size:32;not null;COMMENT:'授权状态:authorized/reject/ban/filter/requires_authorization'"`
	AvailableGrants       int        `gorm:"column:available_grants;not null;COMMENT:'可用一次性授权次数'"`
	LastAuthorizedAt      *time.Time `gorm:"column:last_authorized_at;COMMENT:'最近授权时间'"`
	LastSentAt            *time.Time `gorm:"column:last_sent_at;COMMENT:'最近发送时间'"`
	RequiresAuthorization bool       `gorm:"column:requires_authorization;not null;COMMENT:'是否需要重新授权'"`
	CreatedAt             time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt             time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceNotificationSubscription) TableName() string {
	return "finance_notification_subscriptions"
}
func (FinanceNotificationSubscription) TableComment() string { return "明账微信订阅授权" }

type FinanceNotificationDelivery struct {
	ID            uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'提醒投递ID'"`
	BookID        uint       `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	AccountID     uint       `gorm:"column:account_id;not null;index;COMMENT:'接收用户ID'"`
	TemplateCode  string     `gorm:"column:template_code;size:64;not null;COMMENT:'模板业务编码'"`
	Kind          string     `gorm:"column:kind;size:32;not null;COMMENT:'业务类型'"`
	SubjectKey    string     `gorm:"column:subject_key;size:128;not null;COMMENT:'业务对象去重键'"`
	ScheduledAt   time.Time  `gorm:"column:scheduled_at;not null;index;COMMENT:'计划时间'"`
	Status        string     `gorm:"column:status;size:16;not null;COMMENT:'状态:pending/leased/sent/failed/skipped/unknown'"`
	LeaseOwner    string     `gorm:"column:lease_owner;size:64;COMMENT:'租约持有者'"`
	LeaseUntil    *time.Time `gorm:"column:lease_until;COMMENT:'租约到期时间'"`
	Attempts      int        `gorm:"column:attempts;not null;COMMENT:'发送尝试次数'"`
	NextAttemptAt *time.Time `gorm:"column:next_attempt_at;COMMENT:'下次尝试时间'"`
	LastError     string     `gorm:"column:last_error;size:512;COMMENT:'错误摘要'"`
	CreatedAt     time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt     time.Time  `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceNotificationDelivery) TableName() string    { return "finance_notification_deliveries" }
func (FinanceNotificationDelivery) TableComment() string { return "明账提醒投递" }

type FinanceRefreshToken struct {
	ID         uint       `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部主键'"`
	UserID     uint       `gorm:"column:user_id;not null;index;COMMENT:'用户ID'"`
	FamilyID   string     `gorm:"column:family_id;size:36;not null;index;COMMENT:'令牌族UUID'"`
	Generation int        `gorm:"column:generation;not null;COMMENT:'轮换代次'"`
	TokenHash  string     `gorm:"column:token_hash;size:64;not null;uniqueIndex;COMMENT:'刷新令牌哈希'"`
	Status     string     `gorm:"column:status;size:16;not null;COMMENT:'令牌状态'"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;not null;COMMENT:'过期时间'"`
	RotatedAt  *time.Time `gorm:"column:rotated_at;COMMENT:'轮换时间'"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceRefreshToken) TableName() string    { return "finance_refresh_tokens" }
func (FinanceRefreshToken) TableComment() string { return "刷新令牌" }

type FinanceBook struct {
	ID             uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部账本ID'"`
	PublicID       string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	OwnerAccountID uint      `gorm:"column:owner_account_id;not null;index;COMMENT:'唯一所有者用户ID'"`
	Role           string    `gorm:"column:role;->"`
	Name           string    `gorm:"column:name;size:64;not null;COMMENT:'账本名称'"`
	Kind           string    `gorm:"column:kind;size:16;not null;COMMENT:'账本类型'"`
	Timezone       string    `gorm:"column:timezone;size:64;not null;COMMENT:'IANA时区'"`
	Currency       string    `gorm:"column:currency;size:3;not null;COMMENT:'币种代码'"`
	Version        int64     `gorm:"column:version;not null;COMMENT:'乐观锁版本'"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceBook) TableName() string    { return "finance_books" }
func (FinanceBook) TableComment() string { return "明账账本" }

type FinanceAccount struct {
	ID                 uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部资金账户ID'"`
	PublicID           string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID             uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	Name               string    `gorm:"column:name;size:64;not null;COMMENT:'账户名称'"`
	Type               string    `gorm:"column:type;size:16;not null;COMMENT:'账户类型'"`
	Institution        string    `gorm:"column:institution;size:128;not null;COMMENT:'金融机构'"`
	LastFour           string    `gorm:"column:last_four;size:4;not null;default:'';COMMENT:'支付账户末四位，可为空'"`
	RecognitionAliases string    `gorm:"column:recognition_aliases;type:text;not null;default:'[]';COMMENT:'识别支付账户使用的别名JSON数组'"`
	IncludeInNetWorth  bool      `gorm:"column:include_in_net_worth;not null;default:true;COMMENT:'是否计入账本净资产'"`
	OpeningBalanceFen  int64     `gorm:"column:opening_balance_fen;not null;COMMENT:'期初余额分'"`
	CreatedAt          time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt          time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceAccount) TableName() string    { return "finance_accounts" }
func (FinanceAccount) TableComment() string { return "资金账户" }

type FinanceCategory struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部分类ID'"`
	PublicID  string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID    uint      `gorm:"column:book_id;not null;index;uniqueIndex:idx_finance_category_book_name_kind;COMMENT:'账本ID'"`
	Name      string    `gorm:"column:name;size:64;not null;uniqueIndex:idx_finance_category_book_name_kind;COMMENT:'分类名称'"`
	Kind      string    `gorm:"column:kind;size:16;not null;uniqueIndex:idx_finance_category_book_name_kind;COMMENT:'收支分类类型'"`
	CreatedAt time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceCategory) TableName() string    { return "finance_categories" }
func (FinanceCategory) TableComment() string { return "收支分类" }

type FinanceTransaction struct {
	ID                    uint           `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'内部交易ID'"`
	PublicID              string         `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID                uint           `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	Merchant              string         `gorm:"column:merchant;size:128;not null;COMMENT:'商户或摘要'"`
	Note                  string         `gorm:"column:note;size:512;not null;COMMENT:'交易备注'"`
	Kind                  string         `gorm:"column:kind;size:16;not null;COMMENT:'交易类型:expense-支出,income-收入,transfer-转账,repayment-还款,refund-退款'"`
	Status                string         `gorm:"column:status;size:16;not null;COMMENT:'交易状态'"`
	AmountFen             int64          `gorm:"column:amount_fen;not null;COMMENT:'正整数金额分'"`
	SourceAccountID       uint           `gorm:"column:source_account_id;not null;COMMENT:'来源资金账户ID'"`
	DestinationAccountID  *uint          `gorm:"column:destination_account_id;COMMENT:'目标资金账户ID'"`
	CategoryID            *uint          `gorm:"column:category_id;COMMENT:'分类ID'"`
	CurrentJournalEntryID *uint          `gorm:"column:current_journal_entry_id;COMMENT:'当前有效分录ID'"`
	Version               int64          `gorm:"column:version;not null;COMMENT:'乐观锁版本'"`
	OccurredAt            time.Time      `gorm:"column:occurred_at;not null;index;COMMENT:'交易发生时间'"`
	DeletedAt             gorm.DeletedAt `gorm:"column:deleted_at;index;COMMENT:'软删除时间'"`
	CreatedBy             uint           `gorm:"column:created_by;not null;COMMENT:'创建用户ID'"`
	CreatedAt             time.Time      `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt             time.Time      `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceTransaction) TableName() string    { return "finance_transactions" }
func (FinanceTransaction) TableComment() string { return "用户可见交易聚合" }

type FinanceJournalEntry struct {
	ID              uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'分录ID'"`
	PublicID        string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID          uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	TransactionID   uint      `gorm:"column:transaction_id;not null;index;COMMENT:'交易ID'"`
	Status          string    `gorm:"column:status;size:16;not null;COMMENT:'分录状态'"`
	EntryType       string    `gorm:"column:entry_type;size:16;not null;COMMENT:'原始或冲销分录'"`
	ReversesEntryID *uint     `gorm:"column:reverses_entry_id;COMMENT:'被冲销分录ID'"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceJournalEntry) TableName() string    { return "finance_journal_entries" }
func (FinanceJournalEntry) TableComment() string { return "复式记账分录" }

type FinanceJournalLine struct {
	ID         uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'分录行ID'"`
	EntryID    uint      `gorm:"column:entry_id;not null;index;COMMENT:'分录ID'"`
	AccountID  *uint     `gorm:"column:account_id;index;COMMENT:'资金账户ID'"`
	CategoryID *uint     `gorm:"column:category_id;index;COMMENT:'分类ID'"`
	Side       string    `gorm:"column:side;size:6;not null;COMMENT:'debit或credit'"`
	AmountFen  int64     `gorm:"column:amount_fen;not null;COMMENT:'正整数金额分'"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceJournalLine) TableName() string    { return "finance_journal_lines" }
func (FinanceJournalLine) TableComment() string { return "复式记账分录行" }

type FinanceBudget struct {
	ID         uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'预算ID'"`
	PublicID   string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID     uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	CategoryID uint      `gorm:"column:category_id;not null;COMMENT:'分类ID'"`
	LimitFen   int64     `gorm:"column:limit_fen;not null;COMMENT:'预算上限分'"`
	Period     string    `gorm:"column:period;size:7;not null;COMMENT:'预算月份'"`
	CreatedAt  time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt  time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceBudget) TableName() string    { return "finance_budgets" }
func (FinanceBudget) TableComment() string { return "分类预算" }

type FinanceSavingsGoal struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'目标ID'"`
	PublicID  string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID    uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	Name      string    `gorm:"column:name;size:64;not null;COMMENT:'目标名称'"`
	TargetFen int64     `gorm:"column:target_fen;not null;COMMENT:'目标金额分'"`
	SavedFen  int64     `gorm:"column:saved_fen;not null;COMMENT:'已存金额分'"`
	DueAt     time.Time `gorm:"column:due_at;not null;COMMENT:'目标日期'"`
	CreatedAt time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceSavingsGoal) TableName() string    { return "finance_savings_goals" }
func (FinanceSavingsGoal) TableComment() string { return "储蓄目标" }

type FinanceCashflowBaseline struct {
	ID                   uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'基线ID'"`
	BookID               uint      `gorm:"column:book_id;not null;uniqueIndex;COMMENT:'账本ID'"`
	MonthlyIncomeFen     int64     `gorm:"column:monthly_income_fen;not null;COMMENT:'月收入分'"`
	MonthlyFixedCostsFen int64     `gorm:"column:monthly_fixed_costs_fen;not null;COMMENT:'月固定支出分'"`
	MonthlyGoalFen       int64     `gorm:"column:monthly_goal_fen;not null;COMMENT:'月储蓄目标分'"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceCashflowBaseline) TableName() string    { return "finance_cashflow_baselines" }
func (FinanceCashflowBaseline) TableComment() string { return "现金流基线" }

type FinanceCreditCardStatement struct {
	ID               uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'账单ID'"`
	PublicID         string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID           uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	AccountID        uint      `gorm:"column:account_id;not null;index;COMMENT:'信用账户ID'"`
	Period           string    `gorm:"column:period;size:7;not null;COMMENT:'账单周期'"`
	DueAt            time.Time `gorm:"column:due_at;not null;COMMENT:'到期时间'"`
	OpeningAmountFen int64     `gorm:"column:opening_amount_fen;not null;COMMENT:'期初或未匹配欠款分'"`
	TotalFen         int64     `gorm:"column:total_fen;not null;COMMENT:'账单总额分'"`
	PaidFen          int64     `gorm:"column:paid_fen;not null;COMMENT:'已还金额分'"`
	Status           string    `gorm:"column:status;size:16;not null;COMMENT:'账单状态'"`
	Version          int64     `gorm:"column:version;not null;COMMENT:'乐观锁版本'"`
	CreatedAt        time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt        time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceCreditCardStatement) TableName() string    { return "finance_credit_card_statements" }
func (FinanceCreditCardStatement) TableComment() string { return "信用卡账单" }

type FinanceStatementRepayment struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'还款ID'"`
	PublicID    string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID      uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	StatementID uint      `gorm:"column:statement_id;not null;index;COMMENT:'账单ID'"`
	AmountFen   int64     `gorm:"column:amount_fen;not null;COMMENT:'还款金额分'"`
	OccurredAt  time.Time `gorm:"column:occurred_at;not null;COMMENT:'还款发生时间'"`
	CreatedBy   uint      `gorm:"column:created_by;not null;COMMENT:'创建用户ID'"`
	CreatedAt   time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
}

func (FinanceStatementRepayment) TableName() string    { return "finance_statement_repayments" }
func (FinanceStatementRepayment) TableComment() string { return "账单还款记录" }

type FinanceLiability struct {
	ID                uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'负债ID'"`
	PublicID          string    `gorm:"column:public_id;size:36;uniqueIndex;not null;COMMENT:'公开UUIDv7标识'"`
	BookID            uint      `gorm:"column:book_id;not null;index;COMMENT:'账本ID'"`
	Name              string    `gorm:"column:name;size:64;not null;COMMENT:'负债名称'"`
	BalanceFen        int64     `gorm:"column:balance_fen;not null;COMMENT:'剩余本金分'"`
	MonthlyPaymentFen int64     `gorm:"column:monthly_payment_fen;not null;COMMENT:'月还款额分'"`
	NextDueAt         time.Time `gorm:"column:next_due_at;not null;COMMENT:'下次到期时间'"`
	CreatedAt         time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt         time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceLiability) TableName() string    { return "finance_liabilities" }
func (FinanceLiability) TableComment() string { return "贷款及其他负债" }

type FinanceReportAction struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'周报行动ID'"`
	BookID    uint      `gorm:"column:book_id;not null;uniqueIndex:idx_finance_report_action;COMMENT:'账本ID'"`
	WeekStart string    `gorm:"column:week_start;size:10;not null;uniqueIndex:idx_finance_report_action;COMMENT:'周起始日期'"`
	Action    string    `gorm:"column:action;size:256;not null;COMMENT:'下周行动'"`
	UpdatedBy uint      `gorm:"column:updated_by;not null;COMMENT:'更新用户ID'"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceReportAction) TableName() string    { return "finance_report_actions" }
func (FinanceReportAction) TableComment() string { return "周报行动" }

type FinanceUserTask struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'任务状态ID'"`
	BookID      uint      `gorm:"column:book_id;not null;uniqueIndex:idx_finance_user_task;COMMENT:'账本ID'"`
	AccountID   uint      `gorm:"column:account_id;not null;uniqueIndex:idx_finance_user_task;COMMENT:'用户ID'"`
	TaskKey     string    `gorm:"column:task_key;size:64;not null;uniqueIndex:idx_finance_user_task;COMMENT:'稳定任务键'"`
	DismissedAt time.Time `gorm:"column:dismissed_at;not null;COMMENT:'关闭时间'"`
}

func (FinanceUserTask) TableName() string    { return "finance_user_tasks" }
func (FinanceUserTask) TableComment() string { return "用户任务状态" }

type FinanceIdempotencyRecord struct {
	ID             uint      `gorm:"column:id;primaryKey;autoIncrement;COMMENT:'幂等记录ID'"`
	AccountID      uint      `gorm:"column:account_id;not null;index:idx_finance_idem,unique;COMMENT:'用户ID'"`
	Method         string    `gorm:"column:method;size:8;not null;index:idx_finance_idem,unique;COMMENT:'HTTP方法'"`
	CanonicalRoute string    `gorm:"column:canonical_route;size:192;not null;index:idx_finance_idem,unique;COMMENT:'规范路由'"`
	Key            string    `gorm:"column:key;size:128;not null;index:idx_finance_idem,unique;COMMENT:'幂等键'"`
	BodyHash       string    `gorm:"column:body_hash;size:64;not null;COMMENT:'请求体哈希'"`
	OwnerToken     string    `gorm:"column:owner_token;size:36;not null;COMMENT:'租约所有者'"`
	Status         string    `gorm:"column:status;size:16;not null;COMMENT:'处理状态'"`
	ResponseJSON   string    `gorm:"column:response_json;type:text;not null;COMMENT:'重放响应JSON'"`
	ExpiresAt      time.Time `gorm:"column:expires_at;not null;COMMENT:'租约或保留到期时间'"`
	CreatedAt      time.Time `gorm:"column:created_at;not null;COMMENT:'创建时间'"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null;COMMENT:'更新时间'"`
}

func (FinanceIdempotencyRecord) TableName() string    { return "finance_idempotency_records" }
func (FinanceIdempotencyRecord) TableComment() string { return "请求幂等状态" }
