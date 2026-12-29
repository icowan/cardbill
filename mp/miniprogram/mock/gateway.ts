import type { FinanceGateway, GatewayErrorCode, GatewayResult, MockDevControls } from '../core/gateway'
import type { Account, AccountPatch, AnalyticsSnapshot, Book, Budget, BudgetInput, CalendarView, Capabilities, Category, CategoryRule, CategoryRuleInput, CreditCardStatement, DataExportCreateResult, DataExportDownload, DataExportScope, DataExportTask, Goal, GoalInput, HomeSnapshot, ImportConfirmResult, ImportCreateInput, ImportJob, ImportMappingInput, ImportPreview, Invitation, Liability, LiabilityInput, LiabilityPatch, Member, NotificationPreferences, OnboardingInput, OnboardingResult, Order, PrivacyPreferences, RecognitionConfirmResult, RecognitionCreateInput, RecognitionJob, RecognitionJobSummary, RecurringOccurrence, RecurringRule, RecurringRuleInput, RefundRequest, Session, TimelineEvent, TimelineView, Transaction, TransactionDraft, TransactionDraftPatch, WeeklyReport } from '../core/types'
import { MockDatabase } from './database'
import { MOCK_SCENARIOS } from './scenarios'

const wait = (milliseconds: number): Promise<void> => new Promise(resolve => setTimeout(resolve, milliseconds))

export class MockFinanceGateway implements FinanceGateway, MockDevControls {
  private requestSequence = 0
  private deletedTransactions = new Map<string, Transaction>()
  private exportTasks = new Map<string, DataExportTask>()
  private exportTokens = new Map<string, string>()
  private importJobs = new Map<string, { job: ImportJob; preview: ImportPreview }>()

  constructor(private readonly database: MockDatabase, private readonly delayMs = 120) {}

  setAuthExpiredHandler(_handler: () => void): void {}

  capabilities = {
    get: async (): Promise<GatewayResult<Capabilities>> => this.success({
      recognition: { enabled: true, maxUploadBytes: 10 << 20, schemaVersion: 2, supportedKinds: ['expense', 'income', 'transfer', 'repayment', 'refund'], jobInbox: true, referenceMatching: true, categorySuggestions: true },
      import: { csv: true, xlsx: true, pdf: true },
      rules: true,
      recurring: true,
      timeline: true,
      privacy: true,
      dataExport: true,
      pro: false,
    }),
  }

  private async success<T>(data: T): Promise<GatewayResult<T>> {
    await wait(this.delayMs)
    this.requestSequence += 1
    return { ok: true, data, requestId: `mock-${String(this.requestSequence).padStart(4, '0')}` }
  }

  private async failure<T>(code: GatewayErrorCode, message: string, retryable = false): Promise<GatewayResult<T>> {
    await wait(this.delayMs)
    this.requestSequence += 1
    return { ok: false, code, message, retryable, requestId: `mock-${String(this.requestSequence).padStart(4, '0')}` }
  }

  private home(): HomeSnapshot {
    const state = this.database.snapshot()
    const book = state.books.find(item => item.id === state.currentBookId) ?? state.books[0]
    const insufficient = state.scenarioId === 'incomplete' || state.scenarioId === 'fresh'
    return {
      book,
      safeToSpend: {
        amountFen: insufficient ? 0 : 326840,
        status: insufficient ? 'insufficient_data' : 'ready',
        incomeFen: 1600000,
        fixedCostsFen: 628000,
        cardRepaymentsFen: 248620,
        goalContributionFen: 120000,
        daysRemaining: 20,
        explanation: insufficient ? '补全收入、固定支出和还款后才能计算' : '收入减去固定支出、信用卡还款和储蓄目标后，本月还能安排这些钱。',
      },
      tasks: state.tasks,
      recentTransactions: state.transactions.slice(0, 5),
      weeklySpentFen: state.transactions.reduce((sum, item) => sum + item.amountFen, 0),
    }
  }

  session = {
    get: async (): Promise<GatewayResult<Session>> => this.success(this.database.snapshot().session),
    loginWithWechatCode: async (_code: string, _displayName?: string, privacyConsent?: { accepted: boolean; policyVersion: string }): Promise<GatewayResult<Session>> => {
      if (this.database.snapshot().scenarioId === 'recovery_errors') return this.failure('unauthorized', '本地会话已过期，请重新登录')
      const state = this.database.update(next => {
        next.session.status = 'active'
        next.session.privacyConsentRequired = !(privacyConsent?.accepted ?? false)
        if (privacyConsent?.policyVersion) next.session.privacyPolicyVersion = privacyConsent.policyVersion
      })
      return this.success(state.session)
    },
  }

  profile = {
    update: async (input: { displayName: string }): Promise<GatewayResult<Session>> => {
      if (!input.displayName.trim()) return this.failure('validation', '昵称不能为空')
      const state = this.database.update(next => { next.session.displayName = input.displayName.trim() })
      return this.success(state.session)
    },
    updatePrivacyConsent: async (input: { accepted: boolean; policyVersion: string }): Promise<GatewayResult<Session>> => {
      if (!input.accepted) return this.failure('validation', '请先同意明账隐私政策')
      const state = this.database.update(next => { next.session.privacyConsentRequired = false; next.session.privacyPolicyVersion = input.policyVersion })
      return this.success(state.session)
    },
  }

  private baseline = { monthlyIncomeFen: 0, monthlyFixedCostsFen: 0, monthlyGoalFen: 0 }
  baselines = {
    get: async () => this.success({ ...this.baseline }),
    save: async (input: OnboardingInput['baseline']) => this.success(this.baseline = { ...input }),
  }

  onboarding = {
    complete: async (input: OnboardingInput): Promise<GatewayResult<OnboardingResult>> => {
      if (!input.book.name.trim()) return this.failure('validation', '账本名称不能为空')
      const book: Book = { id: `book-onboarding-${this.database.snapshot().books.length + 1}`, name: input.book.name.trim(), kind: input.book.kind, role: 'owner' }
      const accounts = input.accounts.map((account, index): Account => ({ id: `account-onboarding-${index + 1}`, name: account.name, type: account.type, institution: account.institution, balanceFen: account.openingBalanceFen, includeInNetWorth: true }))
      this.database.update(next => {
        next.books = [book]
        next.currentBookId = book.id
        next.accounts = accounts
        next.members = [{ id: 'member-onboarding-owner', name: next.session.displayName, role: 'owner', status: 'active' }]
        next.session.status = 'active'
        next.session.privacyConsentRequired = false
      })
      return this.success({ book, primaryGoal: input.primaryGoal, accounts, status: 'active' })
    },
  }

  books = {
    list: async (): Promise<GatewayResult<Book[]>> => this.success(this.database.snapshot().books),
    switchBook: async (bookId: string): Promise<GatewayResult<Book>> => {
      const book = this.database.snapshot().books.find(item => item.id === bookId)
      if (!book) return this.failure('validation', '账本不存在')
      this.database.update(next => { next.currentBookId = bookId })
      return this.success(book)
    },
    create: async (input: { name: string; kind: Book['kind'] }): Promise<GatewayResult<Book>> => {
      if (!input.name.trim()) return this.failure('validation', '账本名称不能为空')
      const book: Book = { id: `book-mock-${this.database.snapshot().books.length + 1}`, name: input.name.trim(), kind: input.kind, role: 'owner' }
      this.database.update(next => { next.books.push(book); next.currentBookId = book.id })
      return this.success(book)
    },
  }

  members = {
    list: async (_bookId: string): Promise<GatewayResult<Member[]>> => this.database.snapshot().scenarioId === 'recovery_errors' ? this.failure('forbidden', '你没有管理这个家庭账本的权限') : this.success(this.database.snapshot().members),
    updateRole: async (memberId: string, role: Member['role']): Promise<GatewayResult<Member>> => {
      const member = this.database.snapshot().members.find(item => item.id === memberId)
      if (!member) return this.failure('validation', '成员不存在')
      if (member.role === 'owner') return this.failure('forbidden', '所有者不能直接修改自己的角色')
      const state = this.database.update(next => { const target = next.members.find(item => item.id === memberId); if (target) target.role = role })
      return this.success(state.members.find(item => item.id === memberId) as Member)
    },
    remove: async (memberId: string): Promise<GatewayResult<null>> => {
      this.database.update(next => { next.members = next.members.filter(item => item.id !== memberId || item.role === 'owner') })
      return this.success(null)
    },
    transferOwnership: async (memberId: string): Promise<GatewayResult<Member>> => {
      const state = this.database.update(next => { next.members.forEach(member => { if (member.role === 'owner') member.role = 'editor'; if (member.id === memberId) member.role = 'owner' }) })
      const member = state.members.find(item => item.id === memberId)
      return member ? this.success(member) : this.failure('validation', '接收所有权的成员不存在')
    },
    leave: async (bookId: string): Promise<GatewayResult<null>> => {
      if (this.database.snapshot().currentBookId === bookId) return this.failure('conflict', '所有者必须先转移所有权')
      return this.success(null)
    },
  }

  invitations = {
    create: async (bookId: string, role: 'editor' | 'viewer' = 'editor'): Promise<GatewayResult<Invitation>> => {
      const token = `MZ-NEW-${this.database.snapshot().invitations.length + 26}`
      const invitation: Invitation = { id: `invite-mock-${this.database.snapshot().invitations.length + 1}`, bookId, code: token, token, role, status: 'active', expiresAt: '2026-07-18T23:59:59+08:00', sharePath: `/flows/pages/family/index?invite=${token}` }
      this.database.update(next => { next.invitations.push(invitation) })
      return this.success(invitation)
    },
    preview: async (token: string): Promise<GatewayResult<{ bookId: string; bookName: string; role: Member['role']; expiresAt: string }>> => {
      const invitation = this.database.snapshot().invitations.find(item => (item.token === token || item.code === token) && item.status === 'active')
      const book = invitation ? this.database.snapshot().books.find(item => item.id === invitation.bookId) : undefined
      return book && invitation ? this.success({ bookId: book.id, bookName: book.name, role: invitation.role || 'editor', expiresAt: invitation.expiresAt }) : this.failure('validation', '邀请令牌无效')
    },
    accept: async (code: string): Promise<GatewayResult<Book>> => {
      if (this.database.snapshot().scenarioId === 'recovery_errors') return this.failure('conflict', '邀请已失效，请让账本所有者重新邀请')
      const invitation = this.database.snapshot().invitations.find(item => (item.code === code || item.token === code) && item.status === 'active')
      const book = invitation ? this.database.snapshot().books.find(item => item.id === invitation.bookId) : undefined
      return book ? this.success(book) : this.failure('validation', '邀请口令无效')
    },
  }

  homeSnapshot = {
    get: async (_bookId: string): Promise<GatewayResult<HomeSnapshot>> => {
      if (this.database.snapshot().scenarioId === 'recovery_errors') return this.failure('offline', '当前离线，已保留本地操作', true)
      return this.success(this.home())
    },
  }

  safeToSpend = { recalculate: async (_bookId: string) => this.success(this.home().safeToSpend) }
  tasks = { dismiss: async (taskId: string) => { this.database.update(next => { next.tasks = next.tasks.filter(item => item.id !== taskId) }); return this.success(null) } }

  categories = {
    list: async (): Promise<GatewayResult<Category[]>> => this.success(this.database.snapshot().categories),
    create: async (input: { name: string; kind: string }): Promise<GatewayResult<Category>> => {
      const name = input.name.trim()
      const existing = this.database.snapshot().categories.find(item => item.name === name && item.kind === input.kind)
      if (existing) return this.success(existing)
      const category = { id: `category-${this.database.snapshot().categories.length + 1}`, name, kind: input.kind }
      this.database.update(next => { next.categories.push(category) })
      return this.success(category)
    },
  }

  categoryRules = {
    list: async (): Promise<GatewayResult<CategoryRule[]>> => this.success(this.database.snapshot().categoryRules),
    get: async (ruleId: string): Promise<GatewayResult<CategoryRule>> => {
      const rule = this.database.snapshot().categoryRules.find(item => item.id === ruleId)
      return rule ? this.success(rule) : this.failure('not_found', '分类规则不存在')
    },
    create: async (input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>> => {
      if (!input.merchant.trim() || !input.categoryId) return this.failure('validation', '请填写商户关键字并选择分类')
      const now = new Date().toISOString()
      const rule: CategoryRule = { ...input, merchant: input.merchant.trim(), id: `category-rule-mock-${this.database.snapshot().categoryRules.length + 1}`, bookId: this.database.snapshot().currentBookId, createdAt: now, updatedAt: now }
      this.database.update(next => { next.categoryRules.push(rule) })
      return this.success(rule)
    },
    update: async (ruleId: string, input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>> => {
      const current = this.database.snapshot().categoryRules.find(item => item.id === ruleId)
      if (!current) return this.failure('not_found', '分类规则不存在')
      if (!input.merchant.trim() || !input.categoryId) return this.failure('validation', '请填写商户关键字并选择分类')
      const updated = { ...current, ...input, merchant: input.merchant.trim(), updatedAt: new Date().toISOString() }
      this.database.update(next => { const index = next.categoryRules.findIndex(item => item.id === ruleId); if (index >= 0) next.categoryRules[index] = updated })
      return this.success(updated)
    },
    remove: async (ruleId: string): Promise<GatewayResult<null>> => {
      if (!this.database.snapshot().categoryRules.some(item => item.id === ruleId)) return this.failure('not_found', '分类规则不存在')
      this.database.update(next => { next.categoryRules = next.categoryRules.filter(item => item.id !== ruleId) })
      return this.success(null)
    },
  }

  recurringRules = {
    list: async (): Promise<GatewayResult<RecurringRule[]>> => this.success(this.database.snapshot().recurringRules),
    get: async (ruleId: string): Promise<GatewayResult<RecurringRule>> => {
      const rule = this.database.snapshot().recurringRules.find(item => item.id === ruleId)
      return rule ? this.success(rule) : this.failure('not_found', '周期账规则不存在')
    },
    create: async (input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>> => {
      if (!input.merchant.trim() || !input.accountId || !input.categoryId || input.amountFen <= 0) return this.failure('validation', '请填写完整的周期账信息')
      const now = new Date().toISOString()
      const rule: RecurringRule = { ...input, merchant: input.merchant.trim(), id: `recurring-rule-mock-${this.database.snapshot().recurringRules.length + 1}`, bookId: this.database.snapshot().currentBookId, timezone: 'Asia/Shanghai', createdAt: now, updatedAt: now }
      this.database.update(next => { next.recurringRules.push(rule) })
      return this.success(rule)
    },
    update: async (ruleId: string, input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>> => {
      const current = this.database.snapshot().recurringRules.find(item => item.id === ruleId)
      if (!current) return this.failure('not_found', '周期账规则不存在')
      if (!input.merchant.trim() || !input.accountId || !input.categoryId || input.amountFen <= 0) return this.failure('validation', '请填写完整的周期账信息')
      const updated = { ...current, ...input, merchant: input.merchant.trim(), updatedAt: new Date().toISOString() }
      this.database.update(next => { const index = next.recurringRules.findIndex(item => item.id === ruleId); if (index >= 0) next.recurringRules[index] = updated })
      return this.success(updated)
    },
    remove: async (ruleId: string): Promise<GatewayResult<null>> => {
      if (!this.database.snapshot().recurringRules.some(item => item.id === ruleId)) return this.failure('not_found', '周期账规则不存在')
      this.database.update(next => { next.recurringRules = next.recurringRules.filter(item => item.id !== ruleId) })
      return this.success(null)
    },
  }

  recurringOccurrences = {
    list: async (status = ''): Promise<GatewayResult<RecurringOccurrence[]>> => { const items = this.database.snapshot().recurringOccurrences.filter(item => !status || item.status === status); return this.success(items) },
    get: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => { const item = this.database.snapshot().recurringOccurrences.find(value => value.id === occurrenceId); return item ? this.success(item) : this.failure('not_found', '周期账实例不存在') },
    confirm: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => this.updateOccurrence(occurrenceId, 'confirmed'),
    skip: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => this.updateOccurrence(occurrenceId, 'skipped'),
  }

  private async updateOccurrence(occurrenceId: string, status: 'confirmed' | 'skipped'): Promise<GatewayResult<RecurringOccurrence>> {
    const current = this.database.snapshot().recurringOccurrences.find(item => item.id === occurrenceId)
    if (!current) return this.failure('not_found', '周期账实例不存在')
    if (current.status !== 'pending') return this.failure('conflict', '这个周期账实例已经处理过了')
    const now = new Date().toISOString()
    const updated: RecurringOccurrence = { ...current, status, version: current.version + 1, ...(status === 'confirmed' ? { confirmedAt: now } : { skippedAt: now }) }
    this.database.update(next => { const index = next.recurringOccurrences.findIndex(item => item.id === occurrenceId); if (index >= 0) next.recurringOccurrences[index] = updated })
    return this.success(updated)
  }

  private timelineEvents(): TimelineEvent[] {
    const state = this.database.snapshot()
    const transactionEvents = state.transactions.map(item => ({ id: `transaction:${item.id}`, sourceId: item.id, type: 'transaction', kind: item.kind, title: item.merchant, status: item.status, amountFen: item.amountFen, eventAt: item.occurredAt, localDate: item.occurredAt.slice(0, 10), actual: true, scheduled: false }))
    const statementEvents = state.statements.map(item => ({ id: `credit_card_statement:${item.id}`, sourceId: item.id, type: 'credit_card_statement', title: '信用卡账单', status: item.status, period: item.period, amountFen: Math.max(0, item.totalFen - item.paidFen), eventAt: item.dueAt, localDate: item.dueAt.slice(0, 10), actual: false, scheduled: true }))
    const liabilityEvents = state.liabilities.map(item => ({ id: `liability:${item.id}`, sourceId: item.id, type: 'liability', title: item.name, amountFen: item.monthlyPaymentFen, eventAt: item.nextDueAt, localDate: item.nextDueAt.slice(0, 10), actual: false, scheduled: true }))
    return [...transactionEvents, ...statementEvents, ...liabilityEvents]
  }

  calendar = { list: async (month: string): Promise<GatewayResult<CalendarView>> => this.success({ month, timezone: 'Asia/Shanghai', items: this.timelineEvents().filter(item => item.localDate.startsWith(month)) }) }
  timeline = { list: async (input: { from: string; to: string; types?: string[] }): Promise<GatewayResult<TimelineView>> => { const items = this.timelineEvents().filter(item => item.localDate >= input.from.slice(0, 10) && item.localDate < input.to.slice(0, 10) && (!input.types?.length || input.types.includes(item.type))); return this.success({ from: input.from, to: input.to, timezone: 'Asia/Shanghai', items }) } }

  recognitionJobs = {
    list: async (input?: { statuses?: RecognitionJobSummary['status'][]; limit?: number }): Promise<GatewayResult<RecognitionJobSummary[]>> => {
      let jobs = this.database.snapshot().recognitionJobs
      if (input?.statuses?.length) jobs = jobs.filter(job => input.statuses?.includes(job.status))
      return this.success(jobs.slice(0, input?.limit || 20))
    },
    create: async (input: RecognitionCreateInput): Promise<GatewayResult<RecognitionJob>> => {
      const state = this.database.snapshot()
      if (state.scenarioId === 'recovery_errors') return this.failure('timeout', '模拟识别任务超时，可改用手动记账', true)
      if (state.entitlements.recognitionUsed >= state.entitlements.recognitionLimit) return this.failure('quota_exhausted', '本月识别额度已用完，仍可继续手动记账')
      const lowConfidence = state.scenarioId === 'recognition_review'
      const duplicate = state.scenarioId === 'duplicate_batch'
      const jobId = `job-mock-${state.recognitionJobs.length + 1}`
      const job: RecognitionJob = {
        id: jobId,
        source: input.source || (input.localPath ? 'screenshot' : 'clipboard'),
        kind: 'recognition',
        status: 'queued',
        progress: 0,
        attempt: 0,
        message: '已进入本地模拟识别队列',
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        drafts: [
          { id: `${jobId}-draft-1`, kind: 'expense', merchant: lowConfidence ? '商户待确认' : '永辉超市', category: lowConfidence ? '待分类' : '日用', amountFen: 8630, occurredAt: '2026-07-11T20:06:00+08:00', confidence: lowConfidence ? 0.54 : 0.96, confidenceBps: lowConfidence ? 5400 : 9600, selected: true, version: 1 },
          { id: `${jobId}-draft-2`, kind: 'expense', merchant: '地铁出行', category: '交通', amountFen: 600, occurredAt: '2026-07-11T18:15:00+08:00', confidence: 0.91, confidenceBps: 9100, duplicateOf: duplicate ? 'tx-002' : undefined, selected: !duplicate, version: 1 },
        ],
      }
      this.database.update(next => { next.recognitionJobs.push(job); next.entitlements.recognitionUsed += 1 })
      return this.success(job)
    },
    get: async (jobId: string): Promise<GatewayResult<RecognitionJob>> => {
      const state = this.database.update(next => {
        const job = next.recognitionJobs.find(item => item.id === jobId)
        if (!job || job.status === 'canceled' || job.status === 'failed' || job.status === 'succeeded' || job.status === 'needs_review') return
        const nextStatus: Partial<Record<RecognitionJob['status'], RecognitionJob['status']>> = { queued: 'uploading', uploading: 'processing', processing: 'needs_review' }
        job.status = nextStatus[job.status] ?? job.status
        job.progress = job.status === 'uploading' ? 35 : job.status === 'processing' ? 72 : 100
        job.message = job.status === 'needs_review' ? '识别完成，请确认候选流水' : '正在使用固定场景解析图片'
      })
      const job = state.recognitionJobs.find(item => item.id === jobId)
      return job ? this.success(job) : this.failure('validation', '识别任务不存在')
    },
    cancel: async (jobId: string): Promise<GatewayResult<RecognitionJob>> => {
      const state = this.database.update(next => { const job = next.recognitionJobs.find(item => item.id === jobId); if (job) { job.status = 'canceled'; job.message = '已取消，未写入流水' } })
      const job = state.recognitionJobs.find(item => item.id === jobId)
      return job ? this.success(job) : this.failure('validation', '识别任务不存在')
    },
  }

  transactionDrafts = {
    update: async (jobId: string, draftId: string, patch: TransactionDraftPatch): Promise<GatewayResult<TransactionDraft>> => {
      const current = this.database.snapshot().recognitionJobs.find(job => job.id === jobId)?.drafts.find(item => item.id === draftId)
      if (!current) return this.failure('not_found', '候选流水不存在')
      if (current.version !== patch.version) return this.failure('conflict', '候选流水已被更新，请重新读取')
      const state = this.database.update(next => {
        const draft = next.recognitionJobs.find(job => job.id === jobId)?.drafts.find(item => item.id === draftId)
        if (draft) { Object.assign(draft, patch); draft.version = patch.version + 1 }
      })
      const draft = state.recognitionJobs.find(job => job.id === jobId)?.drafts.find(item => item.id === draftId)
      return draft ? this.success(draft) : this.failure('not_found', '候选流水不存在')
    },
    confirm: async (jobId: string, draftIds: string[]): Promise<GatewayResult<RecognitionConfirmResult>> => {
      const state = this.database.snapshot()
      const job = state.recognitionJobs.find(item => item.id === jobId)
      if (!job) return this.failure('validation', '识别任务不存在')
      const transactions = job.drafts.filter(item => draftIds.includes(item.id)).map(item => ({ id: `tx-${item.id}`, merchant: item.merchant, amountFen: item.amountFen, occurredAt: item.occurredAt || new Date().toISOString(), status: 'confirmed' }))
      const selectedDrafts = job.drafts.filter(item => draftIds.includes(item.id))
      const updated = this.database.update(next => { next.transactions.unshift(...transactions.map((item, index) => ({ ...item, kind: selectedDrafts[index].kind, sourceAccountId: selectedDrafts[index].accountPublicId, destinationAccountId: selectedDrafts[index].destinationAccountPublicId, categoryId: selectedDrafts[index].categoryPublicId, category: '', accountName: '', status: 'confirmed' as const }))); const target = next.recognitionJobs.find(item => item.id === jobId); if (target) { target.status = 'succeeded'; target.message = `已记入 ${transactions.length} 笔流水` } })
      const updatedJob = updated.recognitionJobs.find(item => item.id === jobId)
      return updatedJob ? this.success({ job: updatedJob, transactions }) : this.failure('not_found', '识别任务不存在')
    },
  }

  transactions = {
    list: async (input?: { status?: Transaction['status']; category?: string; cursor?: string }) => {
      let items = this.database.snapshot().transactions
      if (input?.status) items = items.filter(item => item.status === input.status)
      if (input?.category) items = items.filter(item => item.category === input.category)
      const offset = Math.max(0, Number(input?.cursor || 0) || 0)
      const page = items.slice(offset, offset + 50)
      return this.success({ items: page, nextCursor: offset + page.length < items.length ? String(offset + page.length) : undefined })
    },
    trash: async (): Promise<GatewayResult<Transaction[]>> => this.success(Array.from(this.deletedTransactions.values())),
    get: async (id: string): Promise<GatewayResult<Transaction>> => {
      const transaction = this.database.snapshot().transactions.find(item => item.id === id)
      return transaction ? this.success(transaction) : this.failure('validation', '流水不存在')
    },
    save: async (input: Omit<Transaction, 'id'> & { id?: string }): Promise<GatewayResult<Transaction>> => {
      if (!Number.isInteger(input.amountFen) || input.amountFen <= 0) return this.failure('validation', '金额必须是大于 0 的整数分')
      if (this.database.snapshot().scenarioId === 'recovery_errors') return this.failure('conflict', '这笔流水刚被家庭成员修改，请重新核对')
      const transaction: Transaction = { ...input, id: input.id ?? `tx-mock-${this.database.snapshot().transactions.length + 1}`, version: input.version ?? 1 }
      this.database.update(next => { const index = next.transactions.findIndex(item => item.id === transaction.id); if (index >= 0) next.transactions[index] = transaction; else next.transactions.unshift(transaction) })
      return this.success(transaction)
    },
    remove: async (id: string): Promise<GatewayResult<null>> => {
      const transaction = this.database.snapshot().transactions.find(item => item.id === id)
      if (transaction) this.deletedTransactions.set(id, { ...transaction, deletedAt: new Date().toISOString(), version: (transaction.version ?? 1) + 1 })
      this.database.update(next => { next.transactions = next.transactions.filter(item => item.id !== id) })
      return this.success(null)
    },
    restore: async (id: string, version: number): Promise<GatewayResult<Transaction>> => {
      const transaction = this.deletedTransactions.get(id)
      if (!transaction) return this.failure('validation', '回收站中没有这笔流水')
      if (transaction.version !== version) return this.failure('conflict', '这笔流水已被其他操作修改，请重新读取回收站')
      const restored: Transaction = { ...transaction, deletedAt: undefined, version: version + 1 }
      this.database.update(next => { next.transactions.unshift(restored) })
      this.deletedTransactions.delete(id)
      return this.success(restored)
    },
  }

  imports = {
    create: async (input: ImportCreateInput): Promise<GatewayResult<ImportJob>> => {
      if (this.database.snapshot().entitlements.importUsed >= this.database.snapshot().entitlements.importLimit) return this.failure('quota_exhausted', '本月账单导入额度已用完')
      const partial = this.database.snapshot().scenarioId === 'import_partial'
      this.database.update(next => { next.entitlements.importUsed += 1 })
      const now = new Date().toISOString()
      const jobId = `import-mock-${this.database.snapshot().entitlements.importUsed}`
      const stats = { total: partial ? 48 : 48, imported: 0, skipped: partial ? 3 : 0, failed: partial ? 3 : 0 }
      const job: ImportJob = { id: jobId, kind: 'import', status: 'needs_review', progress: 100, attempt: 1, source: input.source, mimeType: 'text/csv', stats, createdAt: now, updatedAt: now }
      const preview: ImportPreview = { job, drafts: [{ id: `${jobId}-draft-1`, kind: 'expense', merchant: input.fileName || '导入流水', amountFen: 4800, occurredAt: now, accountId: input.defaultAccountId, categoryId: input.defaultCategoryId, selected: true, version: 1 }], rowErrors: partial ? [{ row: 5, code: 'invalid_amount', message: '金额无法识别' }] : [], stats }
      this.importJobs.set(jobId, { job, preview })
      return this.success(job)
    },
    get: async (jobId: string): Promise<GatewayResult<ImportJob>> => { const item = this.importJobs.get(jobId); return item ? this.success(item.job) : this.failure('not_found', '导入任务不存在') },
    preview: async (jobId: string): Promise<GatewayResult<ImportPreview>> => { const item = this.importJobs.get(jobId); return item ? this.success(item.preview) : this.failure('not_found', '导入任务不存在') },
    updateMapping: async (jobId: string, _input: ImportMappingInput): Promise<GatewayResult<ImportPreview>> => { const item = this.importJobs.get(jobId); return item ? this.success(item.preview) : this.failure('not_found', '导入任务不存在') },
    confirm: async (jobId: string, draftIds: string[]): Promise<GatewayResult<ImportConfirmResult>> => {
      const item = this.importJobs.get(jobId)
      if (!item) return this.failure('not_found', '导入任务不存在')
      const selected = item.preview.drafts.filter(draft => draft.selected && (!draftIds.length || draftIds.includes(draft.id))).length
      const job: ImportJob = { ...item.job, status: 'completed', stats: { ...item.job.stats, imported: selected }, updatedAt: new Date().toISOString() }
      const preview = { ...item.preview, job }
      this.importJobs.set(jobId, { job, preview })
      return this.success({ job, imported: selected, skipped: item.job.stats.skipped, failed: item.job.stats.failed, transactionIds: [], rowErrors: item.preview.rowErrors })
    },
    cancel: async (jobId: string): Promise<GatewayResult<null>> => {
      if (!this.importJobs.delete(jobId)) return this.failure('not_found', '导入任务不存在')
      return this.success(null)
    },
  }

  budgets = { list: async (): Promise<GatewayResult<Budget[]>> => this.success(this.database.snapshot().budgets), save: async (input: BudgetInput) => { let saved!: Budget; this.database.update(next => { const index = input.id ? next.budgets.findIndex(item => item.id === input.id) : -1; const current = index >= 0 ? next.budgets[index] : undefined; saved = { id: input.id || `budget-local-${next.budgets.length + 1}`, categoryId: input.categoryId, category: input.category, limitFen: input.limitFen, spentFen: current?.spentFen || 0, period: input.period }; if (index >= 0) next.budgets[index] = saved; else next.budgets.push(saved) }); return this.success(saved) } }
  goals = { list: async (): Promise<GatewayResult<Goal[]>> => this.success(this.database.snapshot().goals), save: async (input: GoalInput) => { const saved: Goal = { ...input, id: input.id || `goal-local-${this.database.snapshot().goals.length + 1}` }; this.database.update(next => { const index = next.goals.findIndex(item => item.id === saved.id); if (index >= 0) next.goals[index] = saved; else next.goals.push(saved) }); return this.success(saved) } }

  private report(): WeeklyReport {
    const insufficient = this.database.snapshot().scenarioId === 'fresh'
    return { weekLabel: '7月6日 - 7月12日', status: insufficient ? 'insufficient_data' : 'ready', spentFen: insufficient ? 0 : 583210, changePercent: -12, topCategory: '居住', insight: insufficient ? '至少记录 3 天后，周报才能形成稳定结论。' : '外卖少了 3 次，但周五娱乐支出明显抬高。', action: '下周把娱乐支出控制在 ¥120 以内', categorySummary: insufficient ? [] : [{ name: '居住', amountFen: 420000, percent: 72 }, { name: '餐饮', amountFen: 109620, percent: 19 }, { name: '交通', amountFen: 53590, percent: 9 }] }
  }

  weeklyReports = { current: async () => this.success(this.report()), updateAction: async (action: string) => { const report = this.report(); report.action = action; return this.success(report) } }
  private analyticsSnapshot(title: string): AnalyticsSnapshot { return { title, summary: '收入稳定，固定支出占 39%，本月预计可存 ¥3,268.40。', points: [{ label: '3月', amountFen: 286000 }, { label: '4月', amountFen: 318000 }, { label: '5月', amountFen: 245000 }, { label: '6月', amountFen: 352000 }, { label: '7月', amountFen: 326840 }] } }
  analytics = { monthly: async () => this.success(this.analyticsSnapshot('月度现金流')), yearly: async () => this.success(this.analyticsSnapshot('年度收支')), byCategory: async () => this.success(this.analyticsSnapshot('分类趋势')) }
  accounts = {
    list: async (): Promise<GatewayResult<Account[]>> => this.success(this.database.snapshot().accounts),
    save: async (input: Account) => { const saved = { ...input, id: input.id || `account-mock-${this.database.snapshot().accounts.length + 1}`, typeEditable: input.typeEditable ?? true }; this.database.update(next => { const index = next.accounts.findIndex(item => item.id === saved.id); if (index >= 0) next.accounts[index] = saved; else next.accounts.push(saved) }); return this.success(saved) },
    update: async (accountId: string, input: AccountPatch): Promise<GatewayResult<Account>> => {
      const account = this.database.snapshot().accounts.find(item => item.id === accountId)
      if (!account) return this.failure('not_found', '账户不存在')
      if (input.type && input.type !== account.type && account.typeEditable === false) return this.failure('conflict', '该账户已有流水或关联规则，不能修改类型')
      const updated = { ...account, ...input }
      this.database.update(next => { const index = next.accounts.findIndex(item => item.id === accountId); if (index >= 0) next.accounts[index] = updated })
      return this.success(updated)
    },
    updateRules: async (accountId: string, input: { includeInNetWorth: boolean }): Promise<GatewayResult<Account>> => {
      const account = this.database.snapshot().accounts.find(item => item.id === accountId)
      if (!account) return this.failure('not_found', '账户不存在')
      const state = this.database.update(next => { const target = next.accounts.find(item => item.id === accountId); if (target) target.includeInNetWorth = input.includeInNetWorth })
      return this.success(state.accounts.find(item => item.id === accountId) as Account)
    },
  }
  creditCards = { statements: async (): Promise<GatewayResult<CreditCardStatement[]>> => this.success(this.database.snapshot().statements) }
  statements = { get: async (id: string): Promise<GatewayResult<CreditCardStatement>> => { const statement = this.database.snapshot().statements.find(item => item.id === id); return statement ? this.success(statement) : this.failure('validation', '账单不存在') } }
  repayments = { record: async (statementId: string, amountFen: number): Promise<GatewayResult<CreditCardStatement>> => { if (amountFen <= 0) return this.failure('validation', '还款金额必须大于 0'); const state = this.database.update(next => { const statement = next.statements.find(item => item.id === statementId); if (statement) { statement.paidFen = Math.min(statement.totalFen, statement.paidFen + amountFen); statement.status = statement.paidFen >= statement.totalFen ? 'paid' : 'partial' } }); const statement = state.statements.find(item => item.id === statementId); return statement ? this.success(statement) : this.failure('validation', '账单不存在') } }
  liabilities = {
    list: async (): Promise<GatewayResult<Liability[]>> => this.success(this.database.snapshot().liabilities),
    create: async (input: LiabilityInput): Promise<GatewayResult<Liability>> => {
      if (!input.name.trim() || input.balanceFen < 0 || input.monthlyPaymentFen < 0 || !input.nextDueAt) return this.failure('validation', '请填写完整的贷款信息')
      const liability: Liability = { ...input, name: input.name.trim(), id: `loan-mock-${this.database.snapshot().liabilities.length + 1}` }
      this.database.update(next => { next.liabilities.push(liability) })
      return this.success(liability)
    },
    update: async (liabilityId: string, input: LiabilityPatch): Promise<GatewayResult<Liability>> => {
      const current = this.database.snapshot().liabilities.find(item => item.id === liabilityId)
      if (!current) return this.failure('not_found', '贷款不存在')
      const updated = { ...current, ...input, name: input.name?.trim() || current.name }
      this.database.update(next => { const index = next.liabilities.findIndex(item => item.id === liabilityId); if (index >= 0) next.liabilities[index] = updated })
      return this.success(updated)
    },
    remove: async (liabilityId: string): Promise<GatewayResult<null>> => {
      if (!this.database.snapshot().liabilities.some(item => item.id === liabilityId)) return this.failure('not_found', '贷款不存在')
      this.database.update(next => { next.liabilities = next.liabilities.filter(item => item.id !== liabilityId) })
      return this.success(null)
    },
  }
  entitlements = { get: async () => this.success(this.database.snapshot().entitlements) }
  usage = { get: async () => { const { recognitionUsed, recognitionLimit, importUsed, importLimit } = this.database.snapshot().entitlements; return this.success({ recognitionUsed, recognitionLimit, importUsed, importLimit }) } }
  orders = {
    create: async (product: Order['product']): Promise<GatewayResult<Order>> => { const order: Order = { id: `order-mock-${this.database.snapshot().orders.length + 1}`, product, amountFen: product === 'pro_30d' ? 900 : 6800, status: 'created', createdAt: '2026-07-11T20:30:00+08:00' }; this.database.update(next => { next.orders.unshift(order) }); return this.success(order) },
    list: async (): Promise<GatewayResult<Order[]>> => this.success(this.database.snapshot().orders),
  }
  resolveMockOrder = async (orderId: string, outcome: Order['status']): Promise<GatewayResult<Order>> => { const state = this.database.update(next => { const order = next.orders.find(item => item.id === orderId); if (order) order.status = outcome; if (outcome === 'paid') next.entitlements = { plan: 'pro', recognitionUsed: next.entitlements.recognitionUsed, recognitionLimit: 200, importUsed: next.entitlements.importUsed, importLimit: 10, expiresAt: '2027-07-11T23:59:59+08:00' } }); const order = state.orders.find(item => item.id === orderId); return order ? this.success(order) : this.failure('validation', '订单不存在') }
  refundRequests = { create: async (orderId: string, reason: string): Promise<GatewayResult<RefundRequest>> => { const refund: RefundRequest = { id: `refund-mock-${this.database.snapshot().refunds.length + 1}`, orderId, reason, status: 'submitted' }; this.database.update(next => { next.refunds.unshift(refund) }); return this.success(refund) }, list: async (): Promise<GatewayResult<RefundRequest[]>> => this.success(this.database.snapshot().refunds) }
  notificationPreferences = {
    get: async (): Promise<GatewayResult<NotificationPreferences>> => this.success({ weeklyReportReminder: this.database.snapshot().preferences.weeklyReportReminder, cardDueReminder: this.database.snapshot().preferences.cardDueReminder, templates: {} }),
    update: async (changes: Partial<Pick<NotificationPreferences, 'weeklyReportReminder' | 'cardDueReminder'>>) => { const state = this.database.update(next => { next.preferences = { ...next.preferences, ...changes } }); return this.success({ weeklyReportReminder: state.preferences.weeklyReportReminder, cardDueReminder: state.preferences.cardDueReminder, templates: {} }) },
    authorize: async (_decisions: Record<string, string>, _code?: string) => this.notificationPreferences.get(),
  }
  privacyPreferences = { get: async (): Promise<GatewayResult<PrivacyPreferences>> => { const preferences = this.database.snapshot().preferences; return this.success({ originalImageRetention: preferences.originalImageRetention, analyticsConsent: preferences.analyticsConsent }) }, update: async (changes: Partial<PrivacyPreferences>): Promise<GatewayResult<PrivacyPreferences>> => { const state = this.database.update(next => { next.preferences = { ...next.preferences, ...changes } }); return this.success({ originalImageRetention: state.preferences.originalImageRetention, analyticsConsent: state.preferences.analyticsConsent }) } }
  dataExport = {
    create: async (input: { scope: DataExportScope; bookId?: string }): Promise<GatewayResult<DataExportCreateResult>> => {
      if (this.database.snapshot().scenarioId === 'recovery_errors') return this.failure('unknown', '导出任务状态未知，请稍后重试', true)
      const exportId = `export-mock-${this.exportTasks.size + 1}`
      const expiresAt = '2026-08-06T00:00:00Z'
      this.exportTasks.set(exportId, { exportId, scope: input.scope, status: 'preparing', expiresAt })
      return this.success({ exportId, status: 'preparing', expiresAt })
    },
    get: async (exportId: string): Promise<GatewayResult<DataExportTask>> => {
      const task = this.exportTasks.get(exportId)
      if (!task) return this.failure('not_found', '导出任务不存在')
      const ready: DataExportTask = { ...task, status: 'ready', readyAt: '2026-08-05T00:00:00Z' }
      this.exportTasks.set(exportId, ready)
      return this.success(ready)
    },
    requestDownloadToken: async (exportId: string): Promise<GatewayResult<{ token: string }>> => {
      const task = this.exportTasks.get(exportId)
      if (!task || task.status !== 'ready') return this.failure('conflict', '导出尚未就绪')
      const token = `mock-download-token-${exportId}`
      this.exportTokens.set(exportId, token)
      return this.success({ token })
    },
    download: async (exportId: string, token: string): Promise<GatewayResult<DataExportDownload>> => {
      if (this.exportTokens.get(exportId) !== token) return this.failure('forbidden', '下载令牌无效')
      this.exportTokens.delete(exportId)
      return this.success({ tempFilePath: `/tmp/${exportId}.zip` })
    },
  }
  dev = {
    listScenarios: async () => this.success(MOCK_SCENARIOS.map(({ id, name, description }) => ({ id, name, description }))),
    activateScenario: async (id: string) => { this.database.activateScenario(id); return this.success({ id }) },
    reset: async () => { const state = this.database.reset(); return this.success({ id: state.scenarioId }) },
    clear: async () => { this.database.clear(); return this.success(null) },
  }
}
