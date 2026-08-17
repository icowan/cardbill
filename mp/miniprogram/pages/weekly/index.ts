import type { Budget, Goal, WeeklyReport } from '../../core/types'
import { formatMoney, percent } from '../../utils/format'

const app = getApp<IAppOption>()

function budgetProgress(spentFen: number, limitFen: number): number {
  if (limitFen <= 0) return spentFen > 0 ? 100 : 0
  return Math.min(100, Math.max(0, Math.round(spentFen / limitFen * 100)))
}

Page({
  data: {
    loading: true,
    error: '',
    needsLogin: false,
    report: null as WeeklyReport | null,
    spentText: '¥0.00',
    changeText: '0%',
    categories: [] as Array<{ name: string; amountText: string; percent: number }>,
    budgets: [] as Array<Budget & { limitText: string; spentText: string; progress: number }>,
    goals: [] as Array<Goal & { targetText: string; savedText: string; progress: number }>,
  },
  onShow() { void this.load() },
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
    const [reportResult, budgetsResult, goalsResult] = await Promise.all([gateway.weeklyReports.current(), gateway.budgets.list(), gateway.goals.list()])
    if (!reportResult.ok || !budgetsResult.ok || !goalsResult.ok) { this.setData({ loading: false, error: !reportResult.ok ? reportResult.message : !budgetsResult.ok ? budgetsResult.message : !goalsResult.ok ? goalsResult.message : '数据不可用' }); return }
    this.setData({
      loading: false,
      report: reportResult.data,
      spentText: formatMoney(reportResult.data.spentFen),
      changeText: `${reportResult.data.changePercent > 0 ? '+' : ''}${percent(reportResult.data.changePercent)}`,
      categories: reportResult.data.categorySummary.map(item => ({ ...item, amountText: formatMoney(item.amountFen) })),
      budgets: budgetsResult.data.map(item => ({ ...item, limitText: formatMoney(item.limitFen), spentText: formatMoney(item.spentFen), progress: budgetProgress(item.spentFen, item.limitFen) })),
      goals: goalsResult.data.map(item => ({ ...item, targetText: formatMoney(item.targetFen), savedText: formatMoney(item.savedFen), progress: Math.min(100, Math.round(item.savedFen / item.targetFen * 100)) })),
    })
  },
  openView(event: WechatMiniprogram.BaseEvent) { wx.navigateTo({ url: `/flows/pages/report/index?view=${event.currentTarget.dataset.view as string}` }) },
  gotoLogin() { wx.navigateTo({ url: '/auth/pages/login/index' }) },
})
