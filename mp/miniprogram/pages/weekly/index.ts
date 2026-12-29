import type { WeeklyReport } from '../../core/types'
import { formatMoney, percent } from '../../utils/format'
import { ledgerScope, canWrite, ledgerTime } from '../transactions/ledger'
import { bars, budgetRows, distribution, goalRows } from './charts'

const app = getApp<IAppOption>()

Page({
  data:{
    loading:true,error:'',needsLogin:false,hiddenAmount:false,writable:false,inbox:false,
    report:null as WeeklyReport|null,incomeText:'',balanceText:'',spentText:'',changeText:'',remainingText:'',savedText:'',
    categories:[] as ReturnType<typeof distribution>,budgets:[] as ReturnType<typeof budgetRows>,goals:[] as ReturnType<typeof goalRows>,
    days:[] as ReturnType<typeof bars>,selected:0,
  },
  scope:'',
  sequence:0,
  onShow() { void this.load() },
  onUnload() { ++this.sequence },
  async load() {
    const seq=++this.sequence
    this.setData({loading:true,report:null,error:'',needsLogin:false})
    if (!app.globalData.store?.ready) {
      try { await app.globalData.runtimeReady }
      catch { this.setData({loading:false,error:'运行时尚未就绪'}); return }
    }
    if (seq!==this.sequence) return
    const {store,gateway}=app.globalData
    if (store?.requiresLogin || store?.requiresPrivacyConsent || store?.requiresOnboarding) {
      this.setData({loading:false,needsLogin:true}); return
    }
    this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (!gateway || !bookId) { this.setData({loading:false,error:store?.error||'请先选择账本'}); return }
    const [response,budgetResult,goalResult]=await Promise.all([gateway.weeklyReports.current(),gateway.budgets.list(),gateway.goals.list()])
    if (seq!==this.sequence || this.scope!==ledgerScope() || app.globalData.store?.currentBookId!==bookId) return
    if (!response.ok || !budgetResult.ok || !goalResult.ok) {
      this.setData({loading:false,error:!response.ok?response.message:!budgetResult.ok?budgetResult.message:!goalResult.ok?goalResult.message:'数据不可用'}); return
    }
    const report=response.data
    const incomeText=report.incomeFen===undefined?'':formatMoney(report.incomeFen)
    const balanceText=report.incomeFen===undefined?'':formatMoney(report.incomeFen-report.spentFen)
    const changeText=(report.previousSpentFen??0)>0 ? (report.changePercent>0?'↑ ':report.changePercent<0?'↓ ':'')+percent(Math.abs(report.changePercent))+' 较上周' : ''
    const budgets=budgetRows(budgetResult.data,ledgerTime().slice(0,7))
    const goals=goalRows(goalResult.data)
    const days=bars((report.daily||[]).map(d=>({label:'日一二三四五六'[new Date(d.date).getUTCDay()],amountFen:d.amountFen})))
    const selected=days.reduce((best,d,i)=>Math.abs(d.amountFen)>Math.abs(days[best].amountFen)?i:best,0)
    this.setData({loading:false,report,days,selected,budgets,goals,writable:canWrite(),
      inbox:!!store.capabilities?.recognition?.jobInbox,hiddenAmount:!!store.amountsHidden,
      categories:distribution(report.categorySummary),spentText:formatMoney(report.spentFen),
      changeText,incomeText,balanceText,
      remainingText:formatMoney(budgets.reduce((sum,b)=>sum+b.limitFen-b.spentFen,0)),
      savedText:formatMoney(goals.reduce((sum,g)=>sum+g.savedFen,0))})
  },
  chooseDay(event:WechatMiniprogram.BaseEvent) { this.setData({selected:Number(event.currentTarget.dataset.index)}) },
  openView(event:WechatMiniprogram.BaseEvent) { wx.navigateTo({url:'/flows/pages/report/index?view='+event.currentTarget.dataset.view}) },
  record() { wx.navigateTo({url:'/flows/pages/capture/index?mode=manual'}) },
  review() { wx.navigateTo({url:'/flows/pages/capture/index?mode=inbox'}) },
  gotoLogin() { wx.navigateTo({url:'/auth/pages/login/index'}) },
})
