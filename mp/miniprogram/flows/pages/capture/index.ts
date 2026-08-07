import type { Account, Category, RecognitionCreateInput, RecognitionJob, TransactionDraft } from '../../../core/types'
import { formatMoney } from '../../../utils/format'

const app = getApp<IAppOption>()
const wait = (milliseconds: number): Promise<void> => new Promise(resolve => setTimeout(resolve, milliseconds))
type DraftRow = TransactionDraft & { amountText: string; confidenceText: string; accountLabel: string; categoryLabel: string; accountIndex: number; categoryIndex: number }

Page({
  data: {
    phase: 'choose' as 'choose' | 'manual' | 'running' | 'review' | 'success' | 'error' | 'canceled',
    recognitionEnabled: false,
    capabilitiesLoaded: false,
    loadingCapabilities: false,
    capabilityError: '',
    statusText: '',
    progress: 0,
    jobId: '',
    error: '',
    manualAmount: '',
    manualMerchant: '',
    manualAccounts: [] as string[],
    manualAccountIndex: 0,
    manualCategories: [] as Category[],
    manualCategoryOptions: [] as string[],
    manualCategoryIndex: 0,
    addingManualCategory: false,
    manualCategoryName: '',
    loadingManualAccounts: false,
    savingManual: false,
    drafts: [] as DraftRow[],
    accounts: [] as Account[],
    categories: [] as Category[],
    draftBusyId: '',
    confirming: false,
    cancelling: false,
  },
  onLoad(query: Record<string, string>) {
    if (query.mode === 'manual') this.setData({ phase: 'manual' })
    void this.loadCapabilities()
  },
  onShow() { if (this.data.phase === 'manual') void this.loadManualAccounts(); if (!this.data.capabilitiesLoaded) void this.loadCapabilities() },
  async loadCapabilities() {
    const gateway = app.globalData.gateway
    if (this.data.loadingCapabilities) return
    if (!gateway) { this.setData({ capabilitiesLoaded: true, capabilityError: '运行时尚未就绪' }); return }
    this.setData({ loadingCapabilities: true })
    const storeCapabilities = app.globalData.store?.capabilities
    if (storeCapabilities) { this.setData({ recognitionEnabled: storeCapabilities.recognition.enabled, capabilitiesLoaded: true, loadingCapabilities: false }); return }
    const result = await gateway.capabilities.get()
    this.setData(result.ok ? { recognitionEnabled: result.data.recognition.enabled, capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: '' } : { recognitionEnabled: false, capabilitiesLoaded: true, loadingCapabilities: false, capabilityError: result.message })
  },
  async chooseImage(event: WechatMiniprogram.BaseEvent) {
    const source = event.currentTarget.dataset.source as 'screenshot' | 'camera'
    try {
      const result = await wx.chooseMedia({ count: 1, mediaType: ['image'], sourceType: source === 'camera' ? ['camera'] : ['album'] })
      await this.start({ source, localPath: result.tempFiles[0]?.tempFilePath })
    } catch (_error) { this.setData({ phase: 'canceled', statusText: '已取消选择，没有创建识别任务' }) }
  },
  async chooseChatFile() {
    try { const result = await wx.chooseMessageFile({ count: 1, type: 'image' }); await this.start({ source: 'chat_file', localPath: result.tempFiles[0]?.path }) }
    catch (_error) { this.setData({ phase: 'canceled', statusText: '已取消选择聊天文件' }) }
  },
  async paste() {
    try { const result = await wx.getClipboardData(); await this.start({ source: 'clipboard', clipboardText: result.data }) }
    catch (_error) { this.setData({ phase: 'error', error: '无法读取剪贴板，请检查权限后重试' }) }
  },
  showManual() { this.setData({ phase: 'manual' }); void this.loadManualAccounts() },
  inputAmount(event: WechatMiniprogram.Input) { this.setData({ manualAmount: event.detail.value }) },
  inputMerchant(event: WechatMiniprogram.Input) { this.setData({ manualMerchant: event.detail.value }) },
  inputManualCategory(event: WechatMiniprogram.Input) { this.setData({ manualCategoryName: event.detail.value }) },
  changeManualAccount(event: WechatMiniprogram.PickerChange) { this.setData({ manualAccountIndex: Number(event.detail.value) }) },
  changeManualCategory(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    this.setData({ manualCategoryIndex: index, addingManualCategory: index === this.data.manualCategories.length, manualCategoryName: '' })
  },
  async loadManualAccounts() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.loadingManualAccounts) return
    this.setData({ loadingManualAccounts: true, error: '' })
    const [accountsResult, categoriesResult] = await Promise.all([gateway.accounts.list(), gateway.categories.list()])
    if (!accountsResult.ok || !categoriesResult.ok) { this.setData({ loadingManualAccounts: false, error: !accountsResult.ok ? accountsResult.message : categoriesResult.ok ? '' : categoriesResult.message }); return }
    const categories = categoriesResult.data.filter(item => item.kind === 'expense')
    this.setData({ loadingManualAccounts: false, error: '', manualAccounts: accountsResult.data.map(item => item.name), manualAccountIndex: 0, manualCategories: categories, manualCategoryOptions: [...categories.map(item => item.name), '新增分类…'], manualCategoryIndex: 0, addingManualCategory: categories.length === 0 })
  },
  retryManual() { void this.loadManualAccounts() },
  openAccountSetup() { wx.navigateTo({ url: '/flows/pages/account/index?view=account-edit' }) },
  async saveManual() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.savingManual) return
    const amountFen = Math.round(Number(this.data.manualAmount) * 100)
    const accountName = this.data.manualAccounts[this.data.manualAccountIndex]
    if (!Number.isFinite(amountFen) || amountFen <= 0 || !this.data.manualMerchant.trim() || !accountName) {
      this.setData({ phase: 'error', error: '请填写金额、用途，并选择一个账户' })
      return
    }
    this.setData({ savingManual: true })
    let category = this.data.manualCategories[this.data.manualCategoryIndex]
    if (this.data.addingManualCategory) {
      const name = this.data.manualCategoryName.trim()
      if (!name) { this.setData({ savingManual: false }); wx.showToast({ title: '请输入分类名称', icon: 'none' }); return }
      const created = await gateway.categories.create({ name, kind: 'expense' })
      if (!created.ok) { this.setData({ savingManual: false, phase: 'error', error: created.message }); return }
      category = created.data
    }
    if (!category) { this.setData({ savingManual: false }); wx.showToast({ title: '请选择分类', icon: 'none' }); return }
    const result = await gateway.transactions.save({ merchant: this.data.manualMerchant.trim(), categoryId: category.id, category: category.name, amountFen, accountName, occurredAt: new Date().toISOString(), status: 'confirmed', kind: 'expense' })
    if (!result.ok) { this.setData({ savingManual: false, phase: 'error', error: result.message }); return }
    this.setData({ savingManual: false, phase: 'success', statusText: '这笔已经记到账里' })
  },
  async start(input: RecognitionCreateInput) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    if (!this.data.recognitionEnabled) { this.setData({ phase: 'error', error: this.data.capabilityError || '服务端未开启凭证识别，请改用手动记账' }); return }
    if (input.localPath === '') { this.setData({ phase: 'error', error: '没有读取到所选文件，请重试' }); return }
    this.setData({ phase: 'running', statusText: '正在创建识别任务', progress: 0, error: '' })
    const created = await gateway.recognitionJobs.create(input)
    if (!created.ok) { this.setData({ phase: 'error', error: created.message }); return }
    this.setData({ jobId: created.data.id, progress: created.data.progress, statusText: created.data.message })
    await this.poll(created.data)
  },
  async poll(initial: RecognitionJob) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    let job = initial
    for (let index = 0; index < 30 && !['needs_review', 'completed', 'succeeded', 'failed', 'cancelled', 'canceled'].includes(job.status); index += 1) {
      await wait(800)
      const result = await gateway.recognitionJobs.get(job.id)
      if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
      job = result.data
      this.setData({ progress: job.progress, statusText: job.message })
    }
    if (job.status === 'needs_review' || (job.status === 'completed' && job.drafts.length > 0)) { await this.loadDraftReferences(job); return }
    if (job.status === 'completed' || job.status === 'succeeded') { this.setData({ phase: 'success', statusText: job.message }); return }
    if (job.status === 'cancelled' || job.status === 'canceled') { this.setData({ phase: 'canceled', statusText: job.message }); return }
    if (job.status === 'failed') { this.setData({ phase: 'error', error: job.errorMessage || job.message }); return }
    this.setData({ phase: 'error', error: '识别任务处理时间较长，请稍后重新打开查看状态' })
  },
  async loadDraftReferences(job: RecognitionJob) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const [accountsResult, categoriesResult] = await Promise.all([gateway.accounts.list(), gateway.categories.list()])
    if (!accountsResult.ok) { this.setData({ phase: 'error', error: accountsResult.message }); return }
    if (!categoriesResult.ok) { this.setData({ phase: 'error', error: categoriesResult.message }); return }
    const drafts = job.drafts.map(item => ({ ...item, amountText: formatMoney(item.amountFen), confidenceText: `${Math.round(item.confidence * 100)}%`, accountLabel: accountsResult.data.find(account => account.id === item.accountPublicId)?.name || (item.accountPublicId ? '账户待确认' : '未选择账户'), categoryLabel: categoriesResult.data.find(category => category.id === item.categoryPublicId)?.name || (item.categoryPublicId ? '分类待确认' : '未选择分类'), accountIndex: Math.max(0, accountsResult.data.findIndex(account => account.id === item.accountPublicId)), categoryIndex: Math.max(0, categoriesResult.data.findIndex(category => category.id === item.categoryPublicId)) }))
    this.setData({ phase: 'review', drafts, accounts: accountsResult.data, categories: categoriesResult.data, statusText: '请核对后再写入流水' })
  },
  async toggleDraft(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    if (!gateway || !draft || this.data.draftBusyId) return
    this.setData({ draftBusyId: id })
    const result = await gateway.transactionDrafts.update(this.data.jobId, id, { version: draft.version, selected: !draft.selected })
    this.setData({ draftBusyId: '' })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, ...result.data, amountText: formatMoney(result.data.amountFen), confidenceText: `${Math.round(result.data.confidence * 100)}%`, accountLabel: item.accountLabel, categoryLabel: item.categoryLabel } : item) })
  },
  editDraft(event: WechatMiniprogram.Input) { const id = String(event.currentTarget.dataset.id || ''); const field = event.currentTarget.dataset.field as 'merchant' | 'amountFen'; const amountFen = Math.round(Number(event.detail.value) * 100); const value: string | number = field === 'amountFen' ? amountFen : event.detail.value; this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, [field]: value, ...(field === 'amountFen' ? { amountText: formatMoney(amountFen) } : {}) } : item) }) },
  changeDraftAccount(event: WechatMiniprogram.PickerChange) { const id = String(event.currentTarget.dataset.id || ''); const index = Number(event.detail.value); const account = this.data.accounts[index]; if (!account) return; this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, accountPublicId: account.id, accountLabel: account.name, accountIndex: index } : item) }) },
  changeDraftCategory(event: WechatMiniprogram.PickerChange) { const id = String(event.currentTarget.dataset.id || ''); const index = Number(event.detail.value); const category = this.data.categories[index]; if (!category) return; this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, categoryPublicId: category.id, categoryLabel: category.name, categoryIndex: index } : item) }) },
  async saveDraft(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const draft = this.data.drafts.find(item => item.id === id)
    if (!gateway || !draft || this.data.draftBusyId) return
    if (!draft.merchant.trim() || !Number.isInteger(draft.amountFen) || draft.amountFen <= 0 || !draft.accountPublicId || !draft.occurredAt) { wx.showToast({ title: '请补全商户、金额、时间和账户', icon: 'none' }); return }
    this.setData({ draftBusyId: id })
    const result = await gateway.transactionDrafts.update(this.data.jobId, id, { version: draft.version, merchant: draft.merchant.trim(), amountFen: draft.amountFen, occurredAt: draft.occurredAt, accountPublicId: draft.accountPublicId, categoryPublicId: draft.categoryPublicId || '' })
    this.setData({ draftBusyId: '' })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, ...result.data, amountText: formatMoney(result.data.amountFen), confidenceText: `${Math.round(result.data.confidence * 100)}%` } : item) })
    wx.showToast({ title: '候选流水已更新', icon: 'success' })
  },
  async confirm() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.confirming || this.data.draftBusyId) return
    const selected = this.data.drafts.filter(item => item.selected).map(item => item.id)
    if (!selected.length) { wx.showToast({ title: '至少选择一笔流水', icon: 'none' }); return }
    this.setData({ confirming: true })
    const result = await gateway.transactionDrafts.confirm(this.data.jobId, selected)
    this.setData({ confirming: false })
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    this.setData({ phase: 'success', statusText: `已记入 ${result.data.transactions.length} 笔流水` })
  },
  async cancelJob() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobId) { wx.navigateBack(); return }
    if (this.data.cancelling) return
    this.setData({ cancelling: true })
    const result = await gateway.recognitionJobs.cancel(this.data.jobId)
    this.setData({ cancelling: false, phase: result.ok ? 'canceled' : 'error', statusText: result.ok ? result.data.message : '', error: result.ok ? '' : result.message })
  },
  backToChoose() { this.setData({ phase: 'choose', error: '', statusText: '' }) },
  finish() { wx.switchTab({ url: '/pages/transactions/index' }) },
})
