import type { HomeSnapshot } from '../../core/types'
import { getEnvironment } from '../../core/runtime'
import { formatMoney, formatShortDate } from '../../utils/format'

const app = getApp<IAppOption>()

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
    recent: [] as Array<{ id: string; merchant: string; category: string; accountName: string; amountText: string; dateText: string }>,
    weekSpentText: '¥0.00',
  },
  onLoad() { this.setData({ canConfigureApi: getEnvironment() !== 'release' }) },
  onShow() { void this.load() },
  async load() {
    await app.globalData.runtimeReady
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: app.globalData.bootstrapError ?? '运行时尚未就绪', needsLogin: false }); return }
    const store = app.globalData.store
    if (!store?.ready) { this.setData({ loading: true }); return }
    if (store.requiresLogin || store.requiresPrivacyConsent) { this.setData({ loading: false, error: store.requiresPrivacyConsent ? '请先完成隐私确认' : '请先登录', needsLogin: true }); return }
    if (store.requiresOnboarding || store.session?.status !== 'active') { this.setData({ loading: false, error: '请先完成初始设置', needsLogin: false }); return }
    const booksResult = await gateway.books.list()
    if (!booksResult.ok || booksResult.data.length === 0) {
      this.setData({ loading: false, error: booksResult.ok ? '还没有账本' : booksResult.message, needsLogin: !booksResult.ok && booksResult.code === 'unauthorized' })
      return
    }
    const currentBookId = store.currentBookId || booksResult.data[0].id
    const result = await gateway.homeSnapshot.get(currentBookId)
    if (!result.ok) { this.setData({ loading: false, error: result.message, needsLogin: result.code === 'unauthorized', bookNames: booksResult.data.map(item => item.name) }); return }
    this.present(result.data, booksResult.data.map(item => item.name))
  },
  present(snapshot: HomeSnapshot, bookNames: string[]) {
    this.setData({
      loading: false,
      error: '',
      needsLogin: false,
      bookName: snapshot.book.name,
      bookNames,
      amountText: formatMoney(snapshot.safeToSpend.amountFen),
      safeStatus: snapshot.safeToSpend.status,
      explanation: snapshot.safeToSpend.explanation,
      tasks: snapshot.tasks,
      recent: snapshot.recentTransactions.map(item => ({ ...item, amountText: formatMoney(item.amountFen), dateText: formatShortDate(item.occurredAt) })),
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
    if (this.data.needsLogin) { wx.reLaunch({ url: '/auth/pages/login/index' }); return }
    this.setData({ loading: true })
    void this.load()
  },
})
