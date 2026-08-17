import type { Capabilities, RecurringOccurrence, TimelineEvent, Transaction, TransactionKind } from '../../core/types'
import { formatMoney, formatShortDate } from '../../utils/format'

const app = getApp<IAppOption>()
type OccurrenceRow = RecurringOccurrence & { scheduledText: string; amountText: string; amountPrefix: string; accountText: string; categoryText: string; statusText: string }
type CalendarRow = TimelineEvent & { amountText: string; amountPrefix: string; amountTone: string; typeText: string }
type TransactionRow = Transaction & { amountText: string; amountPrefix: string; amountTone: string; dateText: string; statusText: string; kindText: string }
const eventTypeNames: Record<string, string> = { transaction: '流水', recurring_occurrence: '周期账', credit_card_statement: '信用卡账单', credit_card_repayment: '信用卡还款', liability: '贷款还款' }
const transactionKindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }
const transactionStatusNames: Record<Transaction['status'], string> = { confirmed: '已确认', pending: '待确认', duplicate: '疑似重复' }
let transactionRequestSequence = 0

function transactionRow(item: Transaction): TransactionRow {
  const kind = item.kind || 'expense'
  return { ...item, kind, amountText: formatMoney(item.amountFen), amountPrefix: kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '', amountTone: kind === 'income' || kind === 'refund' ? 'income' : kind === 'expense' ? 'expense' : 'transfer', dateText: formatShortDate(item.occurredAt), statusText: transactionStatusNames[item.status], kindText: transactionKindNames[kind] }
}

function calendarRow(item: TimelineEvent): CalendarRow {
  const kind = (item.kind || 'expense') as TransactionKind
  const transaction = item.type === 'transaction' && kind in transactionKindNames
  return { ...item, amountText: formatMoney(item.amountFen), amountPrefix: transaction ? kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '' : '', amountTone: transaction ? kind === 'income' || kind === 'refund' ? 'income' : kind === 'expense' ? 'expense' : 'transfer' : 'expense', typeText: transaction ? transactionKindNames[kind] : eventTypeNames[item.type] ?? '资金事件' }
}

function currentMonth(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

Page({
  data: {
    loading: true,
    error: '',
    needsLogin: false,
    active: 'all',
    capabilities: null as Capabilities | null,
    tabs: [{ key: 'all', label: '流水' }] as Array<{ key: string; label: string }>,
    items: [] as TransactionRow[],
    occurrences: [] as OccurrenceRow[],
    calendarItems: [] as CalendarRow[],
    occurrenceBusyId: '',
    occurrenceError: '',
    occurrenceSuccess: '',
    refreshError: '',
    nextCursor: '',
    loadingMore: false,
  },
  onShow() { void this.load() },
  async capabilityState(gateway: NonNullable<IAppOption['globalData']['gateway']>): Promise<Capabilities | null> {
    const current = app.globalData.store?.capabilities
    if (current) return current
    const result = await gateway.capabilities.get()
    return result.ok ? result.data : null
  },
  async load() {
    if (!app.globalData.store?.ready) {
      try {
        await app.globalData.runtimeReady
      } catch (_error) {
        this.setData({ loading: false, error: '运行时尚未就绪', needsLogin: false })
        return
      }
    }
    const store = app.globalData.store
    if (store?.requiresLogin || store?.requiresPrivacyConsent) { this.setData({ loading: false, error: '', needsLogin: true }); return }
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const requestSequence = ++transactionRequestSequence
    const capabilities = await this.capabilityState(gateway)
    if (requestSequence !== transactionRequestSequence) return
    const tabs = [{ key: 'all', label: '流水' }, ...(capabilities?.recurring ? [{ key: 'pending', label: '待确认' }, { key: 'recurring', label: '周期账' }] : []), ...(capabilities?.timeline ? [{ key: 'calendar', label: '日历' }] : [])]
    const active = tabs.some(tab => tab.key === this.data.active) ? this.data.active : 'all'
    const showInitialLoading = active !== 'all' || !this.data.items.length
    this.setData({ capabilities, tabs, active, loading: showInitialLoading, error: '', refreshError: '', occurrenceError: '', occurrenceSuccess: '' })
    if (active === 'pending') { await this.loadOccurrences(gateway, requestSequence); return }
    if (active === 'calendar') { await this.loadCalendar(gateway, requestSequence); return }
    if (active === 'recurring') { this.setData({ loading: false, items: [], calendarItems: [], occurrences: [] }); return }
    const result = await gateway.transactions.list()
    if (requestSequence !== transactionRequestSequence) return
    if (!result.ok) {
      this.setData(this.data.items.length ? { loading: false, refreshError: result.message } : { loading: false, error: result.message })
      return
    }
    this.setData({ loading: false, error: '', refreshError: '', items: result.data.items.map(transactionRow), nextCursor: result.data.nextCursor || '', calendarItems: [], occurrences: [] })
  },
  async loadOccurrences(gateway: NonNullable<IAppOption['globalData']['gateway']>, requestSequence: number) {
    const [result, accounts, categories] = await Promise.all([gateway.recurringOccurrences.list('pending'), gateway.accounts.list(), gateway.categories.list()])
    if (requestSequence !== transactionRequestSequence) return
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    const accountNames = accounts.ok ? new Map(accounts.data.map(item => [item.id, item.name])) : new Map<string, string>()
    const categoryNames = categories.ok ? new Map(categories.data.map(item => [item.id, item.name])) : new Map<string, string>()
    this.setData({ loading: false, error: '', items: [], nextCursor: '', calendarItems: [], occurrences: result.data.map(item => ({ ...item, scheduledText: formatShortDate(item.scheduledAt), amountText: formatMoney(item.amountFen), amountPrefix: item.kind === 'income' ? '+' : '-', accountText: accountNames.get(item.accountId) ?? `账户 ${item.accountId}`, categoryText: categoryNames.get(item.categoryId) ?? `分类 ${item.categoryId}`, statusText: item.status === 'pending' ? '待确认' : item.status === 'confirmed' ? '已确认' : item.status === 'skipped' ? '已跳过' : item.status })) })
  },
  async loadCalendar(gateway: NonNullable<IAppOption['globalData']['gateway']>, requestSequence: number) {
    const result = await gateway.calendar.list(currentMonth())
    if (requestSequence !== transactionRequestSequence) return
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    this.setData({ loading: false, error: '', items: [], nextCursor: '', occurrences: [], calendarItems: result.data.items.map(calendarRow) })
  },
  switchView(event: WechatMiniprogram.BaseEvent) {
    const active = String(event.currentTarget.dataset.key || 'all')
    if (active === 'recurring') { wx.navigateTo({ url: '/flows/pages/rules/index?view=recurring' }); return }
    this.setData({ active, loading: true })
    void this.load()
  },
  retryTransactions() { void this.load() },
  gotoLogin() { wx.navigateTo({ url: '/auth/pages/login/index' }) },
  async loadMore() {
    const gateway = app.globalData.gateway
    const cursor = this.data.nextCursor
    if (!gateway || this.data.active !== 'all' || !cursor || this.data.loadingMore) return
    const requestSequence = ++transactionRequestSequence
    this.setData({ loadingMore: true, refreshError: '' })
    const result = await gateway.transactions.list({ cursor })
    if (requestSequence !== transactionRequestSequence) return
    if (!result.ok) { this.setData({ loadingMore: false, refreshError: result.message }); return }
    const known = new Set(this.data.items.map(item => item.id))
    const additional = result.data.items.filter(item => !known.has(item.id)).map(transactionRow)
    this.setData({ loadingMore: false, items: [...this.data.items, ...additional], nextCursor: result.data.nextCursor || '' })
  },
  async actOccurrence(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const occurrenceId = String(event.currentTarget.dataset.id || '')
    const action = String(event.currentTarget.dataset.action || '') as 'confirm' | 'skip'
    const occurrence = this.data.occurrences.find(item => item.id === occurrenceId)
    if (!gateway || !occurrence || occurrence.status !== 'pending' || !['confirm', 'skip'].includes(action) || this.data.occurrenceBusyId) return
    this.setData({ occurrenceBusyId: occurrenceId, occurrenceError: '', occurrenceSuccess: action === 'confirm' ? '正在确认并写入账本…' : '正在跳过这个实例…' })
    const result = action === 'confirm' ? await gateway.recurringOccurrences.confirm(occurrenceId) : await gateway.recurringOccurrences.skip(occurrenceId)
    this.setData({ occurrenceBusyId: '' })
    if (!result.ok) { this.setData({ occurrenceError: result.message, occurrenceSuccess: '' }); return }
    const statusText = result.data.status === 'confirmed' ? '已确认并写入账本' : result.data.status === 'skipped' ? '已跳过，未写入账本' : result.data.status
    this.setData({ occurrenceSuccess: statusText, occurrences: this.data.occurrences.map(item => item.id === occurrenceId ? { ...item, ...result.data, statusText } : item) })
  },
  openRecord(event: WechatMiniprogram.BaseEvent) { wx.navigateTo({ url: `/flows/pages/record/index?id=${event.currentTarget.dataset.id as string}` }) },
  openRules() { wx.navigateTo({ url: '/flows/pages/rules/index?view=recurring' }) },
  openOccurrence(event: WechatMiniprogram.BaseEvent) { const id = String(event.currentTarget.dataset.id || ''); if (id) wx.navigateTo({ url: `/flows/pages/occurrence/index?id=${encodeURIComponent(id)}` }) },
  openImport() { wx.navigateTo({ url: '/flows/pages/import/index' }) },
  openRecycle() { wx.navigateTo({ url: '/flows/pages/record/index?view=recycle' }) },
  openFilter() { wx.navigateTo({ url: '/flows/pages/record/index?view=filter' }) },
  openCapture() { wx.navigateTo({ url: '/flows/pages/capture/index' }) },
})
