import type { Baseline, RepaymentInput, TransactionQuery, Account, AccountPatch, AnalyticsSnapshot, Book, Budget, BudgetInput, CalendarView, Capabilities, Category, CategoryRule, CategoryRuleInput, CreditCardStatement, DataExportCreateResult, DataExportDownload, DataExportScope, DataExportTask, Entitlements, Goal, GoalInput, HomeSnapshot, ImportConfirmResult, ImportCreateInput, ImportJob, ImportMappingInput, ImportPreview, Invitation, Liability, LiabilityInput, LiabilityPatch, Member, NotificationPreferences, OnboardingInput, OnboardingResult, Order, PrivacyPreferences, RecognitionConfirmResult, RecognitionCreateInput, RecognitionJob, RecognitionJobSummary, RecurringOccurrence, RecurringRule, RecurringRuleInput, RefundRequest, Session, TimelineView, Transaction, TransactionDraft, TransactionDraftPatch, TransactionPage, WeeklyReport } from './types'

export type GatewayErrorCode = 'unauthorized' | 'privacy_required' | 'forbidden' | 'validation' | 'not_found' | 'conflict' | 'quota_exhausted' | 'feature_unavailable' | 'offline' | 'timeout' | 'unknown'
export type GatewayResult<T> = { ok: true; data: T; requestId: string } | { ok: false; code: GatewayErrorCode; message: string; requestId: string; retryable: boolean }

export interface FinanceGateway {
  setAuthExpiredHandler(handler: () => void): void
  capabilities: { get(): Promise<GatewayResult<Capabilities>> }
  session: { get(): Promise<GatewayResult<Session>>; loginWithWechatCode(code: string, displayName?: string, privacyConsent?: { accepted: boolean; policyVersion: string }): Promise<GatewayResult<Session>> }
  profile: { update(input: { displayName: string }): Promise<GatewayResult<Session>>; updatePrivacyConsent(input: { accepted: boolean; policyVersion: string }): Promise<GatewayResult<Session>> }
  baselines: { get(): Promise<GatewayResult<Baseline>>; save(input: Baseline): Promise<GatewayResult<Baseline>> }
  onboarding: { complete(input: OnboardingInput): Promise<GatewayResult<OnboardingResult>> }
  books: { list(): Promise<GatewayResult<Book[]>>; switchBook(bookId: string): Promise<GatewayResult<Book>>; create(input: { name: string; kind: Book['kind'] }): Promise<GatewayResult<Book>> }
  members: { list(bookId: string): Promise<GatewayResult<Member[]>>; updateRole(memberId: string, role: Member['role']): Promise<GatewayResult<Member>>; remove(memberId: string): Promise<GatewayResult<null>>; transferOwnership(memberId: string): Promise<GatewayResult<Member>>; leave(bookId: string): Promise<GatewayResult<null>> }
  invitations: { create(bookId: string, role?: 'editor' | 'viewer'): Promise<GatewayResult<Invitation>>; preview(token: string): Promise<GatewayResult<{ bookId: string; bookName: string; role: Member['role']; expiresAt: string }>>; accept(token: string): Promise<GatewayResult<Book>> }
  homeSnapshot: { get(bookId: string): Promise<GatewayResult<HomeSnapshot>> }
  safeToSpend: { recalculate(bookId: string): Promise<GatewayResult<HomeSnapshot['safeToSpend']>> }
  tasks: { dismiss(taskId: string): Promise<GatewayResult<null>> }
  categories: { list(): Promise<GatewayResult<Category[]>>; create(input: { name: string; kind: string }): Promise<GatewayResult<Category>> }
  categoryRules: { list(): Promise<GatewayResult<CategoryRule[]>>; get(ruleId: string): Promise<GatewayResult<CategoryRule>>; create(input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>>; update(ruleId: string, input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>>; remove(ruleId: string): Promise<GatewayResult<null>> }
  recurringRules: { list(): Promise<GatewayResult<RecurringRule[]>>; get(ruleId: string): Promise<GatewayResult<RecurringRule>>; create(input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>>; update(ruleId: string, input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>>; remove(ruleId: string): Promise<GatewayResult<null>> }
  recurringOccurrences: { list(status?: string): Promise<GatewayResult<RecurringOccurrence[]>>; get(occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>>; confirm(occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>>; skip(occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> }
  calendar: { list(month: string): Promise<GatewayResult<CalendarView>> }
  timeline: { list(input: { from: string; to: string; types?: string[] }): Promise<GatewayResult<TimelineView>> }
  recognitionJobs: { list(input?: { statuses?: RecognitionJobSummary['status'][]; limit?: number }): Promise<GatewayResult<RecognitionJobSummary[]>>; create(input: RecognitionCreateInput): Promise<GatewayResult<RecognitionJob>>; get(jobId: string): Promise<GatewayResult<RecognitionJob>>; cancel(jobId: string): Promise<GatewayResult<RecognitionJob>> }
  transactionDrafts: { update(jobId: string, draftId: string, patch: TransactionDraftPatch): Promise<GatewayResult<TransactionDraft>>; confirm(jobId: string, draftIds: string[]): Promise<GatewayResult<RecognitionConfirmResult>> }
  transactions: { list(input?: TransactionQuery): Promise<GatewayResult<TransactionPage>>; trash(): Promise<GatewayResult<Transaction[]>>; get(id: string): Promise<GatewayResult<Transaction>>; save(input: Omit<Transaction, 'id'> & { id?: string }, idempotencyKey?: string): Promise<GatewayResult<Transaction>>; remove(id: string, version: number): Promise<GatewayResult<null>>; restore(id: string, version: number): Promise<GatewayResult<Transaction>> }
  imports: { create(input: ImportCreateInput): Promise<GatewayResult<ImportJob>>; get(jobId: string): Promise<GatewayResult<ImportJob>>; preview(jobId: string): Promise<GatewayResult<ImportPreview>>; updateMapping(jobId: string, input: ImportMappingInput): Promise<GatewayResult<ImportPreview>>; confirm(jobId: string, draftIds: string[]): Promise<GatewayResult<ImportConfirmResult>>; cancel(jobId: string): Promise<GatewayResult<null>> }
  budgets: { list(): Promise<GatewayResult<Budget[]>>; save(input: BudgetInput): Promise<GatewayResult<Budget>> }
  goals: { list(): Promise<GatewayResult<Goal[]>>; save(input: GoalInput): Promise<GatewayResult<Goal>> }
  weeklyReports: { current(): Promise<GatewayResult<WeeklyReport>>; updateAction(action: string): Promise<GatewayResult<WeeklyReport>> }
  analytics: { monthly(): Promise<GatewayResult<AnalyticsSnapshot>>; yearly(): Promise<GatewayResult<AnalyticsSnapshot>>; byCategory(): Promise<GatewayResult<AnalyticsSnapshot>> }
  accounts: { list(): Promise<GatewayResult<Account[]>>; save(input: Account): Promise<GatewayResult<Account>>; update(accountId: string, input: AccountPatch): Promise<GatewayResult<Account>>; updateRules(accountId: string, input: { includeInNetWorth: boolean }): Promise<GatewayResult<Account>> }
  creditCards: { statements(): Promise<GatewayResult<CreditCardStatement[]>> }
  statements: { get(id: string): Promise<GatewayResult<CreditCardStatement>> }
  repayments: { record(statementId: string, amountFen: number, input: RepaymentInput): Promise<GatewayResult<CreditCardStatement>> }
  liabilities: { list(): Promise<GatewayResult<Liability[]>>; create(input: LiabilityInput): Promise<GatewayResult<Liability>>; update(liabilityId: string, input: LiabilityPatch): Promise<GatewayResult<Liability>>; remove(liabilityId: string): Promise<GatewayResult<null>> }
  entitlements: { get(): Promise<GatewayResult<Entitlements>> }
  usage: { get(): Promise<GatewayResult<Pick<Entitlements, 'recognitionUsed' | 'recognitionLimit' | 'importUsed' | 'importLimit'>>> }
  orders: { create(product: Order['product']): Promise<GatewayResult<Order>>; list(): Promise<GatewayResult<Order[]>> }
  refundRequests: { create(orderId: string, reason: string): Promise<GatewayResult<RefundRequest>>; list(): Promise<GatewayResult<RefundRequest[]>> }
  notificationPreferences: { get(bookId?: string): Promise<GatewayResult<NotificationPreferences>>; update(patch: Partial<Pick<NotificationPreferences, 'weeklyReportReminder' | 'cardDueReminder'>>, bookId?: string): Promise<GatewayResult<NotificationPreferences>>; authorize(decisions: Record<string, string>, code?: string): Promise<GatewayResult<NotificationPreferences>> }
  privacyPreferences: { get(): Promise<GatewayResult<PrivacyPreferences>>; update(patch: Partial<PrivacyPreferences>): Promise<GatewayResult<PrivacyPreferences>> }
  dataExport: { create(input: { scope: DataExportScope; bookId?: string }): Promise<GatewayResult<DataExportCreateResult>>; get(exportId: string): Promise<GatewayResult<DataExportTask>>; requestDownloadToken(exportId: string): Promise<GatewayResult<{ token: string }>>; download(exportId: string, token: string): Promise<GatewayResult<DataExportDownload>> }
}

export interface MockDevControls {
  dev: { listScenarios(): Promise<GatewayResult<Array<{ id: string; name: string; description: string }>>>; activateScenario(id: string): Promise<GatewayResult<{ id: string }>>; reset(): Promise<GatewayResult<{ id: string }>>; clear(): Promise<GatewayResult<null>> }
  resolveMockOrder(orderId: string, outcome: Order['status']): Promise<GatewayResult<Order>>
}

export type RuntimeFinanceGateway = FinanceGateway
