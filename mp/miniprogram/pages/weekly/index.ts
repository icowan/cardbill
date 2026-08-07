import type { Budget, Goal, WeeklyReport } from '../../core/types'
import { formatMoney, percent } from '../../utils/format'

const app = getApp<IAppOption>()

Page({
  data: {
    loading: true,
    error: '',
    report: null as WeeklyReport | null,
    spentText: '¥0.00',
    changeText: '0%',
    categories: [] as Array<{ name: string; amountText: string; percent: number }>,
    budgets: [] as Array<Budget & { limitText: string; spentText: string; progress: number }>,
    goals: [] as Array<Goal & { targetText: string; savedText: string; progress: number }>,
  },
  onShow() { void this.load() },
  async load() {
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
      budgets: budgetsResult.data.map(item => ({ ...item, limitText: formatMoney(item.limitFen), spentText: formatMoney(item.spentFen), progress: Math.min(100, Math.round(item.spentFen / item.limitFen * 100)) })),
      goals: goalsResult.data.map(item => ({ ...item, targetText: formatMoney(item.targetFen), savedText: formatMoney(item.savedFen), progress: Math.min(100, Math.round(item.savedFen / item.targetFen * 100)) })),
    })
  },
  openView(event: WechatMiniprogram.BaseEvent) { wx.navigateTo({ url: `/flows/pages/report/index?view=${event.currentTarget.dataset.view as string}` }) },
})
