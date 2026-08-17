import type { Account, CreditCardStatement, Liability } from '../../core/types'
import { formatMoney, formatShortDate } from '../../utils/format'

const app = getApp<IAppOption>()

Page({
  data: {
    loading: true,
    error: '',
    needsLogin: false,
    canOpenTimeline: false,
    netWorthText: '¥0.00',
    accounts: [] as Array<Account & { balanceText: string }>,
    statements: [] as Array<CreditCardStatement & { remainingText: string; dueText: string; statusText: string }>,
    liabilities: [] as Array<Liability & { balanceText: string; paymentText: string; dueText: string }>,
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
    const capabilityPromise = app.globalData.store?.capabilities ? Promise.resolve({ ok: true as const, data: app.globalData.store.capabilities }) : gateway.capabilities.get()
    const [accountsResult, statementsResult, liabilitiesResult, capabilitiesResult] = await Promise.all([gateway.accounts.list(), gateway.creditCards.statements(), gateway.liabilities.list(), capabilityPromise])
    if (!accountsResult.ok || !statementsResult.ok || !liabilitiesResult.ok) { this.setData({ loading: false, error: '家底汇总失败' }); return }
    const netWorth = accountsResult.data.filter(item => item.includeInNetWorth !== false).reduce((sum, item) => sum + item.balanceFen, 0) - liabilitiesResult.data.reduce((sum, item) => sum + item.balanceFen, 0)
    this.setData({
      loading: false,
      canOpenTimeline: capabilitiesResult.ok && capabilitiesResult.data.timeline,
      netWorthText: formatMoney(netWorth),
      accounts: accountsResult.data.map(item => ({ ...item, balanceText: formatMoney(item.balanceFen) })),
      statements: statementsResult.data.map(item => ({ ...item, remainingText: formatMoney(item.totalFen - item.paidFen), dueText: formatShortDate(item.dueAt), statusText: item.status === 'overdue' ? '已逾期' : item.status === 'partial' ? '部分还款' : item.status === 'paid' ? '已还清' : '待还款' })),
      liabilities: liabilitiesResult.data.map(item => ({ ...item, balanceText: formatMoney(item.balanceFen), paymentText: formatMoney(item.monthlyPaymentFen), dueText: formatShortDate(item.nextDueAt) })),
    })
  },
  openView(event: WechatMiniprogram.BaseEvent) { wx.navigateTo({ url: `/flows/pages/account/index?view=${event.currentTarget.dataset.view as string}&id=${event.currentTarget.dataset.id as string || ''}` }) },
  openFamily() { wx.navigateTo({ url: '/flows/pages/family/index' }) },
  openLoanManager() { wx.navigateTo({ url: '/flows/pages/account/index?view=loan-edit' }) },
  gotoLogin() { wx.navigateTo({ url: '/auth/pages/login/index' }) },
})
