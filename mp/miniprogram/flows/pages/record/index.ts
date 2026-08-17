import type { Category, Transaction, TransactionKind } from '../../../core/types'
import { formatMoney, formatShortDate } from '../../../utils/format'

const app = getApp<IAppOption>()
type RecycleRow = Transaction & { amountText: string; dateText: string }
const statusNames: Record<Transaction['status'], string> = { confirmed: '已确认', pending: '待确认', duplicate: '疑似重复' }
const kindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }

Page({
  data: {
    view: 'detail',
    loading: true,
    error: '',
    transaction: null as Transaction | null,
    amountText: '',
    amountPrefix: '-',
    amountTone: 'expense',
    statusText: '',
    kindText: '',
    dateText: '',
    filter: '全部',
    filterOptions: ['全部', '餐饮', '交通', '居住', '待确认', '疑似重复'],
    recycleItems: [] as RecycleRow[],
    restoreBusyId: '',
    categories: [] as Category[],
    categoryOptions: [] as string[],
    categoryIndex: 0,
    addingCategory: false,
    categoryName: '',
    saving: false,
    categoryRequired: true,
  },
  onLoad(query: Record<string, string>) {
    const view = query.view ?? 'detail'
    this.setData({ view })
    if (view === 'recycle') { void this.loadRecycle(); return }
    if (query.id) { void this.loadTransaction(query.id); return }
    this.setData({ loading: false })
  },
  async loadTransaction(id: string) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const [result, categoriesResult] = await Promise.all([gateway.transactions.get(id), gateway.categories.list()])
    if (!result.ok || !categoriesResult.ok) { this.setData({ loading: false, error: !result.ok ? result.message : categoriesResult.ok ? '' : categoriesResult.message }); return }
    const kind = result.data.kind || 'expense'
    const categoryRequired = kind === 'expense' || kind === 'income' || kind === 'refund'
    const categoryKind = kind === 'refund' ? 'expense' : kind
    const categories = categoriesResult.data.filter(item => item.kind === categoryKind)
    const selectedIndex = categories.findIndex(item => item.id === result.data.categoryId || item.name === result.data.category)
    this.setData({ loading: false, transaction: { ...result.data, kind }, amountText: formatMoney(result.data.amountFen), amountPrefix: kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '', amountTone: kind === 'income' || kind === 'refund' ? 'income' : kind === 'expense' ? 'expense' : 'transfer', statusText: statusNames[result.data.status], kindText: kindNames[kind], dateText: formatShortDate(result.data.occurredAt), categoryRequired, categories, categoryOptions: [...categories.map(item => item.name), '新增分类…'], categoryIndex: selectedIndex >= 0 ? selectedIndex : categories.length, addingCategory: categoryRequired && selectedIndex < 0, categoryName: categoryRequired && selectedIndex < 0 ? result.data.category : '' })
  },
  async loadRecycle() {
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const result = await gateway.transactions.trash()
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    this.setData({ loading: false, error: '', recycleItems: result.data.map(item => ({ ...item, amountText: formatMoney(item.amountFen), dateText: formatShortDate(item.occurredAt) })) })
  },
  editField(event: WechatMiniprogram.Input) { const key = event.currentTarget.dataset.key as 'merchant' | 'note'; const transaction = this.data.transaction; if (transaction) this.setData({ transaction: { ...transaction, [key]: event.detail.value } }) },
  changeCategory(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    this.setData({ categoryIndex: index, addingCategory: index === this.data.categories.length, categoryName: '' })
  },
  inputCategoryName(event: WechatMiniprogram.Input) { this.setData({ categoryName: event.detail.value }) },
  async save() {
    const gateway = app.globalData.gateway
    const transaction = this.data.transaction
    if (!gateway || !transaction || this.data.saving) return
    this.setData({ saving: true })
    let category = this.data.categories[this.data.categoryIndex]
    if (this.data.categoryRequired && this.data.addingCategory) {
      const name = this.data.categoryName.trim()
      if (!name) { this.setData({ saving: false }); wx.showToast({ title: '请输入分类名称', icon: 'none' }); return }
      const created = await gateway.categories.create({ name, kind: transaction.kind === 'income' ? 'income' : 'expense' })
      if (!created.ok) { this.setData({ saving: false }); wx.showToast({ title: created.message, icon: 'none' }); return }
      category = created.data
    }
    if (this.data.categoryRequired && !category) { this.setData({ saving: false }); wx.showToast({ title: '请选择分类', icon: 'none' }); return }
    const result = await gateway.transactions.save({ ...transaction, categoryId: category?.id, category: category?.name || '' })
    this.setData({ saving: false })
    if (result.ok) this.setData({ transaction: result.data })
    wx.showToast({ title: result.ok ? '已保存' : result.message, icon: result.ok ? 'success' : 'none' })
  },
  async remove() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.transaction) return
    const result = await gateway.transactions.remove(this.data.transaction.id)
    if (result.ok) wx.switchTab({ url: '/pages/transactions/index' }); else wx.showToast({ title: result.message, icon: 'none' })
  },
  openImport() { wx.navigateTo({ url: '/flows/pages/import/index' }) },
  chooseFilter(event: WechatMiniprogram.BaseEvent) { this.setData({ filter: event.currentTarget.dataset.label as string }) },
  applyFilter() { wx.switchTab({ url: '/pages/transactions/index' }) },
  async restore(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const version = Number(event.currentTarget.dataset.version)
    if (!gateway || !id || !Number.isInteger(version) || this.data.restoreBusyId) return
    this.setData({ restoreBusyId: id })
    const result = await gateway.transactions.restore(id, version)
    this.setData({ restoreBusyId: '' })
    if (!result.ok) { wx.showToast({ title: result.code === 'conflict' ? '这笔流水已被修改，请重新读取' : result.message, icon: 'none' }); return }
    this.setData({ recycleItems: this.data.recycleItems.filter(item => item.id !== id) })
    wx.showToast({ title: '流水已恢复', icon: 'success' })
  },
})
