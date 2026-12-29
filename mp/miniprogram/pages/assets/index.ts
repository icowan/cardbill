import { ledgerScope, canWrite } from '../transactions/ledger'
import { formatMoney } from '../../utils/format'
import { accountRow, balances, loanRow, statementRow } from './balances'
const app = getApp<IAppOption>()

Page({
  data:{
    loading:true,error:'',needsLogin:false,canOpenTimeline:false,writable:false,hiddenAmount:false,
    bookName:'我的账本',bookId:'',netWorthText:'',assetsText:'',debtText:'',
    accounts:[] as ReturnType<typeof accountRow>[],statements:[] as ReturnType<typeof statementRow>[],liabilities:[] as ReturnType<typeof loanRow>[],
  },
  scope:'',
  sequence:0,
  onPageScroll(event) { this.selectComponent('#assets-nav')?.setScrolled(event.scrollTop>125) },
  onShow() { void this.load() },
  onUnload() { ++this.sequence },
  async load() {
    const seq=++this.sequence
    this.setData({loading:true,error:'',needsLogin:false,canOpenTimeline:false,netWorthText:'',accounts:[],statements:[],liabilities:[]})
    if (!app.globalData.store?.ready) {
      try { await app.globalData.runtimeReady }
      catch { this.setData({loading:false,error:'运行时尚未就绪'}); return }
    }
    if (seq!==this.sequence) return
    const {store,gateway}=app.globalData
    if (store?.requiresLogin || store?.requiresPrivacyConsent || store?.requiresOnboarding) {
      this.setData({loading:false,needsLogin:true,bookName:'我的账本',bookId:''}); return
    }
    this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (!gateway || !bookId) { this.setData({loading:false,error:store?.error || '请先选择账本'}); return }
    this.setData({bookId,bookName:store.currentBook?.name||'我的账本',writable:canWrite(),hiddenAmount:!!store.amountsHidden})
    const [accounts,statements,loans,capabilities]=await Promise.all([gateway.accounts.list(),gateway.creditCards.statements(),
      gateway.liabilities.list(),store.capabilities?{ok:true as const,data:store.capabilities}:gateway.capabilities.get()])
    if (seq!==this.sequence || this.scope!==ledgerScope() || app.globalData.store?.currentBookId!==bookId) return
    if (!accounts.ok || !statements.ok || !loans.ok) {
      this.setData({loading:false,error:!accounts.ok?accounts.message:!statements.ok?statements.message:!loans.ok?loans.message:'家底汇总失败'}); return
    }
    const totals=balances(accounts.data,loans.data)
    this.setData({loading:false,canOpenTimeline:capabilities.ok && capabilities.data.timeline,netWorthText:formatMoney(totals.net),
      assetsText:formatMoney(totals.assets),debtText:formatMoney(totals.debt),accounts:accounts.data.map(accountRow),
      statements:statements.data.map(s=>statementRow(s,accounts.data)),liabilities:loans.data.map(loanRow)})
  },
  togglePrivacy() {
    const store=app.globalData.store
    store?.toggleAmounts()
    this.setData({hiddenAmount:!!store?.amountsHidden})
  },
  changeBook() { if (this.data.needsLogin) { this.gotoLogin(); return }; wx.navigateTo({url:'/flows/pages/family/index?view=books'}) },
  openTimeline() { if (this.data.canOpenTimeline) wx.navigateTo({url:'/flows/pages/account/index?view=timeline'}) },
  openView(event:WechatMiniprogram.BaseEvent) {
    const {id,view}=event.currentTarget.dataset
    wx.navigateTo({url:'/flows/pages/account/index?view='+view+(id?'&id='+encodeURIComponent(id):'')})
  },
  openFamily() { if (this.data.needsLogin) { this.gotoLogin(); return }; wx.navigateTo({url:'/flows/pages/family/index'}) },
  gotoLogin() { wx.navigateTo({url:'/auth/pages/login/index'}) },
})
