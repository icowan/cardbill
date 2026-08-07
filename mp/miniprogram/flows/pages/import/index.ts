import type { Account, Capabilities, Category, ImportCreateInput, ImportDraft, ImportJob, ImportMapping, ImportPreview, ImportSource } from '../../../core/types'
import { formatMoney, formatShortDate } from '../../../utils/format'

const app = getApp<IAppOption>()
const wait = (milliseconds: number): Promise<void> => new Promise(resolve => setTimeout(resolve, milliseconds))
type DraftRow = ImportDraft & { amountText: string; dateText: string; accountLabel: string; categoryLabel: string }

const emptyMapping = (): ImportMapping => ({ occurredAt: '', signedAmount: '', income: '', outcome: '', merchant: '', description: '', externalId: '', account: '', category: '', currency: '', sourceCurrency: '', amountUnit: 'yuan', delimiter: '', direction: '' })

Page({
  data: {
    phase: 'choose' as 'choose' | 'configure' | 'running' | 'review' | 'success' | 'error' | 'canceled',
    capabilities: null as Capabilities | null,
    loading: true,
    error: '',
    filePath: '',
    fileName: '',
    fileExtension: '',
    sourceOptions: ['自动识别', '微信账单', '支付宝账单', '通用文件'],
    sourceValues: ['auto', 'wechat', 'alipay', 'generic'] as ImportSource[],
    sourceIndex: 0,
    sourceCurrency: 'CNY',
    amountUnitOptions: ['元', '分'],
    accounts: [] as Account[],
    categories: [] as Category[],
    accountIndex: 0,
    categoryIndex: 0,
    mapping: emptyMapping(),
    job: null as ImportJob | null,
    jobId: '',
    progress: 0,
    statusText: '',
    drafts: [] as DraftRow[],
    rowErrors: [] as ImportPreview['rowErrors'],
    stats: null as ImportPreview['stats'] | null,
    mappingBusy: false,
    confirming: false,
    cancelling: false,
  },
  onLoad() { void this.load() },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const storeCapabilities = app.globalData.store?.capabilities
    const [capabilityResult, accountsResult, categoriesResult] = await Promise.all([storeCapabilities ? Promise.resolve({ ok: true as const, data: storeCapabilities, requestId: 'store-capabilities' }) : gateway.capabilities.get(), gateway.accounts.list(), gateway.categories.list()])
    if (!capabilityResult.ok) { this.setData({ loading: false, error: capabilityResult.message }); return }
    if (!accountsResult.ok) { this.setData({ loading: false, error: accountsResult.message }); return }
    if (!categoriesResult.ok) { this.setData({ loading: false, error: categoriesResult.message }); return }
    this.setData({ loading: false, capabilities: capabilityResult.data, accounts: accountsResult.data, categories: categoriesResult.data, accountIndex: 0, categoryIndex: 0 })
  },
  extensionEnabled(extension: string): boolean {
    const capabilities = this.data.capabilities
    return Boolean(capabilities && ((extension === 'csv' && capabilities.import.csv) || (extension === 'xlsx' && capabilities.import.xlsx) || (extension === 'pdf' && capabilities.import.pdf)))
  },
  allowedExtensions(): string[] { return ['csv', 'xlsx', 'pdf'].filter(extension => this.extensionEnabled(extension)) },
  async chooseFile() {
    const extensions = this.allowedExtensions()
    if (!extensions.length) { this.setData({ phase: 'error', error: '服务端尚未开启可用的账单导入格式' }); return }
    try {
      const result = await wx.chooseMessageFile({ count: 1, type: 'file', extension: extensions })
      const file = result.tempFiles[0]
      const fileName = file?.name || ''
      const filePath = file?.path || ''
      const fileExtension = fileName.toLowerCase().split('.').pop() || ''
      if (!filePath || !this.extensionEnabled(fileExtension)) { this.setData({ phase: 'error', error: '该文件格式当前不可用，请重新选择' }); return }
      this.setData({ phase: 'configure', filePath, fileName, fileExtension, error: '', mapping: emptyMapping() })
    } catch (_error) { this.setData({ phase: 'canceled', error: '', statusText: '已取消选择账单文件' }) }
  },
  changeSource(event: WechatMiniprogram.PickerChange) { this.setData({ sourceIndex: Number(event.detail.value) }) },
  changeAccount(event: WechatMiniprogram.PickerChange) { this.setData({ accountIndex: Number(event.detail.value) }) },
  changeCategory(event: WechatMiniprogram.PickerChange) { this.setData({ categoryIndex: Number(event.detail.value) }) },
  inputCurrency(event: WechatMiniprogram.Input) { this.setData({ sourceCurrency: event.detail.value }) },
  inputMapping(event: WechatMiniprogram.Input) { const field = event.currentTarget.dataset.field as keyof ImportMapping; this.setData({ mapping: { ...this.data.mapping, [field]: event.detail.value } }) },
  changeAmountUnit(event: WechatMiniprogram.PickerChange) { const value = Number(event.detail.value) === 0 ? 'yuan' : 'fen'; this.setData({ mapping: { ...this.data.mapping, amountUnit: value } }) },
  async startImport() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.filePath || this.data.mappingBusy) return
    const account = this.data.accounts[this.data.accountIndex]
    const category = this.data.categories[this.data.categoryIndex]
    const input: ImportCreateInput = { localPath: this.data.filePath, fileName: this.data.fileName, source: this.data.sourceValues[this.data.sourceIndex], mapping: this.data.mapping, defaultAccountId: account?.id, defaultCategoryId: category?.id, sourceCurrency: this.data.sourceCurrency.trim() || 'CNY' }
    this.setData({ phase: 'running', statusText: '正在上传账单文件', progress: 0, error: '' })
    const result = await gateway.imports.create(input)
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    this.setData({ job: result.data, jobId: result.data.id, progress: result.data.progress, statusText: this.jobMessage(result.data) })
    await this.poll(result.data)
  },
  jobMessage(job: ImportJob): string { return job.errorMessage || (job.status === 'needs_review' ? '文件已解析，请检查草稿' : job.status === 'completed' ? '导入已完成' : job.status === 'failed' ? '导入失败，请检查文件或映射' : job.status === 'cancelled' ? '导入已取消，未写入流水' : job.status === 'queued' ? '已进入导入队列' : '正在解析账单') },
  async poll(initial: ImportJob) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    let job = initial
    for (let index = 0; index < 30 && !['needs_review', 'completed', 'failed', 'cancelled'].includes(job.status); index += 1) {
      await wait(800)
      const result = await gateway.imports.get(job.id)
      if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
      job = result.data
      this.setData({ job, progress: job.progress, statusText: this.jobMessage(job) })
    }
    if (job.status === 'needs_review' || job.status === 'completed') { await this.loadPreview(job); return }
    if (job.status === 'cancelled') { this.setData({ phase: 'canceled', statusText: this.jobMessage(job) }); return }
    if (job.status === 'failed') { this.setData({ phase: 'error', error: this.jobMessage(job) }); return }
    this.setData({ phase: 'error', error: '导入任务处理时间较长，请稍后重新打开查看状态' })
  },
  async loadPreview(job: ImportJob) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const result = await gateway.imports.preview(job.id)
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    const drafts = result.data.drafts.map(item => ({ ...item, amountText: formatMoney(item.amountFen), dateText: item.occurredAt ? formatShortDate(item.occurredAt) : '日期待确认', accountLabel: this.data.accounts.find(account => account.id === item.accountId)?.name || '使用默认账户', categoryLabel: this.data.categories.find(category => category.id === item.categoryId)?.name || '使用默认分类' }))
    this.setData({ phase: 'review', job, drafts, rowErrors: result.data.rowErrors, stats: result.data.stats, statusText: '请检查重复项和失败行，再确认写入' })
  },
  toggleDraft(event: WechatMiniprogram.BaseEvent) { const id = String(event.currentTarget.dataset.id || ''); this.setData({ drafts: this.data.drafts.map(item => item.id === id ? { ...item, selected: !item.selected } : item) }) },
  async reapplyMapping() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobId || this.data.mappingBusy) return
    const account = this.data.accounts[this.data.accountIndex]
    const category = this.data.categories[this.data.categoryIndex]
    this.setData({ mappingBusy: true })
    const result = await gateway.imports.updateMapping(this.data.jobId, { source: this.data.sourceValues[this.data.sourceIndex], defaultAccountId: account?.id, defaultCategoryId: category?.id, sourceCurrency: this.data.sourceCurrency.trim() || 'CNY', mapping: this.data.mapping })
    this.setData({ mappingBusy: false })
    if (!result.ok) { wx.showToast({ title: result.code === 'conflict' ? '任务已开始处理，映射不能再改' : result.message, icon: 'none' }); return }
    await this.loadPreview(result.data.job)
  },
  async confirm() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobId || this.data.confirming) return
    const draftIds = this.data.drafts.filter(item => item.selected).map(item => item.id)
    if (!draftIds.length) { wx.showToast({ title: '至少选择一笔草稿', icon: 'none' }); return }
    this.setData({ confirming: true })
    const result = await gateway.imports.confirm(this.data.jobId, draftIds)
    this.setData({ confirming: false })
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    this.setData({ phase: 'success', statusText: `已写入 ${result.data.imported} 笔，跳过 ${result.data.skipped} 笔，失败 ${result.data.failed} 笔` })
  },
  async cancelJob() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.jobId || this.data.cancelling) return
    this.setData({ cancelling: true })
    const result = await gateway.imports.cancel(this.data.jobId)
    this.setData({ cancelling: false })
    if (!result.ok) { this.setData({ phase: 'error', error: result.message }); return }
    this.setData({ phase: 'canceled', statusText: this.jobMessage(result.data) })
  },
  backToChoose() { this.setData({ phase: 'choose', filePath: '', fileName: '', error: '', statusText: '' }) },
  finish() { wx.switchTab({ url: '/pages/transactions/index' }) },
})
