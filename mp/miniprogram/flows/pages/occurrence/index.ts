import type { RecurringOccurrence } from '../../../core/types'
import { categoryIcon } from '../../../utils/format'
import { ledgerScope, canWrite, amountView, ledgerTime, dayText } from '../../../pages/transactions/ledger'

const app=getApp<IAppOption>()
const status:Record<string,string>={pending:'等待确认',confirmed:'已确认入账',skipped:'已跳过'}

Page({
  data:{
    id:'',bookId:'',loading:true,unavailable:false,error:'',hiddenAmount:false,writable:false,
    occurrence:null as RecurringOccurrence|null,accountName:'',categoryName:'',amountText:'',scheduledText:'',frequency:'',
    icon:categoryIcon(''),busy:false,action:'',resultText:'',expanded:false,statusText:'',
  },
  scope:'',
  sequence:0,
  onLoad(query:Record<string,string>) { this.setData({id:query.id||''}); void this.load() },
  onShow() {
    if (this.data.bookId && !this.valid()) { this.setData({loading:false,error:'账本已切换，请返回每一笔',occurrence:null}); return }
    if (!this.data.loading && !this.data.busy) void this.load()
  },
  onUnload() { ++this.sequence; this.scope='closed' },
  valid(seq?:number) { return this.scope===ledgerScope() && (seq===undefined || seq===this.sequence) && !!this.data.bookId && app.globalData.store?.currentBookId===this.data.bookId },
  async load() {
    const seq=++this.sequence
    if (!app.globalData.store?.ready) await app.globalData.runtimeReady
    const {store,gateway}=app.globalData
    const {id}=this.data
    if (!this.scope) this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (this.scope!==ledgerScope() || !bookId || !gateway || !id || this.data.bookId && !this.valid(seq)) { this.setData({loading:false,error:'没有找到本期周期账'}); return }
    this.setData({bookId,loading:true,error:'',writable:canWrite(),hiddenAmount:!!store.amountsHidden})
    if (!store.capabilities?.recurring) { this.setData({loading:false,unavailable:true}); return }
    const result=await gateway.recurringOccurrences.get(id)
    if (!this.valid(seq)) return
    if (!result.ok || result.data.id!==id || result.data.bookId!==bookId) {
      this.setData({loading:false,occurrence:null,error:!result.ok?result.message:'周期账不存在'}); return
    }
    const occurrence=result.data
    const [accounts,categories,rule]=await Promise.all([gateway.accounts.list(),gateway.categories.list(),gateway.recurringRules.get(occurrence.ruleId)])
    if (!this.valid(seq)) return
    const accountName=(accounts.ok && accounts.data.find(a=>a.id===occurrence.accountId)?.name)||'未知账户'
    const categoryName=(categories.ok && categories.data.find(c=>c.id===occurrence.categoryId)?.name)||'未分类'
    const time=ledgerTime(Date.parse(occurrence.scheduledAt))
    const units={daily:'天',weekly:'周',monthly:'月'}
    const frequency=rule.ok && rule.data.bookId===bookId ? '每 '+rule.data.interval+' '+units[rule.data.frequency]+'一次' : '查看规则'
    this.setData({loading:false,occurrence,accountName,categoryName,frequency,statusText:status[occurrence.status]||occurrence.status,
      icon:categoryIcon(occurrence.merchant+' '+categoryName),amountText:amountView(occurrence.kind,occurrence.amountFen).amountText,
      scheduledText:dayText(time)+' '+time.slice(11,16)})
  },
  toggleInfo() { this.setData({expanded:!this.data.expanded}) },
  openRule() { if (this.data.occurrence) wx.navigateTo({url:'/flows/pages/rules/index?view=recurring&id='+encodeURIComponent(this.data.occurrence.ruleId)}) },
  openRecord() { if (this.data.occurrence?.transactionId) wx.navigateTo({url:'/flows/pages/record/index?id='+encodeURIComponent(this.data.occurrence.transactionId)}) },
  async act(event:WechatMiniprogram.BaseEvent) {
    const {gateway}=app.globalData
    const {occurrence,writable,busy}=this.data
    const action=event.currentTarget.dataset.action
    if (!gateway || !this.valid() || !writable || !canWrite() || !occurrence || occurrence.status!=='pending' || !['confirm','skip'].includes(action) || busy) return
    const seq=this.sequence
    this.setData({busy:true,action,resultText:'',error:''})
    const result=action==='confirm'?await gateway.recurringOccurrences.confirm(occurrence.id):await gateway.recurringOccurrences.skip(occurrence.id)
    if (!this.valid(seq)) return
    this.setData({busy:false,action:''})
    if (!result.ok) { this.setData({error:result.message}); return }
    this.setData({occurrence:result.data,resultText:result.data.status==='confirmed'?'已确认并写入账本':'已跳过，未写入账本'})
    await this.load()
  },
  back() { wx.navigateBack() },
})
