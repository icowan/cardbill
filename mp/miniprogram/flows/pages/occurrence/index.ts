import type { RecurringOccurrence } from '../../../core/types'
import { formatMoney, formatShortDate } from '../../../utils/format'

const app = getApp<IAppOption>()

Page({
  data: {
    loading: true,
    unavailable: false,
    error: '',
    occurrence: null as RecurringOccurrence | null,
    accountName: '',
    categoryName: '',
    amountText: '',
    scheduledText: '',
    busy: false,
    action: '' as '' | 'confirm' | 'skip',
    resultText: '',
  },
  onLoad(query: Record<string, string>) { void this.load(query.id || '') },
  async load(id: string) {
    const gateway = app.globalData.gateway
    if (!gateway || !id) { this.setData({ loading: false, error: '没有找到周期账实例' }); return }
    const capabilities = app.globalData.store?.capabilities
    const capabilityResult = capabilities ? { ok: true as const, data: capabilities } : await gateway.capabilities.get()
    if (!capabilityResult.ok || !capabilityResult.data.recurring) { this.setData({ loading: false, unavailable: true }); return }
    const result = await gateway.recurringOccurrences.get(id)
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    const [accounts, categories] = await Promise.all([gateway.accounts.list(), gateway.categories.list()])
    this.setData({ loading: false, occurrence: result.data, amountText: formatMoney(result.data.amountFen), scheduledText: formatShortDate(result.data.scheduledAt), accountName: accounts.ok ? accounts.data.find(item => item.id === result.data.accountId)?.name || `账户 ${result.data.accountId}` : `账户 ${result.data.accountId}`, categoryName: categories.ok ? categories.data.find(item => item.id === result.data.categoryId)?.name || `分类 ${result.data.categoryId}` : `分类 ${result.data.categoryId}` })
  },
  async act(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const occurrence = this.data.occurrence
    const action = String(event.currentTarget.dataset.action || '') as 'confirm' | 'skip'
    if (!gateway || !occurrence || occurrence.status !== 'pending' || !['confirm', 'skip'].includes(action) || this.data.busy) return
    this.setData({ busy: true, action, resultText: action === 'confirm' ? '正在确认并写入账本…' : '正在跳过这个实例…' })
    const result = action === 'confirm' ? await gateway.recurringOccurrences.confirm(occurrence.id) : await gateway.recurringOccurrences.skip(occurrence.id)
    this.setData({ busy: false, action: '' })
    if (!result.ok) { this.setData({ error: result.message, resultText: '' }); return }
    this.setData({ occurrence: result.data, amountText: formatMoney(result.data.amountFen), scheduledText: formatShortDate(result.data.scheduledAt), resultText: result.data.status === 'confirmed' ? '已确认并写入账本' : result.data.status === 'skipped' ? '已跳过，未写入账本' : result.data.status })
  },
  back() { wx.navigateBack() },
})
