import type { HomeSnapshot, TransactionKind } from '../../core/types'
import { getEnvironment } from '../../core/runtime'
import { formatMoney, formatShortDate } from '../../utils/format'

const app = getApp<IAppOption>()
const transactionKindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }

Page({
  data: {
    loading: true,
    error: '',
    needsLogin: false,
    canConfigureApi: false,
    bookName: '我的明账',
    bookNames: [] as string[],
    amountText: '¥0.00',
    safeStatus: 'ready',
    explanation: '',
    tasks: [] as HomeSnapshot['tasks'],
    recent: [] as Array<{ id: string; merchant: string; category: string; accountName: string; amountText: string; amountPrefix: string; amountTone: string; dateText: string; kindText: string }>,
    weekSpentText: '¥0.00',
  },
  onLoad() { this.setData({ canConfigureApi: getEnvironment() !== 'release' }) },
  onShow() { void this.load() },
  async load() {
    if (!app.globalData.store?.ready) {
      try {
        await app.globalData.runtimeReady
      } catch (_error) {
        this.setData({ loading: false, error: app.globalData.bootstrapError ?? '运行时初始化失败', needsLogin: false })
        return
      }
    }
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: app.globalData.bootstrapError ?? '运行时尚未就绪', needsLogin: false }); return }
    const store = app.globalData.store
    if (!store?.ready) { this.setData({ loading: false, error: app.globalData.bootstrapError ?? '运行时尚未就绪', needsLogin: false }); return }
    if (store.requiresLogin || store.requiresPrivacyConsent) { this.setData({ loading: false, error: store.requiresPrivacyConsent ? '请先完成隐私确认' : '', needsLogin: true }); return }
    if (store.requiresOnboarding || store.session?.status !== 'active') { this.setData({ loading: false, error: '请先完成初始设置', needsLogin: false }); return }
    const booksResult = await gateway.books.list()
    if (!booksResult.ok || booksResult.data.length === 0) {
      this.setData({ loading: false, error: booksResult.ok ? '还没有账本' : booksResult.message, needsLogin: !booksResult.ok && booksResult.code === 'unauthorized' })
      return
    }
    const currentBookId = store.currentBookId || booksResult.data[0].id
    const inboxEnabled = app.globalData.store?.capabilities?.recognition.jobInbox === true
    const [result, recognitionResult] = await Promise.all([
      gateway.homeSnapshot.get(currentBookId),
      inboxEnabled ? gateway.recognitionJobs.list({ statuses: ['needs_review'], limit: 50 }) : Promise.resolve(null),
    ])
    if (!result.ok) { this.setData({ loading: false, error: result.message, needsLogin: result.code === 'unauthorized', bookNames: booksResult.data.map(item => item.name) }); return }
    this.present(result.data, booksResult.data.map(item => item.name), recognitionResult?.ok ? recognitionResult.data.length : 0)
  },
  present(snapshot: HomeSnapshot, bookNames: string[], recognitionReviewCount = 0) {
    const tasks = snapshot.tasks.filter(item => item.id !== 'recognition-inbox')
    if (recognitionReviewCount > 0) tasks.unshift({ id: 'recognition-inbox', title: `确认 ${recognitionReviewCount} 个识别结果`, detail: '后台识别已经完成，可以逐项核对', tone: 'warning', route: '/flows/pages/capture/index' })
    this.setData({
      loading: false,
      error: '',
      needsLogin: false,
      bookName: snapshot.book.name,
      bookNames,
      amountText: formatMoney(snapshot.safeToSpend.amountFen),
      safeStatus: snapshot.safeToSpend.status,
      explanation: snapshot.safeToSpend.explanation,
      tasks,
      recent: snapshot.recentTransactions.map(item => {
        const kind = item.kind || 'expense'
        return { ...item, kind, amountText: formatMoney(item.amountFen), amountPrefix: kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '', amountTone: kind === 'income' || kind === 'refund' ? 'income' : kind === 'expense' ? 'expense' : 'transfer', dateText: formatShortDate(item.occurredAt), kindText: transactionKindNames[kind] }
      }),
      weekSpentText: formatMoney(snapshot.weeklySpentFen),
    })
  },
  async changeBook(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    const store = app.globalData.store
    const book = store?.books[index]
    if (book && store) { await store.switchBook(book.id); await this.load() }
  },
  explain() { wx.showModal({ title: '可安排金额', content: this.data.explanation, showCancel: false, confirmText: '看懂了' }) },
  openCapture() { wx.navigateTo({ url: '/flows/pages/capture/index' }) },
  openManual() { wx.navigateTo({ url: '/flows/pages/capture/index?mode=manual' }) },
  openSettings() { wx.navigateTo({ url: '/flows/pages/settings/index' }) },
  openServerConfig() { wx.navigateTo({ url: '/flows/pages/dev/index' }) },
  openTask(event: WechatMiniprogram.BaseEvent) { const route = event.currentTarget.dataset.route as string; if (route) wx.navigateTo({ url: route }) },
  openTransaction(event: WechatMiniprogram.CustomEvent<{ id: string }>) { wx.navigateTo({ url: `/flows/pages/record/index?id=${event.detail.id}` }) },
  retry() {
    if (this.data.needsLogin) { wx.navigateTo({ url: '/auth/pages/login/index' }); return }
    this.setData({ loading: true })
    void this.load()
  },
})
