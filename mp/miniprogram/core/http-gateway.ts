import type { FinanceGateway, GatewayErrorCode, GatewayResult } from './gateway'
import type { Baseline, RepaymentInput, TransactionQuery, Account, AccountPatch, AnalyticsSnapshot, Book, Budget, BudgetInput, CalendarView, Capabilities, Category, CategoryRule, CategoryRuleInput, CreditCardStatement, DataExportCreateResult, DataExportDownload, DataExportScope, DataExportTask, Entitlements, Goal, GoalInput, HomeSnapshot, ImportConfirmResult, ImportCreateInput, ImportJob, ImportMappingInput, ImportPreview, Invitation, Liability, LiabilityInput, LiabilityPatch, Member, NotificationPreferences, OnboardingInput, OnboardingResult, Order, PrivacyPreferences, RecognitionConfirmResult, RecognitionCreateInput, RecognitionJob, RecognitionJobSummary, RecurringOccurrence, RecurringRule, RecurringRuleInput, RefundRequest, Session, TimelineView, Transaction, TransactionDraft, TransactionDraftPatch, TransactionPage, WeeklyReport } from './types'

interface Envelope<T> { success: boolean; code: number; data?: T; message: string; errorCode?: string; retryable?: boolean; traceId?: string }
interface AuthSession extends Session { accessToken?: string; refreshToken?: string; refreshFamilyId?: string }
type RefreshState = 'refreshed' | 'invalid' | 'retryable_failure'
interface RefreshResult { state: RefreshState; message?: string; requestId?: string }
type RecognitionPayload = Omit<RecognitionJob, 'message'>
interface RecognitionConfirmPayload { job: RecognitionPayload; transactions: RecognitionConfirmResult['transactions'] }

const TOKEN_KEY = 'mingzhang.http.tokens.v1'
const unavailable = async <T>(message: string): Promise<GatewayResult<T>> => ({ ok: false, code: 'feature_unavailable', message, retryable: false, requestId: 'client-feature-unavailable' })

export class HttpFinanceGateway implements FinanceGateway {
  private readonly baseURL: string
  private readonly tokenKey: string
  private currentBookId = ''
  private selectionVersion = 0
  private idempotencySequence = 0
  private onboardingKey = ''
  private onboardingPayloadHash = ''
  private refreshInFlight?: Promise<RefreshResult>
  private authExpiredHandler: () => void = () => {}
  private authExpiredNotified = false
  private tokens: { accessToken: string; refreshToken: string; refreshFamilyId: string } = { accessToken: '', refreshToken: '', refreshFamilyId: '' }

  constructor(baseURL: string) {
    this.baseURL = baseURL.replace(/\/+$/, '')
    this.tokenKey = `${TOKEN_KEY}.${encodeURIComponent(this.baseURL)}`
    const saved = wx.getStorageSync(this.tokenKey) as Partial<typeof this.tokens> | undefined
    if (saved) this.tokens = { ...this.tokens, ...saved }
  }

  setAuthExpiredHandler(handler: () => void): void { this.authExpiredHandler = handler }

  private sourceSelection = false
  capabilities = {
    get: async (): Promise<GatewayResult<Capabilities>> => {
      const result = await this.request<Capabilities & { paymentSourceSelection?: boolean; repaymentReversal?: boolean }>('GET', '/api/v1/capabilities')
      this.sourceSelection = result.ok && result.data.paymentSourceSelection === true
      if (result.ok) result.data.repayment = { sourceSelection: this.sourceSelection, reversible: result.data.repaymentReversal === true }
      return result
    },
  }

  private request<T>(method: WechatMiniprogram.RequestOption['method'], path: string, data?: WechatMiniprogram.IAnyObject, idempotencyKey?: string, retryAuthentication = true): Promise<GatewayResult<T>> {
    return new Promise(resolve => {
      wx.request<Envelope<T>>({
        url: `${this.baseURL.replace(/\/$/, '')}${path}`,
        method,
        data,
        timeout: 15000,
        header: {
          ...(this.tokens.accessToken ? { Authorization: `Bearer ${this.tokens.accessToken}` } : {}),
          ...(idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : {}),
          'Content-Type': 'application/json',
        },
        success: response => {
          const body = response.data ?? { success: false, code: response.statusCode, message: '服务返回无效响应' }
          const requestId = body.traceId || response.header['X-Trace-Id'] as string || response.header['x-trace-id'] as string || 'http-unknown'
          if (response.statusCode >= 200 && response.statusCode < 300 && body.success) { resolve({ ok: true, data: body.data as T, requestId }); return }
          const serverCode = body.errorCode === 'internal' ? 'unknown' : body.errorCode
          if (response.statusCode === 401 && retryAuthentication && this.tokens.refreshToken) {
            void this.refreshAccessToken().then(refresh => {
              if (refresh.state === 'refreshed') void this.request<T>(method, path, data, idempotencyKey, false).then(resolve)
              else if (refresh.state === 'invalid') resolve({ ok: false, code: 'unauthorized', message: body.message || '登录已失效', requestId: refresh.requestId || requestId, retryable: false })
              else resolve({ ok: false, code: 'offline', message: refresh.message || '网络暂时不可用，请稍后重试', requestId: refresh.requestId || requestId, retryable: true })
            })
            return
          }
          resolve({ ok: false, code: (serverCode || 'unknown') as GatewayErrorCode, message: body.message || '请求失败', requestId, retryable: Boolean(body.retryable) })
        },
        fail: error => {
          const timeout = /timeout/i.test(error.errMsg)
          resolve({ ok: false, code: timeout ? 'timeout' : 'offline', message: timeout ? '请求超时，请稍后重试' : '网络不可用，请检查连接', requestId: 'transport-error', retryable: true })
        },
      })
    })
  }

  private refreshAccessToken(): Promise<RefreshResult> {
    if (this.refreshInFlight) return this.refreshInFlight
    const refresh = new Promise<RefreshResult>(resolve => {
      wx.request<Envelope<AuthSession>>({
        url: `${this.baseURL.replace(/\/$/, '')}/api/v1/session/refresh`,
        method: 'POST',
        data: { refreshToken: this.tokens.refreshToken },
        timeout: 15000,
        header: { 'Content-Type': 'application/json' },
        success: response => {
          if (response.statusCode >= 200 && response.statusCode < 300 && response.data.success && response.data.data?.accessToken) {
            this.tokens = { accessToken: response.data.data.accessToken, refreshToken: response.data.data.refreshToken || '', refreshFamilyId: response.data.data.refreshFamilyId || '' }
            wx.setStorageSync(this.tokenKey, this.tokens)
            this.authExpiredNotified = false
            resolve({ state: 'refreshed' })
          } else if (response.statusCode === 401 || response.statusCode === 403) {
            this.clearTokens()
            this.notifyAuthExpired()
            resolve({ state: 'invalid', message: response.data.message, requestId: response.data.traceId })
          } else {
            resolve({ state: 'retryable_failure', message: response.data.message || '刷新登录状态失败', requestId: response.data.traceId })
          }
        },
        fail: error => resolve({ state: 'retryable_failure', message: /timeout/i.test(error.errMsg) ? '刷新登录状态超时' : '网络暂时不可用' }),
      })
    })
    this.refreshInFlight = refresh.finally(() => { this.refreshInFlight = undefined })
    return this.refreshInFlight
  }

  private notifyAuthExpired(): void {
    if (this.authExpiredNotified) return
    this.authExpiredNotified = true
    this.authExpiredHandler()
  }

  private clearTokens(): void { this.tokens = { accessToken: '', refreshToken: '', refreshFamilyId: '' }; wx.removeStorageSync(this.tokenKey) }

  private downloadBinary(exportId: string, token: string, retryAuthentication = true): Promise<GatewayResult<DataExportDownload>> {
    return new Promise(resolve => {
      wx.downloadFile({
        url: `${this.baseURL.replace(/\/$/, '')}/api/v1/profile/data-exports/${encodeURIComponent(exportId)}/download?token=${encodeURIComponent(token)}`,
        header: { ...(this.tokens.accessToken ? { Authorization: `Bearer ${this.tokens.accessToken}` } : {}) },
        timeout: 30000,
        success: response => {
          if (response.statusCode >= 200 && response.statusCode < 300 && (response.tempFilePath || response.filePath)) { resolve({ ok: true, data: { tempFilePath: response.tempFilePath || response.filePath }, requestId: 'download-complete' }); return }
          if (response.statusCode === 401 && retryAuthentication && this.tokens.refreshToken) {
            void this.refreshAccessToken().then(refresh => {
              if (refresh.state === 'refreshed') void this.downloadBinary(exportId, token, false).then(resolve)
              else if (refresh.state === 'invalid') resolve({ ok: false, code: 'unauthorized', message: '登录已失效，请重新登录', requestId: refresh.requestId || 'download-unauthorized', retryable: false })
              else resolve({ ok: false, code: 'offline', message: refresh.message || '网络暂时不可用，请稍后重试', requestId: refresh.requestId || 'download-refresh-failed', retryable: true })
            })
            return
          }
          const code: GatewayErrorCode = response.statusCode === 403 ? 'forbidden' : response.statusCode === 404 ? 'not_found' : response.statusCode === 409 ? 'conflict' : response.statusCode === 401 ? 'unauthorized' : 'unknown'
          resolve({ ok: false, code, message: code === 'forbidden' ? '没有权限下载这份导出' : code === 'conflict' ? '导出尚未就绪或下载令牌已使用' : '导出下载失败，请稍后重试', requestId: `download-${response.statusCode}`, retryable: response.statusCode >= 500 })
        },
        fail: error => resolve({ ok: false, code: /timeout/i.test(error.errMsg) ? 'timeout' : 'offline', message: /timeout/i.test(error.errMsg) ? '导出下载超时，请稍后重试' : '网络不可用，请检查连接', requestId: 'download-transport-error', retryable: true }),
      })
    })
  }

  private upload<T>(path: string, filePath: string, formData: WechatMiniprogram.IAnyObject = {}, retryAuthentication = true): Promise<GatewayResult<T>> {
    return new Promise(resolve => {
      wx.uploadFile({
        url: `${this.baseURL.replace(/\/$/, '')}${path}`,
        filePath,
        name: 'file',
        formData,
        timeout: 30000,
        header: { ...(this.tokens.accessToken ? { Authorization: `Bearer ${this.tokens.accessToken}` } : {}) },
        success: response => {
          let body: Envelope<T>
          try { body = JSON.parse(response.data) as Envelope<T> } catch (_error) { resolve({ ok: false, code: 'unknown', message: '服务返回无效响应', requestId: 'upload-invalid-response', retryable: false }); return }
          const requestId = body.traceId || 'upload-http'
          if (response.statusCode >= 200 && response.statusCode < 300 && body.success) { resolve({ ok: true, data: body.data as T, requestId }); return }
          const serverCode = body.errorCode === 'internal' ? 'unknown' : body.errorCode
          if (response.statusCode === 401 && retryAuthentication && this.tokens.refreshToken) {
            void this.refreshAccessToken().then(refresh => {
              if (refresh.state === 'refreshed') void this.upload<T>(path, filePath, formData, false).then(resolve)
              else if (refresh.state === 'invalid') resolve({ ok: false, code: 'unauthorized', message: body.message || '登录已失效', requestId: refresh.requestId || requestId, retryable: false })
              else resolve({ ok: false, code: 'offline', message: refresh.message || '网络暂时不可用，请稍后重试', requestId: refresh.requestId || requestId, retryable: true })
            })
            return
          }
          resolve({ ok: false, code: (serverCode || 'unknown') as GatewayErrorCode, message: body.message || '请求失败', requestId, retryable: Boolean(body.retryable) })
        },
        fail: error => {
          const timeout = /timeout/i.test(error.errMsg)
          resolve({ ok: false, code: timeout ? 'timeout' : 'offline', message: timeout ? '上传超时，请稍后重试' : '网络不可用，请检查连接', requestId: 'upload-transport-error', retryable: true })
        },
      })
    })
  }

  private recognitionJob(payload: RecognitionPayload): RecognitionJob {
    const status = payload.status
    const message = payload.errorMessage || (status === 'needs_review' ? '识别完成，请确认候选流水' : status === 'completed' || status === 'succeeded' ? '识别任务已完成' : status === 'failed' ? '识别失败，请改用手动记账' : status === 'cancelled' || status === 'canceled' ? '已取消，未写入流水' : status === 'queued' ? '已进入识别队列' : '正在整理凭证')
    return { ...payload, drafts: payload.drafts || [], message }
  }

  private recognitionJobSummary(payload: Omit<RecognitionJobSummary, 'message'>): RecognitionJobSummary {
    const status = payload.status
    const message = payload.errorMessage || (status === 'needs_review' ? '识别完成，请确认候选流水' : status === 'completed' || status === 'succeeded' ? '识别任务已完成' : status === 'failed' ? '识别失败，请改用手动记账' : status === 'cancelled' || status === 'canceled' ? '已取消，未写入流水' : status === 'queued' ? '已进入识别队列' : '正在整理凭证')
    return { ...payload, message }
  }

  private bookPath(path: string): string { return `/api/v1/books/${this.currentBookId}${path}` }
  private requireBook<T>(): GatewayResult<T> | null { return this.currentBookId ? null : { ok: false, code: 'validation', message: '请先选择账本', requestId: 'client-book-required', retryable: false } }

  session = {
    get: async (): Promise<GatewayResult<Session>> => {
      if (!this.tokens.accessToken && !this.tokens.refreshToken) return { ok: false, code: 'unauthorized', message: '请先登录', requestId: 'guest', retryable: false }
      return this.request<Session>('GET', '/api/v1/session')
    },
    loginWithWechatCode: async (code: string, displayName?: string, privacyConsent?: { accepted: boolean; policyVersion: string }): Promise<GatewayResult<Session>> => {
      const result = await this.request<AuthSession>('POST', '/api/v1/session/wechat', { code, displayName, privacyConsent }, undefined, false)
      if (!result.ok) return result
      this.currentBookId = ''
      this.selectionVersion++
      this.tokens = { accessToken: result.data.accessToken || '', refreshToken: result.data.refreshToken || '', refreshFamilyId: result.data.refreshFamilyId || '' }
      wx.setStorageSync(this.tokenKey, this.tokens)
      return { ...result, data: { accountId: result.data.accountId, displayName: result.data.displayName, status: result.data.status, privacyConsentRequired: result.data.privacyConsentRequired, privacyPolicyVersion: result.data.privacyPolicyVersion } }
    },
  }
  profile = { update: (input: { displayName: string }) => this.request<Session>('PUT', '/api/v1/profile', input), updatePrivacyConsent: (input: { accepted: boolean; policyVersion: string }) => this.request<Session>('PUT', '/api/v1/profile/privacy-consent', input) }
  baselines = {
    get: async () => this.requireBook<Baseline>() || this.request<Baseline>('GET', this.bookPath('/baselines')),
    save: async (input: Baseline) => this.requireBook<Baseline>() || this.request<Baseline>('PUT', this.bookPath('/baselines'), { ...input }),
  }
  onboarding = {
    complete: async (input: OnboardingInput): Promise<GatewayResult<OnboardingResult>> => {
      const payloadHash = JSON.stringify(input)
      if (!this.onboardingKey || this.onboardingPayloadHash !== payloadHash) {
        this.idempotencySequence += 1
        this.onboardingKey = `onboarding-${Date.now()}-${this.idempotencySequence}`
        this.onboardingPayloadHash = payloadHash
      }
      const result = await this.request<OnboardingResult>('PUT', '/api/v1/onboarding/complete', input, this.onboardingKey)
      if (result.ok) { this.onboardingKey = ''; this.onboardingPayloadHash = '' }
      return result
    },
  }
  books = {
    list: async (): Promise<GatewayResult<Book[]>> => { const result = await this.request<Book[]>('GET', '/api/v1/books'); if (result.ok && !this.currentBookId) this.currentBookId = result.data[0]?.id || ''; return result },
    switchBook: async (bookId: string): Promise<GatewayResult<Book>> => {
      const selection = ++this.selectionVersion
      const result = await this.request<Book>('GET', '/api/v1/books/' + encodeURIComponent(bookId))
      if (result.ok && (selection !== this.selectionVersion || result.data.id !== bookId)) {
        return { ok: false, code: 'conflict', message: '账本已切换', requestId: result.requestId, retryable: false }
      }
      if (result.ok) this.currentBookId = bookId
      return result
    },
    create: async (input: { name: string; kind: Book['kind'] }): Promise<GatewayResult<Book>> => this.request<Book>('POST', '/api/v1/books', input),
  }
  members = {
    list: (bookId: string) => this.request<Member[]>('GET', `/api/v1/books/${bookId}/members`),
    updateRole: async (memberId: string, role: Member['role']): Promise<GatewayResult<Member>> => { const result = await this.request<null>('PUT', this.bookPath(`/members/${memberId}`), { role }); if (!result.ok) return result as GatewayResult<Member>; const members = await this.members.list(this.currentBookId); if (!members.ok) return members as GatewayResult<Member>; const member = members.data.find(item => item.id === memberId); return member ? { ...members, data: member } : { ok: false, code: 'not_found', message: '成员不存在', requestId: result.requestId, retryable: false } },
    remove: async (memberId: string): Promise<GatewayResult<null>> => this.request<null>('DELETE', this.bookPath(`/members/${memberId}`)),
    transferOwnership: async (memberId: string): Promise<GatewayResult<Member>> => { const result = await this.request<null>('POST', this.bookPath('/ownership-transfer'), { memberId }); if (!result.ok) return result as GatewayResult<Member>; const members = await this.members.list(this.currentBookId); if (!members.ok) return members as GatewayResult<Member>; const member = members.data.find(item => item.id === memberId); return member ? { ...members, data: member } : { ok: false, code: 'not_found', message: '成员不存在', requestId: result.requestId, retryable: false } },
    leave: (bookId: string) => this.request<null>('POST', `/api/v1/books/${bookId}/leave`, {}),
  }
  invitations = {
    create: async (bookId: string, role: 'editor' | 'viewer' = 'editor'): Promise<GatewayResult<Invitation>> => { const result = await this.request<{ id: string; bookId: string; role: Invitation['role']; token: string; expiresAt: string; sharePath: string }>('POST', `/api/v1/books/${bookId}/invitations`, { role }); return result.ok ? { ...result, data: { id: result.data.id, bookId: result.data.bookId, role: result.data.role, token: result.data.token, code: result.data.token, status: 'active', expiresAt: result.data.expiresAt, sharePath: result.data.sharePath } } : result },
    preview: (token: string) => this.request<{ bookId: string; bookName: string; role: Member['role']; expiresAt: string }>('POST', '/api/v1/invitations/preview', { token }),
    accept: (token: string) => this.request<Book>('POST', '/api/v1/invitations/accept', { token }),
  }
  homeSnapshot = { get: (bookId: string) => this.request<HomeSnapshot>('GET', `/api/v1/books/${bookId}/home`) }
  safeToSpend = { recalculate: (bookId: string) => this.request<HomeSnapshot['safeToSpend']>('POST', `/api/v1/books/${bookId}/safe-to-spend/recalculate`, {}) }
  tasks = { dismiss: async (taskId: string) => { const missing = this.requireBook<null>(); return missing || this.request<null>('DELETE', this.bookPath(`/tasks/${taskId}`)) } }
  categories = {
    list: async (): Promise<GatewayResult<Category[]>> => { const missing = this.requireBook<Category[]>(); return missing || this.request<Category[]>('GET', this.bookPath('/categories')) },
    create: async (input: { name: string; kind: string }): Promise<GatewayResult<Category>> => { const missing = this.requireBook<Category>(); return missing || this.request<Category>('POST', this.bookPath('/categories'), input) },
  }
  categoryRules = {
    list: async (): Promise<GatewayResult<CategoryRule[]>> => { const missing = this.requireBook<CategoryRule[]>(); return missing || this.request<CategoryRule[]>('GET', this.bookPath('/category-rules')) },
    get: async (ruleId: string): Promise<GatewayResult<CategoryRule>> => { const missing = this.requireBook<CategoryRule>(); return missing || this.request<CategoryRule>('GET', this.bookPath(`/category-rules/${ruleId}`)) },
    create: async (input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>> => { const missing = this.requireBook<CategoryRule>(); return missing || this.request<CategoryRule>('POST', this.bookPath('/category-rules'), input) },
    update: async (ruleId: string, input: CategoryRuleInput): Promise<GatewayResult<CategoryRule>> => { const missing = this.requireBook<CategoryRule>(); return missing || this.request<CategoryRule>('PUT', this.bookPath(`/category-rules/${ruleId}`), input) },
    remove: async (ruleId: string): Promise<GatewayResult<null>> => { const missing = this.requireBook<null>(); return missing || this.request<null>('DELETE', this.bookPath(`/category-rules/${ruleId}`)) },
  }
  recurringRules = {
    list: async (): Promise<GatewayResult<RecurringRule[]>> => { const missing = this.requireBook<RecurringRule[]>(); return missing || this.request<RecurringRule[]>('GET', this.bookPath('/recurring-rules')) },
    get: async (ruleId: string): Promise<GatewayResult<RecurringRule>> => { const missing = this.requireBook<RecurringRule>(); return missing || this.request<RecurringRule>('GET', this.bookPath(`/recurring-rules/${ruleId}`)) },
    create: async (input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>> => { const missing = this.requireBook<RecurringRule>(); return missing || this.request<RecurringRule>('POST', this.bookPath('/recurring-rules'), input) },
    update: async (ruleId: string, input: RecurringRuleInput): Promise<GatewayResult<RecurringRule>> => { const missing = this.requireBook<RecurringRule>(); return missing || this.request<RecurringRule>('PUT', this.bookPath(`/recurring-rules/${ruleId}`), input) },
    remove: async (ruleId: string): Promise<GatewayResult<null>> => { const missing = this.requireBook<null>(); return missing || this.request<null>('DELETE', this.bookPath(`/recurring-rules/${ruleId}`)) },
  }
  recurringOccurrences = {
    list: async (status = ''): Promise<GatewayResult<RecurringOccurrence[]>> => { const missing = this.requireBook<RecurringOccurrence[]>(); return missing || this.request<RecurringOccurrence[]>('GET', this.bookPath(`/recurring-occurrences${status ? `?status=${encodeURIComponent(status)}` : ''}`)) },
    get: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => { const missing = this.requireBook<RecurringOccurrence>(); return missing || this.request<RecurringOccurrence>('GET', this.bookPath(`/recurring-occurrences/${occurrenceId}`)) },
    confirm: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => { const missing = this.requireBook<RecurringOccurrence>(); return missing || this.request<RecurringOccurrence>('POST', this.bookPath(`/recurring-occurrences/${occurrenceId}/confirm`), {}) },
    skip: async (occurrenceId: string): Promise<GatewayResult<RecurringOccurrence>> => { const missing = this.requireBook<RecurringOccurrence>(); return missing || this.request<RecurringOccurrence>('POST', this.bookPath(`/recurring-occurrences/${occurrenceId}/skip`), {}) },
  }
  calendar = { list: async (month: string): Promise<GatewayResult<CalendarView>> => { const missing = this.requireBook<CalendarView>(); return missing || this.request<CalendarView>('GET', this.bookPath(`/calendar?month=${encodeURIComponent(month)}`)) } }
  timeline = { list: async (input: { from: string; to: string; types?: string[] }): Promise<GatewayResult<TimelineView>> => { const missing = this.requireBook<TimelineView>(); if (missing) return missing; const params = [`from=${encodeURIComponent(input.from)}`, `to=${encodeURIComponent(input.to)}`, ...(input.types || []).map(type => `types=${encodeURIComponent(type)}`)]; return this.request<TimelineView>('GET', this.bookPath(`/timeline?${params.join('&')}`)) } }
  recognitionJobs = {
    list: async (input?: { statuses?: RecognitionJobSummary['status'][]; limit?: number }): Promise<GatewayResult<RecognitionJobSummary[]>> => {
      const missing = this.requireBook<RecognitionJobSummary[]>(); if (missing) return missing
      const query = [input?.statuses?.length ? `statuses=${encodeURIComponent(input.statuses.join(','))}` : '', input?.limit ? `limit=${encodeURIComponent(String(input.limit))}` : ''].filter(Boolean).join('&')
      const result = await this.request<Array<Omit<RecognitionJobSummary, 'message'>>>('GET', this.bookPath(`/recognition/jobs${query ? `?${query}` : ''}`))
      return result.ok ? { ...result, data: result.data.map(item => this.recognitionJobSummary(item)) } : result
    },
    create: async (input: RecognitionCreateInput): Promise<GatewayResult<RecognitionJob>> => {
      const missing = this.requireBook<RecognitionJob>(); if (missing) return missing
      const path = this.bookPath('/recognition/jobs')
      if (input.localPath) {
        const result = await this.upload<RecognitionPayload>(path, input.localPath, { source: input.source || 'screenshot' })
        return result.ok ? { ...result, data: this.recognitionJob(result.data) } : result
      }
      const payload = input.clipboardText !== undefined ? { clipboardText: input.clipboardText, source: input.source || 'clipboard' } : { text: input.text || '', source: input.source || 'clipboard' }
      const result = await this.request<RecognitionPayload>('POST', path, payload)
      return result.ok ? { ...result, data: this.recognitionJob(result.data) } : result
    },
    get: async (jobId: string): Promise<GatewayResult<RecognitionJob>> => {
      const missing = this.requireBook<RecognitionJob>(); if (missing) return missing
      const result = await this.request<RecognitionPayload>('GET', this.bookPath(`/recognition/jobs/${encodeURIComponent(jobId)}`))
      return result.ok ? { ...result, data: this.recognitionJob(result.data) } : result
    },
    cancel: async (jobId: string): Promise<GatewayResult<RecognitionJob>> => {
      const missing = this.requireBook<RecognitionJob>(); if (missing) return missing
      const result = await this.request<RecognitionPayload>('POST', this.bookPath(`/recognition/jobs/${encodeURIComponent(jobId)}/cancel`), {})
      return result.ok ? { ...result, data: this.recognitionJob(result.data) } : result
    },
  }
  transactionDrafts = {
    update: async (jobId: string, draftId: string, patch: TransactionDraftPatch): Promise<GatewayResult<TransactionDraft>> => {
      const missing = this.requireBook<TransactionDraft>(); if (missing) return missing
      return this.request<TransactionDraft>('PUT', this.bookPath(`/recognition/jobs/${encodeURIComponent(jobId)}/drafts/${encodeURIComponent(draftId)}`), patch)
    },
    confirm: async (jobId: string, draftIds: string[]): Promise<GatewayResult<RecognitionConfirmResult>> => {
      const missing = this.requireBook<RecognitionConfirmResult>(); if (missing) return missing
      const result = await this.request<RecognitionConfirmPayload>('POST', this.bookPath(`/recognition/jobs/${encodeURIComponent(jobId)}/confirm`), { draftIds })
      return result.ok ? { ...result, data: { job: this.recognitionJob(result.data.job), transactions: result.data.transactions } } : result
    },
  }
  transactions = {
    list: async (input: TransactionQuery = {}): Promise<GatewayResult<TransactionPage>> => {
      const missing = this.requireBook<TransactionPage>()
      if (missing) return missing
      const query = Object.entries(input).filter(([, value]) => value).map(([key, value]) => key+'='+encodeURIComponent(value)).join('&')
      return this.request<TransactionPage>('GET', this.bookPath('/transactions'+(query ? '?'+query : '')))
    },
    trash: async (): Promise<GatewayResult<Transaction[]>> => { const missing = this.requireBook<Transaction[]>(); return missing || this.request<Transaction[]>('GET', this.bookPath('/transactions/trash')) },
    get: (id: string) => this.request<Transaction>('GET', this.bookPath(`/transactions/${id}`)),
    save: async (input: Omit<Transaction, 'id'> & { id?: string }, idempotencyKey?: string): Promise<GatewayResult<Transaction>> => {
      const missing = this.requireBook<Transaction>(); if (missing) return missing
      const bookId = this.currentBookId
      const accounts = await this.accounts.list(); if (!accounts.ok) return accounts as GatewayResult<Transaction>
      const categories = await this.request<Array<{ id: string; name: string; kind: string }>>('GET', this.bookPath('/categories')); if (!categories.ok) return categories as GatewayResult<Transaction>
      if (this.currentBookId !== bookId) return { ok: false, code: 'conflict', message: '账本已切换，请重新核对', requestId: 'book-changed', retryable: false }
      const sources = accounts.data.filter(item => input.sourceAccountId ? item.id === input.sourceAccountId : item.name === input.accountName)
      const source = sources.length === 1 ? sources[0] : undefined
      const category = categories.data.find(item => input.categoryId ? item.id === input.categoryId : item.name === input.category && item.kind === (input.kind === 'income' ? 'income' : 'expense'))
      const hasExplicitCategory = Boolean(input.categoryId || input.category?.trim())
      if (!source || (hasExplicitCategory && !category && (input.kind || 'expense') !== 'transfer')) return { ok: false, code: 'validation', message: source ? '请选择有效的分类' : '请选择有效的账户', requestId: 'client-transaction-refs', retryable: false }
      const body = { ...input, kind: input.kind || 'expense', sourceAccountId: source.id, categoryId: category?.id || '', version: input.version || 1 }
      this.idempotencySequence += 1
      return input.id ? this.request<Transaction>('PUT', this.bookPath(`/transactions/${input.id}`), body) : this.request<Transaction>('POST', this.bookPath('/transactions'), body, idempotencyKey || `mp-${Date.now()}-${this.idempotencySequence}`)
    },
    remove: async (id: string, version: number): Promise<GatewayResult<null>> =>
      this.requireBook<null>() || this.request<null>('DELETE', this.bookPath('/transactions/'+encodeURIComponent(id)+'?version='+version)),
    restore: async (id: string, version: number): Promise<GatewayResult<Transaction>> => this.request<Transaction>('POST', this.bookPath(`/transactions/${id}/restore?version=${encodeURIComponent(String(version))}`), {}),
  }
  imports = {
    create: async (input: ImportCreateInput): Promise<GatewayResult<ImportJob>> => {
      const missing = this.requireBook<ImportJob>(); if (missing) return missing
      const formData: WechatMiniprogram.IAnyObject = {
        source: input.source,
        defaultAccountId: input.defaultAccountId || '',
        defaultCategoryId: input.defaultCategoryId || '',
        sourceCurrency: input.sourceCurrency || '',
      }
      if (input.mapping) formData.mapping = JSON.stringify(input.mapping)
      return this.upload<ImportJob>(this.bookPath('/imports'), input.localPath, formData)
    },
    get: async (jobId: string): Promise<GatewayResult<ImportJob>> => {
      const missing = this.requireBook<ImportJob>(); if (missing) return missing
      return this.request<ImportJob>('GET', this.bookPath(`/imports/${encodeURIComponent(jobId)}`))
    },
    preview: async (jobId: string): Promise<GatewayResult<ImportPreview>> => {
      const missing = this.requireBook<ImportPreview>(); if (missing) return missing
      return this.request<ImportPreview>('GET', this.bookPath(`/imports/${encodeURIComponent(jobId)}/preview`))
    },
    updateMapping: async (jobId: string, input: ImportMappingInput): Promise<GatewayResult<ImportPreview>> => {
      const missing = this.requireBook<ImportPreview>(); if (missing) return missing
      return this.request<ImportPreview>('PUT', this.bookPath(`/imports/${encodeURIComponent(jobId)}/mapping`), input)
    },
    confirm: async (jobId: string, draftIds: string[]): Promise<GatewayResult<ImportConfirmResult>> => {
      const missing = this.requireBook<ImportConfirmResult>(); if (missing) return missing
      return this.request<ImportConfirmResult>('POST', this.bookPath(`/imports/${encodeURIComponent(jobId)}/confirm`), { draftIds })
    },
    cancel: async (jobId: string): Promise<GatewayResult<null>> => {
      const missing = this.requireBook<null>(); if (missing) return missing
      // A successful cancellation deletes the import state, so GET would be a false failure.
      const result = await this.request<unknown>('POST', this.bookPath('/imports/' + encodeURIComponent(jobId) + '/cancel'), {})
      return result.ok ? { ...result, data: null } : result
    },
  }
  budgets = { list: async () => { const missing = this.requireBook<Budget[]>(); return missing || this.request<Budget[]>('GET', this.bookPath('/budgets')) }, save: async (input: BudgetInput) => { const missing = this.requireBook<Budget>(); return missing || this.request<Budget>('PUT', this.bookPath('/budgets'), input) } }
  goals = { list: async () => { const missing = this.requireBook<Goal[]>(); return missing || this.request<Goal[]>('GET', this.bookPath('/goals')) }, save: async (input: GoalInput) => { const missing = this.requireBook<Goal>(); return missing || this.request<Goal>('PUT', this.bookPath('/goals'), input) } }
  weeklyReports = { current: async () => { const missing = this.requireBook<WeeklyReport>(); return missing || this.request<WeeklyReport>('GET', this.bookPath('/reports/weekly/current')) }, updateAction: async (action: string) => { const missing = this.requireBook<WeeklyReport>(); return missing || this.request<WeeklyReport>('PUT', this.bookPath('/reports/weekly/current/action'), { action }) } }
  analytics = { monthly: async () => { const missing = this.requireBook<AnalyticsSnapshot>(); return missing || this.request<AnalyticsSnapshot>('GET', this.bookPath('/reports/monthly')) }, yearly: async () => { const missing = this.requireBook<AnalyticsSnapshot>(); return missing || this.request<AnalyticsSnapshot>('GET', this.bookPath('/reports/yearly')) }, byCategory: async () => { const missing = this.requireBook<AnalyticsSnapshot>(); return missing || this.request<AnalyticsSnapshot>('GET', this.bookPath('/reports/categories')) } }
  accounts = {
    list: async () => { const missing = this.requireBook<Account[]>(); return missing || this.request<Account[]>('GET', this.bookPath('/accounts')) },
    save: async (input: Account) => { const missing = this.requireBook<Account>(); return missing || this.request<Account>('POST', this.bookPath('/accounts'), { name: input.name, type: input.type, institution: input.institution, openingBalanceFen: input.balanceFen, lastFour: input.lastFour || '', recognitionAliases: input.recognitionAliases || [] }) },
    update: async (accountId: string, input: AccountPatch) => { const missing = this.requireBook<Account>(); return missing || this.request<Account>('PUT', this.bookPath(`/accounts/${encodeURIComponent(accountId)}`), input) },
    updateRules: async (accountId: string, input: { includeInNetWorth: boolean }) => { const missing = this.requireBook<Account>(); return missing || this.request<Account>('PUT', this.bookPath(`/accounts/${accountId}/rules`), input) },
  }
  creditCards = { statements: async () => { const missing = this.requireBook<CreditCardStatement[]>(); return missing || this.request<CreditCardStatement[]>('GET', this.bookPath('/statements')) } }
  statements = { get: async (id: string): Promise<GatewayResult<CreditCardStatement>> => { const rows = await this.creditCards.statements(); if (!rows.ok) return rows as GatewayResult<CreditCardStatement>; const value = rows.data.find(item => item.id === id); return value ? { ok: true, data: value, requestId: rows.requestId } : { ok: false, code: 'not_found', message: '账单不存在', requestId: rows.requestId, retryable: false } } }
  repayments = {
    record: async (statementId: string, amountFen: number, input: RepaymentInput): Promise<GatewayResult<CreditCardStatement>> => {
      const missing = this.requireBook<CreditCardStatement>()
      if (missing) return missing
      if (!this.sourceSelection) return unavailable('请先更新服务，暂不能指定还款来源')
      if (!input.sourceAccountId || !input.key || !input.version) return { ok: false, code: 'validation', message: '请核对账单和还款来源', requestId: 'repayment-invalid', retryable: false }
      const { key, ...fields } = input
      return this.request<CreditCardStatement>('POST', this.bookPath('/statements/'+encodeURIComponent(statementId)+'/repayments'), { ...fields, amountFen }, key)
    },
  }
  liabilities = {
    list: async (): Promise<GatewayResult<Liability[]>> => { const missing = this.requireBook<Liability[]>(); return missing || this.request<Liability[]>('GET', this.bookPath('/liabilities')) },
    create: async (input: LiabilityInput): Promise<GatewayResult<Liability>> => { const missing = this.requireBook<Liability>(); return missing || this.request<Liability>('POST', this.bookPath('/liabilities'), input) },
    update: async (liabilityId: string, input: LiabilityPatch): Promise<GatewayResult<Liability>> => { const missing = this.requireBook<Liability>(); return missing || this.request<Liability>('PUT', this.bookPath(`/liabilities/${liabilityId}`), input) },
    remove: async (liabilityId: string): Promise<GatewayResult<null>> => { const missing = this.requireBook<null>(); return missing || this.request<null>('DELETE', this.bookPath(`/liabilities/${liabilityId}`)) },
  }
  entitlements = { get: () => unavailable<Entitlements>('Pro 权益将在后续版本开放') }
  usage = { get: () => unavailable<Pick<Entitlements, 'recognitionUsed' | 'recognitionLimit' | 'importUsed' | 'importLimit'>>('用量统计将在后续版本开放') }
  orders = { create: (_product: Order['product']) => unavailable<Order>('支付将在后续版本开放'), list: () => unavailable<Order[]>('支付将在后续版本开放') }
  refundRequests = { create: (_orderId: string, _reason: string) => unavailable<RefundRequest>('退款将在后续版本开放'), list: () => unavailable<RefundRequest[]>('退款将在后续版本开放') }
  notificationPreferences = {
    get: async (bookId = this.currentBookId) => bookId ? this.request<NotificationPreferences>('GET', `/api/v1/books/${bookId}/notification-preferences`) : this.request<NotificationPreferences>('GET', '/api/v1/notification-templates'),
    update: async (patch: Partial<Pick<NotificationPreferences, 'weeklyReportReminder' | 'cardDueReminder'>>, bookId = this.currentBookId) => { if (!bookId) return { ok: false, code: 'validation', message: '请先选择账本', requestId: 'client-book-required', retryable: false } as GatewayResult<NotificationPreferences>; return this.request<NotificationPreferences>('PUT', `/api/v1/books/${bookId}/notification-preferences`, patch) },
    authorize: async (decisions: Record<string, string>, code?: string) => { const result = await this.request<{ templates: NotificationPreferences['templates'][string][] }>('POST', '/api/v1/notification-subscriptions/authorize', { code, decisions }); if (!result.ok) return result; return this.notificationPreferences.get() },
  }
  privacyPreferences = { get: (): Promise<GatewayResult<PrivacyPreferences>> => this.request<PrivacyPreferences>('GET', '/api/v1/profile/privacy-preferences'), update: (patch: Partial<PrivacyPreferences>): Promise<GatewayResult<PrivacyPreferences>> => this.request<PrivacyPreferences>('PUT', '/api/v1/profile/privacy-preferences', patch) }
  dataExport = {
    create: (input: { scope: DataExportScope; bookId?: string }): Promise<GatewayResult<DataExportCreateResult>> => this.request<DataExportCreateResult>('POST', '/api/v1/profile/data-exports', input),
    get: (exportId: string): Promise<GatewayResult<DataExportTask>> => this.request<DataExportTask>('GET', `/api/v1/profile/data-exports/${encodeURIComponent(exportId)}`),
    requestDownloadToken: (exportId: string): Promise<GatewayResult<{ token: string }>> => this.request<{ token: string }>('POST', `/api/v1/profile/data-exports/${encodeURIComponent(exportId)}/download-token`, {}),
    download: (exportId: string, token: string): Promise<GatewayResult<DataExportDownload>> => this.downloadBinary(exportId, token),
  }
}
