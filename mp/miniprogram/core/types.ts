export type ISODateTime = string
export type MoneyFen = number

export interface Capabilities {
  ledgerSummary?: boolean
  repayment?: { sourceSelection: boolean; reversible: boolean }
  recognition: { enabled: boolean; maxUploadBytes: number; schemaVersion: number; supportedKinds: TransactionKind[]; jobInbox?: boolean; referenceMatching?: boolean; categorySuggestions?: boolean }
  import: { csv: boolean; xlsx: boolean; pdf: boolean }
  rules: boolean
  recurring: boolean
  timeline: boolean
  privacy: boolean
  dataExport: boolean
  pro: boolean
}

export interface Session { accountId: string; displayName: string; status: 'onboarding' | 'active'; privacyConsentRequired: boolean; privacyPolicyVersion: string }
export interface Book { id: string; name: string; kind: 'personal' | 'family'; role: 'owner' | 'editor' | 'viewer' }
export interface Entitlements { plan: 'free' | 'pro'; recognitionUsed: number; recognitionLimit: number; importUsed: number; importLimit: number; expiresAt?: ISODateTime }
export interface Baseline { monthlyIncomeFen: MoneyFen; monthlyFixedCostsFen: MoneyFen; monthlyGoalFen: MoneyFen }
export interface SafeToSpend { monthlySpentFen?: MoneyFen; amountFen: MoneyFen; status: 'ready' | 'insufficient_data'; incomeFen: MoneyFen; fixedCostsFen: MoneyFen; cardRepaymentsFen: MoneyFen; goalContributionFen: MoneyFen; daysRemaining: number; explanation: string }
export interface TaskItem { id: string; title: string; detail: string; tone: 'normal' | 'warning' | 'danger'; route: string }
export type TransactionKind = 'expense' | 'income' | 'transfer' | 'repayment' | 'refund'
export interface Transaction { repaymentLink?: 'linked' | 'legacy' | 'standalone'; statementId?: string; id: string; merchant: string; category: string; amountFen: MoneyFen; accountName: string; occurredAt: ISODateTime; status: 'confirmed' | 'pending' | 'duplicate'; note?: string; kind?: TransactionKind; sourceAccountId?: string; destinationAccountId?: string; categoryId?: string; version?: number; deletedAt?: ISODateTime }
export interface TransactionQuery { status?: Transaction['status']; category?: string; categoryId?: string; month?: string; cursor?: string }
export interface TransactionPage { summary?: { incomeFen: MoneyFen; spentFen: MoneyFen }; items: Transaction[]; nextCursor?: string }
export interface HomeSnapshot { book: Book; safeToSpend: SafeToSpend; tasks: TaskItem[]; recentTransactions: Transaction[]; weeklySpentFen: MoneyFen }
export interface Category { id: string; name: string; kind: string }
export interface CategoryRule { id: string; bookId: string; merchant: string; categoryId: string; priority: number; enabled: boolean; createdAt: ISODateTime; updatedAt: ISODateTime }
export interface CategoryRuleInput { merchant: string; categoryId: string; priority: number; enabled: boolean }
export type RecurringFrequency = 'daily' | 'weekly' | 'monthly'
export interface RecurringRule { id: string; bookId: string; kind: string; frequency: RecurringFrequency; interval: number; localTime: string; weekday?: number; monthday?: number; timezone: string; merchant: string; amountFen: MoneyFen; accountId: string; categoryId: string; startDate: string; endDate?: string; enabled: boolean; nextOccurrenceAt?: ISODateTime; createdAt: ISODateTime; updatedAt: ISODateTime }
export interface RecurringRuleInput { kind: string; frequency: RecurringFrequency; interval: number; localTime: string; weekday?: number; monthday?: number; merchant: string; amountFen: MoneyFen; accountId: string; categoryId: string; startDate: string; endDate?: string; enabled: boolean }
export interface RecurringOccurrence { id: string; bookId: string; ruleId: string; kind: string; merchant: string; amountFen: MoneyFen; accountId: string; categoryId: string; scheduledAt: ISODateTime; idempotencyKey: string; status: string; version: number; transactionId?: string; confirmedAt?: ISODateTime; skippedAt?: ISODateTime }
export interface TimelineEvent { id: string; sourceId: string; type: string; kind?: string; title: string; status?: string; period?: string; amountFen: MoneyFen; eventAt: ISODateTime; localDate: string; actual: boolean; scheduled: boolean }
export interface CalendarView { month: string; timezone: string; items: TimelineEvent[] }
export interface TimelineView { from: string; to: string; timezone: string; items: TimelineEvent[] }
export type IngestionJobStatus = 'queued' | 'processing' | 'needs_review' | 'completed' | 'failed' | 'cancelled'
export type RecognitionStatus = IngestionJobStatus | 'uploading' | 'succeeded' | 'canceled'
export interface TransactionDraft { id: string; kind: TransactionKind; merchant: string; note?: string; amountFen: MoneyFen; occurredAt?: ISODateTime; accountPublicId?: string; destinationAccountPublicId?: string; categoryPublicId?: string; suggestedCategoryName?: string; statementPublicId?: string; category?: string; confidenceBps?: number; confidence: number; duplicateOf?: string; selected: boolean; version: number }
export interface RecognitionJobSummary { id: string; kind?: string; source?: 'screenshot' | 'camera' | 'clipboard'; status: RecognitionStatus; progress: number; attempt: number; nextAttemptAt?: ISODateTime; createdAt?: ISODateTime; updatedAt?: ISODateTime; message: string; errorCode?: string; errorMessage?: string }
export interface RecognitionJob extends RecognitionJobSummary { drafts: TransactionDraft[] }
export interface RecognitionCreateInput { localPath?: string; text?: string; clipboardText?: string; source?: RecognitionJob['source'] }
export interface TransactionDraftPatch { version: number; kind?: TransactionKind; merchant?: string; note?: string; amountFen?: MoneyFen; occurredAt?: ISODateTime; accountPublicId?: string; destinationAccountPublicId?: string; categoryPublicId?: string; statementPublicId?: string; confidenceBps?: number; duplicateOf?: string; selected?: boolean }
export interface RecognitionTransaction { id: string; merchant: string; amountFen: MoneyFen; occurredAt: ISODateTime; status: string }
export interface RecognitionConfirmResult { job: RecognitionJob; transactions: RecognitionTransaction[] }
export type ImportSource = 'auto' | 'wechat' | 'alipay' | 'generic'
export interface ImportMapping { occurredAt: string; signedAmount: string; income: string; outcome: string; merchant: string; description: string; externalId: string; account: string; category: string; currency: string; sourceCurrency: string; amountUnit: 'yuan' | 'fen' | ''; delimiter: string; direction: string }
export interface ImportCreateInput { localPath: string; fileName?: string; source: ImportSource; mapping?: ImportMapping; defaultAccountId?: string; defaultCategoryId?: string; sourceCurrency?: string }
export interface ImportStats { total: number; imported: number; skipped: number; failed: number }
export interface ImportJob { id: string; kind: string; status: IngestionJobStatus; progress: number; attempt: number; source: ImportSource; mimeType?: string; sizeBytes?: number; sha256?: string; errorCode?: string; errorMessage?: string; stats: ImportStats; createdAt: ISODateTime; updatedAt: ISODateTime }
export interface ImportDraft { id: string; row?: number; source?: ImportSource; externalId?: string; fingerprint?: string; kind: string; merchant: string; note?: string; amountFen: MoneyFen; occurredAt?: ISODateTime; accountId?: string; categoryId?: string; duplicateOf?: string; selected: boolean; version: number }
export interface ImportPreview { job: ImportJob; drafts: ImportDraft[]; rowErrors: Array<{ row: number; field?: string; code: string; message: string }>; stats: ImportStats }
export interface ImportMappingInput { source: ImportSource; defaultAccountId?: string; defaultCategoryId?: string; sourceCurrency?: string; mapping: ImportMapping }
export interface ImportConfirmResult { job: ImportJob; imported: number; skipped: number; failed: number; transactionIds: string[]; rowErrors: Array<{ row: number; field?: string; code: string; message: string }> }
export interface Budget { id: string; categoryId: string; category: string; limitFen: MoneyFen; spentFen: MoneyFen; period: string }
export interface BudgetInput { id?: string; categoryId: string; category: string; limitFen: MoneyFen; period: string }
export interface Goal { id: string; name: string; targetFen: MoneyFen; savedFen: MoneyFen; dueAt: ISODateTime }
export interface GoalInput { id?: string; name: string; targetFen: MoneyFen; savedFen: MoneyFen; dueAt: ISODateTime }
export interface WeeklyReport { incomeFen?: MoneyFen; previousSpentFen?: MoneyFen; daily?: Array<{ date: string; amountFen: MoneyFen }>; weekLabel: string; status: 'ready' | 'insufficient_data'; spentFen: MoneyFen; changePercent: number; topCategory: string; insight: string; action: string; categorySummary: Array<{ name: string; amountFen: MoneyFen; percent: number }> }
export interface ReportPeriod { period: string; incomeFen: MoneyFen; spentFen: MoneyFen; balanceFen: MoneyFen; transactionCount: number }
export interface AnalyticsSnapshot { totalFen?: MoneyFen; periods?: ReportPeriod[]; title: string; summary: string; points: Array<{ label: string; amountFen: MoneyFen }> }
export interface Account { id: string; name: string; type: 'cash' | 'debit' | 'credit' | 'loan'; balanceFen: MoneyFen; institution: string; includeInNetWorth: boolean; lastFour?: string; recognitionAliases?: string[]; typeEditable?: boolean }
export interface AccountPatch { name?: string; type?: Account['type']; balanceFen?: MoneyFen; institution?: string; includeInNetWorth?: boolean; lastFour?: string; recognitionAliases?: string[] }
export interface RepaymentInput { key: string; sourceAccountId: string; occurredAt: ISODateTime; version: number }
export interface CreditCardStatement { transactionId?: string; version?: number; id: string; cardId: string; period: string; dueAt: ISODateTime; totalFen: MoneyFen; paidFen: MoneyFen; status: 'open' | 'partial' | 'paid' | 'overdue' }
export interface Liability { id: string; name: string; balanceFen: MoneyFen; monthlyPaymentFen: MoneyFen; nextDueAt: ISODateTime }
export interface LiabilityInput { name: string; balanceFen: MoneyFen; monthlyPaymentFen: MoneyFen; nextDueAt: ISODateTime }
export interface LiabilityPatch { name?: string; balanceFen?: MoneyFen; monthlyPaymentFen?: MoneyFen; nextDueAt?: ISODateTime }
export interface Member { id: string; accountId?: string; name: string; role: 'owner' | 'editor' | 'viewer'; status: 'active' | 'invited' | 'expired' }
export interface Invitation { id: string; bookId: string; code?: string; token?: string; status: 'active' | 'accepted' | 'expired'; role?: Member['role']; expiresAt: ISODateTime; sharePath?: string }
export interface Order { id: string; product: 'pro_30d' | 'pro_365d'; amountFen: MoneyFen; status: 'created' | 'paid' | 'failed' | 'unknown' | 'refunded'; createdAt: ISODateTime }
export interface RefundRequest { id: string; orderId: string; reason: string; status: 'submitted' | 'approved' | 'rejected' | 'completed' }
export interface Preferences { weeklyReportReminder: boolean; cardDueReminder: boolean; originalImageRetention: 'delete_after_processing' | 'keep_30_days'; analyticsConsent: boolean }
export interface PrivacyPreferences { originalImageRetention: 'delete_after_processing' | 'keep_30_days'; analyticsConsent: boolean }
export type DataExportScope = 'profile' | 'book'
export type DataExportStatus = 'preparing' | 'ready' | 'failed' | 'expired'
export interface DataExportTask { exportId: string; scope: DataExportScope; status: DataExportStatus; expiresAt: ISODateTime; readyAt?: ISODateTime; failureMessage?: string }
export interface DataExportCreateResult { exportId: string; status: DataExportStatus; expiresAt: ISODateTime }
export interface DataExportDownload { tempFilePath: string }
export interface NotificationTemplateState { templateId: string; mode: 'one_time' | 'long_term'; state: string; availableGrants: number; requiresAuthorization: boolean }
export interface NotificationPreferences { weeklyReportReminder: boolean; cardDueReminder: boolean; templates: Record<string, NotificationTemplateState> }
export interface OnboardingInput {
  primaryGoal: 'control_spending' | 'track_card_debt' | 'plan_repayment' | 'increase_savings'
  book: { name: string; kind: Book['kind'] }
  baseline: { monthlyIncomeFen: MoneyFen; monthlyFixedCostsFen: MoneyFen; monthlyGoalFen: MoneyFen }
  accounts: Array<{ name: string; type: Account['type']; institution: string; openingBalanceFen: MoneyFen }>
  reminders: { weeklyReportReminder: boolean; cardDueReminder: boolean; subscriptionDecisions: Record<string, string> }
}
export interface OnboardingResult { book: Book; primaryGoal: OnboardingInput['primaryGoal']; accounts: Account[]; status: 'active' }

export interface MockDatabaseState {
  schemaVersion: number
  scenarioId: string
  session: Session
  books: Book[]
  currentBookId: string
  entitlements: Entitlements
  transactions: Transaction[]
  categories: Category[]
  categoryRules: CategoryRule[]
  recurringRules: RecurringRule[]
  recurringOccurrences: RecurringOccurrence[]
  tasks: TaskItem[]
  recognitionJobs: RecognitionJob[]
  budgets: Budget[]
  goals: Goal[]
  accounts: Account[]
  statements: CreditCardStatement[]
  liabilities: Liability[]
  members: Member[]
  invitations: Invitation[]
  orders: Order[]
  refunds: RefundRequest[]
  preferences: Preferences
}
