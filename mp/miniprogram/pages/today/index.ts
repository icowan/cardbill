import type { HomeSnapshot, TransactionKind } from '../../core/types'
import { getEnvironment } from '../../core/runtime'
import { categoryIcon, formatMoney } from '../../utils/format'
import { dayText, ledgerTime } from '../transactions/ledger'

const app = getApp<IAppOption>()
const transactionKindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }

function recentEntries(snapshot: HomeSnapshot) {
  const today = ledgerTime().slice(0, 10)
  return snapshot.recentTransactions.slice(0, 3).map(item => {
    const kind = item.kind || 'expense'
    const date = ledgerTime(Date.parse(item.occurredAt))
    const dateText = (date.startsWith(today) ? '今天' : dayText(date)) + ' ' + date.slice(11, 16)
    return { id: item.id, merchant: item.merchant, category: item.category, kindText: transactionKindNames[kind],
      amountText: formatMoney(item.amountFen), amountPrefix: kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '',
      amountTone: kind === 'income' || kind === 'refund' ? 'income' : kind === 'expense' ? 'expense' : 'transfer',
      dateText, icon: categoryIcon(item.merchant + (item.category || transactionKindNames[kind])) }
  })
}

function breakdown(safe: HomeSnapshot['safeToSpend']) {
  const spend = safe.monthlySpentFen ?? (safe.incomeFen - safe.fixedCostsFen - safe.goalContributionFen - safe.cardRepaymentsFen - safe.amountFen)
  return [
    { label: '月收入', text: formatMoney(safe.incomeFen), tone: 'muted' },
    { label: '固定支出', text: formatMoney(-safe.fixedCostsFen), tone: 'blue' },
    { label: '储蓄目标', text: formatMoney(-safe.goalContributionFen), tone: 'violet' },
    { label: '本月净支出', text: formatMoney(-spend), tone: 'amber' },
    { label: '本月到期的期初欠款', text: formatMoney(-safe.cardRepaymentsFen), tone: 'orange' },
    { label: '剩余可安排', text: formatMoney(safe.amountFen), tone: 'green' },
  ]
}

Page({
  data: {
    loading: true, error: '', needsLogin: false, canConfigureApi: false,
    bookName: '我的账本', bookId: '', writable: false, hiddenAmount: false, showDetails: false,
    amountText: '', safeStatus: '', weekSpentText: '', recognitionReviewCount: 0,
    tasks: [] as HomeSnapshot['tasks'], recent: [] as ReturnType<typeof recentEntries>,
    breakdown: [] as ReturnType<typeof breakdown>,
  },
  sequence: 0,
  onLoad() { this.setData({ canConfigureApi: getEnvironment() !== 'release' }) },
  onShow() { void this.load() },
  onPageScroll(event) { this.selectComponent('#today-nav')?.setScrolled(event.scrollTop > 110) },
  onHide() { this.sequence++; this.setData({ showDetails: false }) },
  async load() {
    const seq = ++this.sequence
    if (!app.globalData.store?.ready) {
      try { await app.globalData.runtimeReady }
      catch { this.setData({ loading: false, error: app.globalData.bootstrapError || '请检查服务地址后重试' }); return }
    }
    const { store, gateway } = app.globalData
    if (seq !== this.sequence) return
    if (!store?.ready || !gateway) { this.setData({ loading: false, error: '暂时无法连接明账服务' }); return }
    if (store.requiresLogin || store.requiresPrivacyConsent) {
      this.setData({ loading: false, needsLogin: true, error: '', bookName: '我的账本', bookId: '', tasks: [], recent: [], breakdown: [] })
      return
    }
    if (store.requiresOnboarding) { app.routeFromStore(); return }
    const bookId = store.currentBookId
    if (!bookId) { this.setData({ loading: false, error: store.error || '请先创建账本' }); return }
    const user = store.session?.accountId
    this.setData({ loading: bookId !== this.data.bookId, needsLogin: false, error: '', hiddenAmount: !!store.amountsHidden })
    const inboxEnabled = store.capabilities?.recognition?.jobInbox && store.currentBook?.role !== 'viewer'
    const [result, inbox] = await Promise.all([
      gateway.homeSnapshot.get(bookId),
      inboxEnabled ? gateway.recognitionJobs.list({ statuses: ['needs_review'], limit: 50 }) : null,
    ])
    if (seq !== this.sequence || store !== app.globalData.store || store.currentBookId !== bookId || user !== store.session?.accountId) return
    if (!result.ok || result.data.book.id !== bookId) {
      this.setData({ loading: false, error: result.ok ? '请选择正确的账本' : result.message, needsLogin: !result.ok && result.code === 'unauthorized' })
      return
    }
    const snapshot = result.data
    const safe = snapshot.safeToSpend
    const recognitionReviewCount = inbox?.ok ? inbox.data.length : 0
    const tasks = snapshot.tasks.filter(t => t.id !== 'recognition-inbox' && (snapshot.book.role !== 'viewer' || t.id !== 'complete-baseline'))
    if (recognitionReviewCount) tasks.unshift({ id: 'recognition-inbox', title: '确认 ' + recognitionReviewCount + ' 个识别结果', detail: '', tone: 'warning', route: '/flows/pages/capture/index' })
    this.setData({
      loading: false, bookName: snapshot.book.name, bookId, writable: snapshot.book.role !== 'viewer',
      safeStatus: safe.status, amountText: formatMoney(safe.amountFen), weekSpentText: formatMoney(snapshot.weeklySpentFen),
      tasks, recognitionReviewCount, recent: recentEntries(snapshot), breakdown: breakdown(safe),
    })
  },
  selectBook() {
    if (this.data.needsLogin) { this.login(); return }
    wx.navigateTo({ url: '/flows/pages/family/index?view=books' })
  },
  togglePrivacy() {
    const store = app.globalData.store
    if (!store) return
    store.toggleAmounts()
    this.setData({ hiddenAmount: store.amountsHidden })
  },
  explain() {
    if (this.data.hiddenAmount) { this.togglePrivacy(); return }
    if (this.data.safeStatus === 'ready') this.setData({ showDetails: true })
    else this.editBaseline()
  },
  editBaseline() {
    if (this.data.writable) wx.navigateTo({ url: '/flows/pages/onboarding/index?mode=baseline' })
    else wx.showToast({ title: '请联系账本所有者补充收入', icon: 'none' })
  },
  closeDetails() { this.setData({ showDetails: false }) },
  allRecords() { wx.switchTab({ url: '/pages/transactions/index' }) },
  openManual() { if (this.data.writable) wx.navigateTo({ url: '/flows/pages/capture/index?mode=manual' }) },
  openCapture() { if (this.data.writable) wx.navigateTo({ url: '/flows/pages/capture/index' }) },
  openSettings() {
    if (this.data.needsLogin) { this.login(); return }
    wx.navigateTo({ url: '/flows/pages/settings/index' })
  },
  openServerConfig() { if (this.data.canConfigureApi) wx.navigateTo({ url: '/flows/pages/dev/index' }) },
  openTask(event: WechatMiniprogram.BaseEvent) {
    const task = this.data.tasks.find(t => t.id === event.currentTarget.dataset.id)
    if (!task) return
    if (task.id === 'complete-baseline') { this.editBaseline(); return }
    if (task.id === 'recognition-inbox') { wx.navigateTo({url: '/flows/pages/capture/index?mode=inbox'}); return }
    if (task.route === '/flows/pages/account/index?view=statement') { wx.navigateTo({ url: '/flows/pages/account/index?view=liabilities' }); return }
    wx.navigateTo({ url: task.route })
  },
  openTransaction(event: WechatMiniprogram.CustomEvent<{ id: string }>) {
    wx.navigateTo({ url: '/flows/pages/record/index?id=' + encodeURIComponent(event.detail.id) })
  },
  login() { wx.navigateTo({ url: '/auth/pages/login/index' }) },
  async retry() {
    this.setData({ loading: true, error: '' })
    if (!app.globalData.store?.ready) {
      try { await app.initializeRuntime() }
      catch { this.setData({ loading: false, error: '服务连接失败，请检查连接设置' }) }
      return
    }
    if (!app.globalData.store.currentBookId) await app.globalData.store.bootstrap()
    await this.load()
  },
})
