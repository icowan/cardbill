import type { Account, Category, CategoryRule, CreditCardStatement, RecognitionCreateInput, RecognitionJob, RecognitionJobSummary, TransactionDraft, TransactionDraftPatch, TransactionKind } from '../../../core/types'
import { activeRecognitionJobStorageKey, recognitionCategoryFromRule, recognitionJobDisposition, RECOGNITION_POLL_DURATION_MS, recognitionPollInterval, selectRecognitionOptionID, shouldClearActiveRecognitionJob, shouldPauseRecognitionPolling, supportsRecognitionSchema } from '../../../core/recognition-job-lifecycle'
import { ConcurrentTaskQueue, groupRecognitionJobs, RECOGNITION_INBOX_POLL_INTERVAL_MS, RECOGNITION_UPLOAD_CONCURRENCY } from '../../../core/recognition-inbox'
import { categoryIcon, formatMoney, newSubmission, parseAmountFen } from '../../../utils/format'

const app = getApp<IAppOption>()
const wait = (milliseconds: number): Promise<void> => new Promise(resolve => setTimeout(resolve, milliseconds))
type PickerOption = { id: string; name: string }
type InboxJobRow = RecognitionJobSummary & { sourceLabel: string; statusLabel: string; timeLabel: string }
type CaptureSubmission = { id: string; label: string; status: 'waiting' | 'uploading' | 'queued' | 'failed'; statusText: string }
type DraftRow = TransactionDraft & {
  amountText: string
  amountInput: string
  confidenceText: string
  kindLabel: string
  requiresCategory: boolean
  requiresDestination: boolean
  canLinkStatement: boolean
  accountLabel: string
  destinationAccountLabel: string
  categoryLabel: string
  statementLabel: string
  accountIndex: number
  destinationAccountIndex: number
  categoryIndex: number
  statementIndex: number
  accountOptions: PickerOption[]
  destinationAccountOptions: PickerOption[]
  categoryOptions: PickerOption[]
  statementOptions: PickerOption[]
}
const transactionKindLabels: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }
let capturePageActive = false
let imageChooserOpen = false
let recognitionPollSequence = 0
let inboxPollSequence = 0
let capturePageToken = 0
let captureSubmissionSequence = 0
const recognitionSubmissionQueue = new ConcurrentTaskQueue(RECOGNITION_UPLOAD_CONCURRENCY)
const recognitionSourceLabels: Record<string, string> = { screenshot: '支付截图', camera: '小票照片', clipboard: '支付通知', chat_file: '聊天文件', manual: '手动内容' }
const recognitionStatusLabels: Record<string, string> = { queued: '排队中', uploading: '上传中', processing: '识别中', needs_review: '待确认', completed: '已完成', succeeded: '已完成', failed: '失败', cancelled: '已取消', canceled: '已取消' }

function inboxRow(job: RecognitionJobSummary): InboxJobRow {
  const time = job.updatedAt || job.createdAt || ''
  return { ...job, sourceLabel: recognitionSourceLabels[job.source || ''] || '识别任务', statusLabel: recognitionStatusLabels[job.status] || job.status, timeLabel: time ? time.replace('T', ' ').slice(0, 16) : '' }
}

function options(items: Array<{ id: string; name: string }>, placeholder: string): PickerOption[] {
  return [{ id: '', name: placeholder }, ...items.map(item => ({ id: item.id, name: item.name }))]
}

function buildDraftRow(draftValue: TransactionDraft, accounts: Account[], categories: Category[], rules: CategoryRule[], statements: CreditCardStatement[]): DraftRow {
  const kind = draftValue.kind || 'expense'
  const draft = { ...draftValue, kind }
  const sourceAccounts = kind === 'repayment' ? accounts.filter(account => account.type === 'cash' || account.type === 'debit') : accounts
  const accountPublicId = selectRecognitionOptionID(sourceAccounts, draft.accountPublicId, true)
  const destinationAccounts = kind === 'repayment'
    ? accounts.filter(account => (account.type === 'credit' || account.type === 'loan') && account.id !== accountPublicId)
    : kind === 'transfer' ? accounts.filter(account => account.id !== accountPublicId) : []
  const destinationAccountPublicId = selectRecognitionOptionID(destinationAccounts, draft.destinationAccountPublicId, true)
  const categoryKind = kind === 'income' ? 'income' : kind === 'expense' || kind === 'refund' ? 'expense' : ''
  const matchingCategories = categoryKind ? categories.filter(category => category.kind === categoryKind) : []
  const categoryPublicId = categoryKind ? recognitionCategoryFromRule(draft.merchant, draft.categoryPublicId, matchingCategories, rules) : ''
  const matchingStatements = kind === 'repayment' && destinationAccountPublicId
    ? statements.filter(statement => statement.cardId === destinationAccountPublicId && statement.status !== 'paid' && statement.totalFen > statement.paidFen)
    : []
  const statementPublicId = kind === 'repayment' ? selectRecognitionOptionID(matchingStatements, draft.statementPublicId, true) : ''
  const accountOptions = options(sourceAccounts, '请选择账户')
  const destinationAccountOptions = options(destinationAccounts, kind === 'repayment' ? '请选择信用卡或贷款账户' : '请选择目标账户')
  const categoryOptions = options(matchingCategories, '请选择分类')
  const statementOptions: PickerOption[] = [{ id: '', name: '不关联账单' }, ...matchingStatements.map(statement => ({ id: statement.id, name: `${statement.period} · 待还 ${formatMoney(statement.totalFen - statement.paidFen)}` }))]
  const accountIndex = Math.max(0, accountOptions.findIndex(item => item.id === accountPublicId))
  const destinationAccountIndex = Math.max(0, destinationAccountOptions.findIndex(item => item.id === destinationAccountPublicId))
  const categoryIndex = Math.max(0, categoryOptions.findIndex(item => item.id === categoryPublicId))
  const statementIndex = Math.max(0, statementOptions.findIndex(item => item.id === statementPublicId))
  return {
    ...draft,
    accountPublicId,
    destinationAccountPublicId,
    categoryPublicId,
    statementPublicId,
    amountText: formatMoney(draft.amountFen),
    amountInput: String(draft.amountFen / 100),
    confidenceText: `${Math.round(draft.confidence * 100)}%`,
    kindLabel: transactionKindLabels[kind],
    requiresCategory: categoryKind !== '',
    requiresDestination: kind === 'transfer' || kind === 'repayment',
    canLinkStatement: kind === 'repayment',
    accountLabel: accountOptions[accountIndex]?.name || '请选择账户',
    destinationAccountLabel: destinationAccountOptions[destinationAccountIndex]?.name || '请选择目标账户',
    categoryLabel: categoryOptions[categoryIndex]?.name || '请选择分类',
    statementLabel: statementOptions[statementIndex]?.name || '不关联账单',
    accountIndex,
    destinationAccountIndex,
    categoryIndex,
    statementIndex,
    accountOptions,
    destinationAccountOptions,
    categoryOptions,
    statementOptions,
  }
}

function draftValidationMessage(draft: DraftRow): string {
  if (!draft.merchant.trim() || !Number.isInteger(draft.amountFen) || draft.amountFen <= 0 || !draft.occurredAt) return '请补全摘要、金额和时间'
  if (!draft.accountPublicId) return draft.kind === 'income' || draft.kind === 'refund' ? '请选择入账账户' : '请选择来源账户'
  if (draft.requiresCategory && !draft.categoryPublicId) return draft.kind === 'income' ? '请选择收入分类' : draft.kind === 'refund' ? '请选择原支出分类' : '请选择支出分类'
  if (draft.requiresDestination && (!draft.destinationAccountPublicId || draft.destinationAccountPublicId === draft.accountPublicId)) return draft.kind === 'repayment' ? '请选择不同的还款账户和信用卡或贷款账户' : '请选择不同的来源账户和目标账户'
  return ''
}

function draftPatch(draft: DraftRow): TransactionDraftPatch {
  return { version: draft.version, kind: draft.kind, merchant: draft.merchant.trim(), note: draft.note || '', amountFen: draft.amountFen, occurredAt: draft.occurredAt, accountPublicId: draft.accountPublicId || '', destinationAccountPublicId: draft.destinationAccountPublicId || '', categoryPublicId: draft.categoryPublicId || '', statementPublicId: draft.statementPublicId || '', selected: draft.selected }
}

Page({
  data: {
    readOnly: false,
    phase: 'choose' as 'choose' | 'clipboard' | 'manual' | 'running' | 'pending' | 'review' | 'success' | 'error' | 'canceled',
    recognitionEnabled: false,
    jobInboxEnabled: false,
    categorySuggestionsEnabled: false,
    capabilitiesLoaded: false,
    loadingCapabilities: false,
    capabilityError: '',
    statusText: '',
    progress: 0,
    jobId: '',
    error: '',
    cameraDenied: false,
    clipboardText: '',
    clipboardTextLength: 0,
    clipboardError: '',
    readingClipboard: false,
    duplicateDraft: null as DraftRow | null,
    duplicateSource: '',
    duplicateOriginal: '',
    manualAmount: '',
    manualMerchant: '',
    manualAccounts: [] as Account[],
    accountLabels: [] as string[],
    manualError: '',
    manualBook: '',
    manualRetry: null as null | { fingerprint: string; key: string; occurredAt: string },
    savedId: '',
    savedAmount: '',
    digits: ['1', '2', '3', 'back', '4', '5', '6', '7', '8', '9', '.', '0', '00'],
    inboxOnly: false,
    manualAccountIndex: 0,
    manualCategories: [] as (Category & { icon: ReturnType<typeof categoryIcon> })[],
    manualCategoryIndex: 0,
    addingManualCategory: false,
    manualCategoryName: '',
    loadingManualAccounts: false,
    savingManual: false,
    drafts: [] as DraftRow[],
    accounts: [] as Account[],
    categories: [] as Category[],
    statements: [] as CreditCardStatement[],
    draftBusyId: '',
    confirming: false,
    cancelling: false,
    pageToken: 0,
    loadingInbox: false,
    inboxError: '',
    reviewJobs: [] as InboxJobRow[],
    runningJobs: [] as InboxJobRow[],
    recentJobs: [] as InboxJobRow[],
    submissions: [] as CaptureSubmission[],
  },
  scope: '',
  onLoad(query: Record<string, string>) {
    this.scope = this.recognitionStorageKey()
    capturePageToken += 1
    capturePageActive = true
    this.setData({ pageToken: capturePageToken, inboxOnly: query.mode === 'inbox' })
    if (query.mode === 'manual') this.setData({ phase: 'manual' })
  },
  onShow() {
    capturePageActive = true
    void this.preparePage()
  },
  onHide() {
    if (!shouldPauseRecognitionPolling(imageChooserOpen)) return
    capturePageActive = false
    recognitionPollSequence += 1
    inboxPollSequence += 1
  },
  onUnload() { imageChooserOpen = false; capturePageActive = false; recognitionPollSequence += 1; inboxPollSequence += 1; capturePageToken += 1 },
  sameLedger() {
    const current = this.recognitionStorageKey()
    if (!this.scope) this.scope = current
    if (this.scope === current) return true
    this.setData({
      phase: 'error', error: '账本或用户已切换，请返回后重新记账', readOnly: true,
      manualAmount: '', manualMerchant: '', manualRetry: null, manualAccounts: [], manualCategories: [],
      manualCategoryName: '', clipboardText: '', drafts: [], jobId: '', submissions: [], savedId: '', savedAmount: '',
    })
    return false
  },
  async preparePage() {
    if (!this.sameLedger()) return
    if (app.globalData.store?.currentBook?.role === 'viewer') { this.setData({ readOnly: true }); return }
    if (this.data.phase === 'manual') void this.loadManualAccounts()
    if (this.data.phase === 'review' && this.data.drafts.length) {
      const accounts = await app.globalData.gateway?.accounts.list()
      if (accounts?.ok && capturePageActive) {
        const drafts = this.data.drafts.map(item => buildDraftRow(item, accounts.data, this.data.categories, [], this.data.statements))
        this.setData({ accounts: accounts.data, drafts })
      }
      return
    }
    const recognitionEnabled = this.data.capabilitiesLoaded ? this.data.recognitionEnabled : await this.loadCapabilities()
    if (!capturePageActive || this.data.phase === 'manual' || !['choose', 'running', 'pending', 'review', 'error'].includes(this.data.phase)) return
    const activeJobId = this.readActiveJob()
    if (!recognitionEnabled) {
      if (activeJobId) this.setData({ phase: 'pending', jobId: activeJobId, statusText: `${this.data.capabilityError || '暂时无法确认服务端识别能力'}，识别任务仍会保留` })
      return
    }
    if (this.data.jobInboxEnabled && this.data.phase === 'running' && this.data.jobId) { await this.resumeActiveJob(); return }
    if (this.data.jobInboxEnabled) {
      await this.refreshInbox()
      return
    }
    await this.resumeActiveJob()
  },
  async loadCapabilities(): Promise<boolean> {
    if (this.data.loadingCapabilities) return this.data.recognitionEnabled
    this.setData({ loadingCapabilities: true })
    try { await app.globalData.runtimeReady } catch (_error) { /* bootstrapError is presented below */ }
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: app.globalData.bootstrapError || '运行时尚未就绪' }); return false }
    const storeCapabilities = app.globalData.store?.capabilities
    if (storeCapabilities) {
      const compatible = supportsRecognitionSchema(storeCapabilities.recognition)
      const recognitionEnabled = storeCapabilities.recognition.enabled && compatible
      this.setData({ recognitionEnabled, jobInboxEnabled: recognitionEnabled && storeCapabilities.recognition.jobInbox === true, categorySuggestionsEnabled: recognitionEnabled && storeCapabilities.recognition.categorySuggestions === true, capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: compatible ? '' : '服务端识别协议版本不匹配，请先升级服务端' })
      return recognitionEnabled
    }
    const result = await gateway.capabilities.get()
    if (!result.ok) { this.setData({ recognitionEnabled: false, capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: result.message }); return false }
    const compatible = supportsRecognitionSchema(result.data.recognition)
    const recognitionEnabled = result.data.recognition.enabled && compatible
    this.setData({ recognitionEnabled, jobInboxEnabled: recognitionEnabled && result.data.recognition.jobInbox === true, categorySuggestionsEnabled: recognitionEnabled && result.data.recognition.categorySuggestions === true, capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: compatible ? '' : '服务端识别协议版本不匹配，请先升级服务端' })
    return recognitionEnabled
  },
  chooseImage(event: WechatMiniprogram.BaseEvent) {
    const source = event.currentTarget.dataset.source as 'screenshot' | 'camera'
    imageChooserOpen = true
    wx.chooseImage({
      count: this.data.jobInboxEnabled && source === 'screenshot' ? 9 : 1,
      sizeType: ['compressed'],
      sourceType: source === 'camera' ? ['camera'] : ['album'],
      success: result => {
        imageChooserOpen = false
        const localPaths = result.tempFilePaths.filter(path => path)
        if (!localPaths.length) { this.setData({ phase: 'error', error: '没有读取到所选图片，请重试' }); return }
        if (this.data.jobInboxEnabled) {
          this.setData({ phase: 'choose', cameraDenied: false, error: '' })
          this.enqueueRecognitionInputs(localPaths.map(localPath => ({ source, localPath })))
        }
        else void this.start({ source, localPath: localPaths[0] })
      },
      fail: error => {
        imageChooserOpen = false
        const message = error.errMsg || ''
        if (message.includes('cancel')) {
          if (this.data.jobInboxEnabled) return
          this.setData({ phase: 'canceled', statusText: '已取消选择，没有创建识别任务' })
          return
        }
        this.setData({ phase: 'error', cameraDenied: source === 'camera', error: source === 'camera' ? '无法打开相机，请检查相机权限后重试' : '无法打开相册，请检查照片权限后重试' })
      },
    })
  },
  showClipboardEditor() { this.setData({ phase: 'clipboard', error: '', clipboardError: '' }) },
  inputClipboardText(event: WechatMiniprogram.Input) {
    const clipboardText = event.detail.value
    this.setData({ clipboardText, clipboardTextLength: clipboardText.length, clipboardError: '' })
  },
  async pasteClipboard() {
    if (this.data.readingClipboard) return
    this.setData({ readingClipboard: true, clipboardError: '' })
    try {
      const result = await wx.getClipboardData()
      const clipboardText = result.data || ''
      this.setData({ clipboardText, clipboardTextLength: clipboardText.length, readingClipboard: false, clipboardError: clipboardText.trim() ? '' : '剪贴板里没有可识别的文字' })
    } catch (_error) {
      this.setData({ readingClipboard: false, clipboardError: '无法读取剪贴板，请检查权限后重试' })
    }
  },
  async recognizeClipboard() {
    const clipboardText = this.data.clipboardText.trim()
    if (!clipboardText) { this.setData({ clipboardError: '请先输入或粘贴支付通知' }); return }
    this.setData({ clipboardError: '' })
    if (this.data.jobInboxEnabled) {
      this.setData({ phase: 'choose', clipboardText: '', clipboardTextLength: 0, statusText: '' })
      this.enqueueRecognitionInputs([{ source: 'clipboard', clipboardText }])
      wx.showToast({ title: '已加入识别队列', icon: 'success' })
      return
    }
    await this.start({ source: 'clipboard', clipboardText })
  },
  showManual() { this.setData({ phase: 'manual', cameraDenied: false, error: '' }); void this.loadManualAccounts() },
  pressDigit(event: WechatMiniprogram.BaseEvent) {
    if (this.data.savingManual) return
    const key = String(event.currentTarget.dataset.key)
    const current = this.data.manualAmount
    let amount = key === 'clear' ? '' : key === 'back' ? current.slice(0, -1) : (current + key).replace(/^0+(?=\d)/, '')
    if (amount === '.') amount = '0.'
    if (amount.length > 10 || !/^\d*(?:\.\d{0,2})?$/.test(amount)) return
    this.setData({ manualAmount: amount, manualError: '' })
  },
  inputMerchant(event: WechatMiniprogram.Input) { this.setData({ manualMerchant: event.detail.value, manualError: '' }) },
  inputManualCategory(event: WechatMiniprogram.Input) { this.setData({ manualCategoryName: event.detail.value, manualError: '' }) },
  changeManualAccount(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    if (index === this.data.manualAccounts.length) { this.openAccountSetup(); return }
    this.setData({ manualAccountIndex: index, manualError: '' })
  },
  changeManualCategory(event: WechatMiniprogram.BaseEvent | WechatMiniprogram.PickerChange) {
    if (this.data.savingManual) return
    const index = Number('detail' in event && event.detail?.value !== undefined ? event.detail.value : event.currentTarget.dataset.index)
    this.setData({ manualCategoryIndex: index, addingManualCategory: index === this.data.manualCategories.length, manualError: '' })
  },
  async loadManualAccounts() {
    if (this.data.loadingManualAccounts || this.data.savingManual) return
    this.setData({ loadingManualAccounts: true, error: '' })
    try { await app.globalData.runtimeReady } catch (_error) { /* show bootstrap error below */ }
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loadingManualAccounts: false, error: app.globalData.bootstrapError || '运行时尚未就绪' }); return }
    if (!this.sameLedger()) return
    const [accountsResult, categoriesResult] = await Promise.all([gateway.accounts.list(), gateway.categories.list()])
    if (!this.isCurrentPageInstance() || !this.sameLedger()) return
    if (!accountsResult.ok || !categoriesResult.ok) { this.setData({ loadingManualAccounts: false, error: !accountsResult.ok ? accountsResult.message : categoriesResult.ok ? '' : categoriesResult.message }); return }
    const accounts = accountsResult.data
    const categories = categoriesResult.data.filter(item => item.kind === 'expense').map(item => ({ ...item, icon: categoryIcon(item.name) }))
    const selectedAccount = this.data.manualAccounts[this.data.manualAccountIndex]
    const selectedCategory = this.data.manualCategories[this.data.manualCategoryIndex]
    const accountLabels = accounts.map(item => accounts.some(other => other.id !== item.id && other.name === item.name)
      ? item.name + ' · ' + (item.lastFour || item.id.slice(-6)) : item.name)
    const adding = this.data.addingManualCategory || !categories.length
    this.setData({
      loadingManualAccounts: false, manualBook: app.globalData.store?.currentBook?.name || '当前账本',
      manualAccounts: accounts, accountLabels: [...accountLabels, '添加账户…'],
      manualAccountIndex: selectedAccount ? accounts.findIndex(item => item.id === selectedAccount.id) : 0,
      manualCategories: categories, addingManualCategory: adding,
      manualCategoryIndex: adding ? categories.length : selectedCategory ? categories.findIndex(item => item.id === selectedCategory.id) : 0,
    })
  },
  retryManual() { void this.loadManualAccounts() },
  openAccountSetup() { wx.navigateTo({ url: '/flows/pages/account/index?view=account-edit' }) },
  async saveManual() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.sameLedger() || this.data.savingManual || this.data.loadingManualAccounts || app.globalData.store?.currentBook?.role === 'viewer') return
    const amountFen = parseAmountFen(this.data.manualAmount.replace(/\.$/, ''))
    const merchant = this.data.manualMerchant.trim()
    const account = this.data.manualAccounts[this.data.manualAccountIndex]
    if (!amountFen || !merchant || !account) {
      this.setData({ manualError: !amountFen ? '请输入大于零的支出金额' : !merchant ? '请填写商户或用途' : '请选择支出账户' })
      return
    }
    this.setData({ savingManual: true, manualError: '' })
    let category = this.data.manualCategories[this.data.manualCategoryIndex]
    if (this.data.addingManualCategory) {
      const name = this.data.manualCategoryName.trim()
      if (!name) { this.setData({ savingManual: false, manualError: '请输入分类名称' }); return }
      const created = await gateway.categories.create({ name, kind: 'expense' })
      if (!this.isCurrentPageInstance() || !this.sameLedger()) return
      if (!created.ok) { this.setData({ savingManual: false, manualError: created.message }); return }
      category = { ...created.data, icon: categoryIcon(created.data.name) }
      this.setData({ manualCategories: [...this.data.manualCategories, category], addingManualCategory: false, manualCategoryName: '' })
    }
    if (!category) { this.setData({ savingManual: false, manualError: '请选择支出分类' }); return }
    const input = { merchant, categoryId: category.id, category: category.name, amountFen, sourceAccountId: account.id, accountName: account.name, status: 'confirmed' as const, kind: 'expense' as const }
    const fingerprint = JSON.stringify(input)
    const retry = this.data.manualRetry
    const submission = retry?.fingerprint === fingerprint ? retry : { fingerprint, ...newSubmission('manual') }
    this.setData({ manualRetry: submission })
    const result = await gateway.transactions.save({ ...input, occurredAt: submission.occurredAt }, submission.key)
    if (!this.isCurrentPageInstance() || !this.sameLedger()) return
    if (!result.ok) { this.setData({ savingManual: false, manualError: result.message }); return }
    this.setData({ savingManual: false, manualRetry: null, phase: 'success', savedId: result.data.id, savedAmount: formatMoney(result.data.amountFen), statusText: '支出已加入' + this.data.manualBook + '，可以在「每一笔」中修改。' })
  },
  another() {
    this.setData({ manualAmount: '', manualMerchant: '', manualError: '', savedId: '', savedAmount: '' })
    this.showManual()
  },
  showInbox() { this.setData({ inboxOnly: true }); void this.refreshInbox() },
  openImport() { wx.navigateTo({ url: '/flows/pages/import/index' }) },
  enqueueRecognitionInputs(inputs: RecognitionCreateInput[]) {
    if (!inputs.length) return
    const bookId = app.globalData.store?.currentBookId || ''
    const scope = this.recognitionStorageKey()
    const submissions = inputs.map(input => {
      captureSubmissionSequence += 1
      const source = input.source || (input.clipboardText !== undefined ? 'clipboard' : 'screenshot')
      return { input, row: { id: `capture-${captureSubmissionSequence}`, label: recognitionSourceLabels[source] || '识别内容', status: 'waiting' as const, statusText: '等待上传' } }
    })
    this.setData({ submissions: [...submissions.map(item => item.row), ...this.data.submissions].slice(0, 20), error: '' })
    submissions.forEach(item => {
      void recognitionSubmissionQueue.enqueue(async () => {
        this.updateSubmission(item.row.id, { status: 'uploading', statusText: item.input.localPath ? '正在上传' : '正在提交' })
        const gateway = app.globalData.gateway
        if (!gateway) { this.updateSubmission(item.row.id, { status: 'failed', statusText: '运行时尚未就绪' }); return }
        if (!bookId || app.globalData.store?.currentBookId !== bookId || this.recognitionStorageKey() !== scope) { this.updateSubmission(item.row.id, { status: 'failed', statusText: '账本已切换，请在当前账本重新提交' }); return }
        const created = await gateway.recognitionJobs.create(item.input)
        if (!created.ok) { this.updateSubmission(item.row.id, { status: 'failed', statusText: created.message }); return }
        this.updateSubmission(item.row.id, { status: 'queued', statusText: '已进入后台识别' })
        if (capturePageActive && this.isCurrentPageInstance()) await this.refreshInbox()
      })
    })
  },
  updateSubmission(id: string, patch: Partial<CaptureSubmission>) {
    if (!this.isCurrentPageInstance()) return
    this.setData({ submissions: this.data.submissions.map(item => item.id === id ? { ...item, ...patch } : item) })
  },
  isCurrentPageInstance(): boolean { return this.data.pageToken === capturePageToken },
  async refreshInbox() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobInboxEnabled || !capturePageActive) return
    const sequence = ++inboxPollSequence
    this.setData({ loadingInbox: true })
    const [reviewResult, runningResult, recentResult] = await Promise.all([
      gateway.recognitionJobs.list({ statuses: ['needs_review'], limit: 50 }),
      gateway.recognitionJobs.list({ statuses: ['queued', 'processing'], limit: 50 }),
      gateway.recognitionJobs.list({ statuses: ['failed', 'completed', 'cancelled'], limit: 10 }),
    ])
    if (!capturePageActive || sequence !== inboxPollSequence || !this.isCurrentPageInstance()) return
    if (!reviewResult.ok) { this.setData({ loadingInbox: false, inboxError: reviewResult.message }); return }
    if (!runningResult.ok) { this.setData({ loadingInbox: false, inboxError: runningResult.message }); return }
    if (!recentResult.ok) { this.setData({ loadingInbox: false, inboxError: recentResult.message }); return }
    const jobs = [...reviewResult.data, ...runningResult.data, ...recentResult.data]
    const groups = groupRecognitionJobs(jobs)
    const activeJobId = this.readActiveJob()
    if (activeJobId && jobs.some(job => job.id === activeJobId)) this.clearActiveJob()
    this.setData({ loadingInbox: false, inboxError: '', reviewJobs: groups.review.map(inboxRow), runningJobs: groups.running.map(inboxRow), recentJobs: groups.recent.map(inboxRow) })
    if (groups.running.length) {
      setTimeout(() => {
        if (capturePageActive && sequence === inboxPollSequence && this.isCurrentPageInstance()) void this.refreshInbox()
      }, RECOGNITION_INBOX_POLL_INTERVAL_MS)
    }
  },
  async openInboxJob(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const jobId = String(event.currentTarget.dataset.id || '')
    if (!gateway || !jobId || this.data.draftBusyId || this.data.confirming) return
    const sequence = ++recognitionPollSequence
    this.setData({ phase: 'running', jobId, progress: 0, statusText: '正在读取识别任务', error: '' })
    const result = await gateway.recognitionJobs.get(jobId)
    if (!this.isCurrentPoll(sequence)) return
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    const done = await this.applyJobState(result.data, sequence)
    if (!done) await this.pollWithSequence(result.data, sequence)
  },
  async start(input: RecognitionCreateInput) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    if (!this.data.recognitionEnabled) { this.setData({ phase: 'error', error: this.data.capabilityError || '服务端未开启凭证识别，请改用手动记账' }); return }
    if (input.localPath === '') { this.setData({ phase: 'error', error: '没有读取到所选文件，请重试' }); return }
    this.setData({ phase: 'running', statusText: '正在创建识别任务', progress: 0, error: '' })
    if (!this.sameLedger()) return
    const created = await gateway.recognitionJobs.create(input)
    if (!this.sameLedger()) return
    if (!created.ok) { this.setData({ phase: 'error', error: created.message }); return }
    this.persistActiveJob(created.data.id)
    this.setData({ jobId: created.data.id, progress: created.data.progress, statusText: created.data.message })
    await this.poll(created.data)
  },
  recognitionStorageKey(): string {
    const store = app.globalData.store
    return activeRecognitionJobStorageKey(store?.session?.accountId || '', store?.currentBookId || '')
  },
  persistActiveJob(jobId: string) {
    const key = this.recognitionStorageKey()
    if (key) wx.setStorageSync(key, jobId)
  },
  readActiveJob(): string {
    const key = this.recognitionStorageKey()
    return key ? String(wx.getStorageSync(key) || '').trim() : ''
  },
  clearActiveJob() {
    const key = this.recognitionStorageKey()
    if (key) wx.removeStorageSync(key)
  },
  async resumeActiveJob() {
    try { await app.globalData.runtimeReady } catch (_error) { return }
    if (!capturePageActive) return
    const gateway = app.globalData.gateway
    const jobId = this.data.jobId || this.readActiveJob()
    if (!gateway || !jobId) return
    const sequence = ++recognitionPollSequence
    this.setData({ phase: 'running', jobId, statusText: '正在检查识别任务', error: '' })
    const result = await gateway.recognitionJobs.get(jobId)
    if (!this.isCurrentPoll(sequence)) return
    if (!result.ok) {
      if (result.code === 'not_found') this.clearActiveJob()
      this.setData({ phase: result.code === 'not_found' ? 'error' : 'pending', error: result.code === 'not_found' ? result.message : '', statusText: result.code === 'not_found' ? '' : `${result.message}，识别任务仍会保留` })
      return
    }
    await this.pollWithSequence(result.data, sequence)
  },
  async checkJob() {
    if (this.data.loadingCapabilities) return
    this.setData({ capabilitiesLoaded: false })
    await this.preparePage()
  },
  async poll(initial: RecognitionJob) {
    await this.pollWithSequence(initial, ++recognitionPollSequence)
  },
  async pollWithSequence(initial: RecognitionJob, sequence: number) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    let job = initial
    if (await this.applyJobState(job, sequence)) return
    let elapsedMilliseconds = 0
    while (elapsedMilliseconds < RECOGNITION_POLL_DURATION_MS) {
      const interval = recognitionPollInterval(elapsedMilliseconds)
      await wait(interval)
      elapsedMilliseconds += interval
      if (!this.isCurrentPoll(sequence)) return
      const result = await gateway.recognitionJobs.get(job.id)
      if (!this.isCurrentPoll(sequence)) return
      if (!result.ok) {
        if (result.code === 'not_found') this.clearActiveJob()
        this.setData({ phase: result.code === 'not_found' ? 'error' : 'pending', error: result.code === 'not_found' ? result.message : '', statusText: result.code === 'not_found' ? '' : `${result.message}，识别任务仍会保留` })
        return
      }
      job = result.data
      if (await this.applyJobState(job, sequence)) return
    }
    if (this.isCurrentPoll(sequence)) this.setData({ phase: 'pending', statusText: '识别任务仍在后台处理，可以稍后重新检查' })
  },
  isCurrentPoll(sequence: number): boolean { return capturePageActive && sequence === recognitionPollSequence && this.sameLedger() },
  async applyJobState(job: RecognitionJob, sequence: number): Promise<boolean> {
    if (!this.isCurrentPoll(sequence)) return true
    this.setData({ jobId: job.id, progress: job.progress, statusText: job.message })
    const disposition = recognitionJobDisposition(job.status)
    if (disposition === 'running') return false
    if (shouldClearActiveRecognitionJob(job.status)) this.clearActiveJob()
    if (disposition === 'review') { await this.loadDraftReferences(job, sequence); return true }
    if (disposition === 'success') { this.setData({ phase: 'success', statusText: job.message }); return true }
    if (disposition === 'canceled') { this.setData({ phase: 'canceled', statusText: job.message }); return true }
    this.setData({ phase: 'error', error: job.errorMessage || job.message })
    return true
  },
  async loadDraftReferences(job: RecognitionJob, sequence = recognitionPollSequence) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const [accountsResult, categoriesResult, rulesResult, statementsResult] = await Promise.all([gateway.accounts.list(), gateway.categories.list(), gateway.categoryRules.list(), gateway.creditCards.statements()])
    if (!this.isCurrentPoll(sequence)) return
    if (!accountsResult.ok) { this.setData({ phase: 'error', error: accountsResult.message }); return }
    if (!categoriesResult.ok) { this.setData({ phase: 'error', error: categoriesResult.message }); return }
    const rules = rulesResult.ok ? rulesResult.data : []
    const statements = statementsResult.ok ? statementsResult.data : []
    const drafts = job.drafts.map(item => buildDraftRow(item.duplicateOf ? { ...item, selected: false } : item, accountsResult.data, categoriesResult.data, rules, statements))
    this.setData({ phase: 'review', duplicateSource: recognitionSourceLabels[job.source || ''] || '本次识别', drafts, accounts: accountsResult.data, categories: categoriesResult.data, statements, statusText: '请核对后再写入流水' })
  },
  async compareDuplicate(event: WechatMiniprogram.BaseEvent) {
    const draft = this.data.drafts.find(item => item.id === event.currentTarget.dataset.id)
    const gateway = app.globalData.gateway
    if (!gateway || !draft?.duplicateOf) return
    this.setData({ duplicateDraft: draft, duplicateOriginal: '正在读取原记录…' })
    const candidate = this.data.drafts.find(item => item.id === draft.duplicateOf)
    const result = candidate ? { ok: true as const, data: candidate } : await gateway.transactions.get(draft.duplicateOf)
    if (this.data.duplicateDraft?.id !== draft.id) return
    const original = result.ok ? result.data : null
    this.setData({ duplicateOriginal: original
      ? [candidate ? '同批草稿' : '原流水', original.merchant, formatMoney(original.amountFen), original.occurredAt].join(' · ')
      : '原记录暂不可用，请核实后再决定是否保留两笔。' })
  },
  closeDuplicate() { this.setData({ duplicateDraft: null }) },
  async toggleDraft(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    if (!gateway || !draft || this.data.draftBusyId || this.data.confirming) return
    if (!draft.selected && draft.duplicateOf) {
      const answer = await wx.showModal({ title: '保留两笔？', content: draft.merchant + ' ' + draft.amountText + ' 可能已经记过。确认属于不同交易后再勾选。', confirmText: '保留两笔' })
      if (!answer.confirm) return
    }
    this.setData({ draftBusyId: id })
    const result = await gateway.transactionDrafts.update(this.data.jobId, id, { version: draft.version, selected: !draft.selected })
    this.setData({ draftBusyId: '' })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ duplicateDraft: null, drafts: this.data.drafts.map(item => item.id === id ? { ...item, version: result.data.version, selected: result.data.selected } : item) })
  },
  editDraft(event: WechatMiniprogram.Input) {
    const { id, field } = event.currentTarget.dataset
    const value = event.detail.value
    const amountFen = parseAmountFen(value) ?? 0
    this.setData({ drafts: this.data.drafts.map(item => item.id !== id ? item : field === 'amountFen'
      ? { ...item, amountFen, amountInput: value, amountText: formatMoney(amountFen) }
      : { ...item, merchant: value }) })
  },
  changeDraftAccount(event: WechatMiniprogram.PickerChange) {
    const id = String(event.currentTarget.dataset.id || '')
    const index = Number(event.detail.value)
    const drafts = this.data.drafts.map(item => {
      if (item.id !== id) return item
      const accountPublicId = item.accountOptions[index]?.id || ''
      return buildDraftRow({ ...item, accountPublicId, ...(item.destinationAccountPublicId === accountPublicId ? { destinationAccountPublicId: '', statementPublicId: '' } : {}) }, this.data.accounts, this.data.categories, [], this.data.statements)
    })
    this.setData({ drafts })
  },
  changeDraftDestinationAccount(event: WechatMiniprogram.PickerChange) {
    const id = String(event.currentTarget.dataset.id || '')
    const index = Number(event.detail.value)
    this.setData({ drafts: this.data.drafts.map(item => {
      if (item.id !== id) return item
      const destinationAccountPublicId = item.destinationAccountOptions[index]?.id || ''
      return buildDraftRow({ ...item, destinationAccountPublicId, statementPublicId: '' }, this.data.accounts, this.data.categories, [], this.data.statements)
    }) })
  },
  changeDraftCategory(event: WechatMiniprogram.PickerChange) {
    const id = String(event.currentTarget.dataset.id || '')
    const index = Number(event.detail.value)
    this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, categoryPublicId: item.categoryOptions[index]?.id || '', categoryLabel: item.categoryOptions[index]?.name || '请选择分类', categoryIndex: index } : item) })
  },
  changeDraftStatement(event: WechatMiniprogram.PickerChange) {
    const id = String(event.currentTarget.dataset.id || '')
    const index = Number(event.detail.value)
    this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, statementPublicId: item.statementOptions[index]?.id || '', statementLabel: item.statementOptions[index]?.name || '不关联账单', statementIndex: index } : item) })
  },
  async saveDraft(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    if (!gateway || !draft || this.data.draftBusyId) return
    const validation = draftValidationMessage(draft)
    if (validation) { wx.showToast({ title: validation, icon: 'none' }); return }
    this.setData({ draftBusyId: id })
    const result = await gateway.transactionDrafts.update(this.data.jobId, id, draftPatch(draft))
    this.setData({ draftBusyId: '' })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, ...result.data, amountText: formatMoney(result.data.amountFen), confidenceText: `${Math.round(result.data.confidence * 100)}%` } : item) })
    wx.showToast({ title: '候选流水已更新', icon: 'success' })
  },
  async confirm() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.confirming || this.data.draftBusyId) return
    const selectedDrafts = this.data.drafts.filter(item => item.selected)
    if (!selectedDrafts.length) { wx.showToast({ title: '至少选择一笔流水', icon: 'none' }); return }
    const invalid = selectedDrafts.map(draft => draftValidationMessage(draft)).find(message => message)
    if (invalid) { wx.showToast({ title: invalid, icon: 'none' }); return }
    this.setData({ confirming: true })
    const savedDrafts: DraftRow[] = []
    for (const draft of selectedDrafts) {
      const saved = await gateway.transactionDrafts.update(this.data.jobId, draft.id, draftPatch(draft))
      if (!saved.ok) {
        this.setData({ confirming: false, drafts: this.data.drafts.map(item => savedDrafts.find(current => current.id === item.id) || item) })
        if (saved.code === 'conflict') { wx.showToast({ title: '草稿已更新，请重新核对', icon: 'none' }); await this.resumeActiveJob() }
        else wx.showToast({ title: saved.message, icon: 'none' })
        return
      }
      savedDrafts.push({ ...draft, ...saved.data })
    }
    this.setData({ drafts: this.data.drafts.map(item => savedDrafts.find(saved => saved.id === item.id) || item) })
    const result = await gateway.transactionDrafts.confirm(this.data.jobId, savedDrafts.map(item => item.id))
    this.setData({ confirming: false })
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    this.clearActiveJob()
    if (this.data.jobInboxEnabled) {
      this.setData({ phase: 'choose', jobId: '', drafts: [], statusText: '' })
      wx.showToast({ title: `已记入 ${result.data.transactions.length} 笔`, icon: 'success' })
      await this.refreshInbox()
      return
    }
    this.setData({ phase: 'success', statusText: `已记入 ${result.data.transactions.length} 笔流水` })
  },
  async adoptSuggestedCategory(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    const name = draft?.suggestedCategoryName?.trim() || ''
    if (!gateway || !draft || !draft.requiresCategory || !name || this.data.draftBusyId) return
    this.setData({ draftBusyId: id })
    const kind = draft.kind === 'income' ? 'income' : 'expense'
    const existing = this.data.categories.find(category => category.kind === kind && category.name.trim().toLowerCase() === name.toLowerCase())
    const categoryResult = existing ? { ok: true as const, data: existing, requestId: 'client-existing-category' } : await gateway.categories.create({ name, kind })
    if (!categoryResult.ok) { this.setData({ draftBusyId: '' }); wx.showToast({ title: categoryResult.message, icon: 'none' }); return }
    const updated = await gateway.transactionDrafts.update(this.data.jobId, id, { version: draft.version, categoryPublicId: categoryResult.data.id })
    if (!updated.ok) { this.setData({ draftBusyId: '' }); wx.showToast({ title: updated.message, icon: 'none' }); return }
    const categories = existing ? this.data.categories : [...this.data.categories, categoryResult.data]
    const drafts = this.data.drafts.map(item => item.id === id ? buildDraftRow({ ...item, ...updated.data, categoryPublicId: categoryResult.data.id, suggestedCategoryName: '' }, this.data.accounts, categories, [], this.data.statements) : item)
    this.setData({ draftBusyId: '', categories, drafts })
    wx.showToast({ title: existing ? '已选中现有分类' : '分类已创建并选中', icon: 'success' })
  },
  async addDraftCategory(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    if (!gateway || !draft || !draft.requiresCategory || this.data.draftBusyId) return
    const modal = await wx.showModal({ title: draft.kind === 'income' ? '新增收入分类' : '新增支出分类', editable: true, placeholderText: '输入分类名称', confirmText: '新增' })
    if (!modal.confirm) return
    const name = String(modal.content || '').trim()
    if (!name) { wx.showToast({ title: '请输入分类名称', icon: 'none' }); return }
    this.setData({ draftBusyId: id })
    const created = await gateway.categories.create({ name, kind: draft.kind === 'income' ? 'income' : 'expense' })
    if (!created.ok) { this.setData({ draftBusyId: '' }); wx.showToast({ title: created.message, icon: 'none' }); return }
    const categories = [...this.data.categories, created.data]
    const drafts = this.data.drafts.map(item => item.id === id ? buildDraftRow({ ...item, categoryPublicId: created.data.id }, this.data.accounts, categories, [], this.data.statements) : item)
    this.setData({ draftBusyId: '', categories, drafts })
  },
  async cancelJob() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobId) { wx.navigateBack(); return }
    if (this.data.cancelling || this.data.confirming) return
    const answer = await wx.showModal({ title: '取消本次识别？', content: '本次凭证不会入账，其他任务不受影响。', confirmText: '确认取消' })
    if (!answer.confirm || !this.data.jobId || this.data.confirming || this.data.cancelling) return
    this.setData({ cancelling: true })
    const result = await gateway.recognitionJobs.cancel(this.data.jobId)
    if (result.ok) { recognitionPollSequence += 1; this.clearActiveJob() }
    if (result.ok && this.data.jobInboxEnabled) {
      this.setData({ cancelling: false, phase: 'choose', jobId: '', drafts: [], statusText: '' })
      await this.refreshInbox()
      return
    }
    this.setData({ cancelling: false, phase: result.ok ? 'canceled' : 'error', statusText: result.ok ? result.data.message : '', error: result.ok ? '' : result.message })
  },
  returnInbox() {
    recognitionPollSequence += 1
    this.setData({ phase: 'choose', inboxOnly: true, jobId: '', drafts: [], error: '' })
    void this.refreshInbox()
  },
  backToChoose() { this.setData({ phase: 'choose', inboxOnly: false, cameraDenied: false, error: '', clipboardError: '', statusText: '', jobId: '', drafts: [] }); if (this.data.jobInboxEnabled) void this.refreshInbox() },
  finish() {
    if (this.data.savedId) wx.navigateTo({ url: '/flows/pages/record/index?id=' + encodeURIComponent(this.data.savedId) })
    else wx.switchTab({ url: '/pages/transactions/index' })
  },
})
