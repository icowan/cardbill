import type { Capabilities, RecurringOccurrence } from '../../core/types'
import { categoryIcon, formatMoney } from '../../utils/format'
import { ledgerScope, canWrite, allRecords, consumeView, amountView, calendarRows, dayText, groupedRows, ledgerTime, monthGrid, transactionRow } from './ledger'
import type { Filter } from './ledger'

const app = getApp<IAppOption>()
type OccurrenceRow = RecurringOccurrence & { scheduledText:string; accountText:string; icon:ReturnType<typeof categoryIcon>; amountText:string }
const today = () => ledgerTime().slice(0,10)
const book = () => app.globalData.store?.currentBookId || ''

Page({
  data: {
    loading:true, error:'', needsLogin:false, active:'all', bookId:'', writable:false, hiddenAmount:false,
    capabilities:null as Capabilities|null, tabs:[] as Array<{key:string;label:string}>,
    month:today().slice(0,7), monthLabel:'', date:today(), dayLabel:'', weekdays:'日一二三四五六'.split(''),
    hasEvents:false, grid:[] as ReturnType<typeof monthGrid>, calendarLabel:'',calendarItems:[] as ReturnType<typeof calendarRows>,
    groups:[] as ReturnType<typeof groupedRows>, filter:allRecords, spentText:'', incomeText:'',
    occurrences:[] as OccurrenceRow[], occurrenceBusyId:'', occurrenceError:'', occurrenceSuccess:'',
    pendingCount:0, inboxCount:0, refreshError:'', nextCursor:'', loadingMore:false, toolsOpen:false,
  },
  scope:'',
  sequence:0,
  onShow() {
    const active=consumeView(book())
    if (active) this.setData({active,month:today().slice(0,7),date:today(),filter:allRecords,groups:[]})
    void this.load()
  },
  onUnload() { ++this.sequence },
  valid(seq:number) { return seq===this.sequence && this.scope===ledgerScope() && book()===this.data.bookId },
  async load() {
    const seq = ++this.sequence
    if (!app.globalData.store?.ready) {
      try { await app.globalData.runtimeReady }
      catch { this.setData({loading:false,error:'运行时尚未就绪'}); return }
    }
    if (seq!==this.sequence) return
    const {store,gateway} = app.globalData
    if (store?.requiresLogin || store?.requiresPrivacyConsent || store?.requiresOnboarding) {
      this.scope=''
      this.setData({loading:false,needsLogin:true,writable:false,toolsOpen:false,groups:[],occurrences:[],calendarItems:[],bookId:''}); return
    }
    if (!gateway || !book()) { this.setData({loading:false,error:store?.error || '未找到当前账本'}); return }
    if (this.scope!==ledgerScope()) this.setData({bookId:book(),filter:allRecords,groups:[],occurrences:[],calendarItems:[],occurrenceBusyId:'',pendingCount:0,inboxCount:0})
    this.scope=ledgerScope()
    this.setData({loading:!this.data.groups.length || this.data.active!=='all', needsLogin:false, writable:canWrite(),
      hiddenAmount:!!store?.amountsHidden, error:'',refreshError:'',occurrenceError:'',occurrenceSuccess:'',loadingMore:false,
      monthLabel:(this.data.month.slice(0,4)===today().slice(0,4)?'':this.data.month.slice(0,4)+' 年 ')+Number(this.data.month.slice(5))+' 月'})
    const caps = store?.capabilities ? {ok:true as const,data:store.capabilities} : await gateway.capabilities.get()
    if (!this.valid(seq)) return
    if (!caps.ok) { this.setData({loading:false,error:caps.message}); return }
    const capabilities = caps.data
    const tabs = [{key:'all',label:'流水'}, ...(capabilities.recurring || capabilities.recognition?.jobInbox ? [{key:'pending',label:'待确认'}] : []),
      ...(capabilities.recurring ? [{key:'recurring',label:'周期账'}] : []), ...(capabilities.timeline ? [{key:'calendar',label:'日历'}] : [])]
    const active = tabs.some(tab=>tab.key===this.data.active) ? this.data.active : 'all'
    this.setData({capabilities,tabs,active})
    if (active==='calendar') {
      const result=await gateway.calendar.list(this.data.month)
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      this.setData({loading:false,calendarLabel:this.data.month.slice(0,4)+' 年 '+Number(this.data.month.slice(5))+' 月',hasEvents:result.data.items.some(e=>e.localDate===this.data.date),grid:monthGrid(this.data.month,result.data.items),calendarItems:calendarRows(result.data.items),dayLabel:dayText(this.data.date)})
      return
    }
    const page = active==='all' ? this.fetchPage(seq,'') : null
    const [pending,inbox] = await Promise.all([
      capabilities.recurring ? gateway.recurringOccurrences.list('pending') : null,
      capabilities.recognition?.jobInbox ? gateway.recognitionJobs.list({statuses:['needs_review']}) : null,
    ])
    if (!this.valid(seq)) return
    const inboxCount=inbox?.ok ? inbox.data.length : 0
    this.setData({pendingCount:(pending?.ok ? pending.data.length : 0)+inboxCount,inboxCount})
    if (active!=='pending') { await page; return }
    const accounts=pending?.ok && pending.data.length ? await gateway.accounts.list() : null
    if (!this.valid(seq)) return
    const names=new Map(accounts?.ok ? accounts.data.map(item=>[item.id,item.name]) : [])
    this.setData({loading:false,occurrenceError:pending && !pending.ok ? pending.message : inbox && !inbox.ok ? inbox.message : '',
      occurrences:pending?.ok ? pending.data.filter(item=>item.bookId===this.data.bookId).map(item=>{
        const time=ledgerTime(Date.parse(item.scheduledAt))
        return {...item, ...amountView(item.kind,item.amountFen), icon:categoryIcon(item.merchant),
          scheduledText:(time.startsWith(today())?'今天':dayText(time))+' '+time.slice(11,16),accountText:names.get(item.accountId)||'未知账户'}
      }):[]})
  },
  async fetchPage(seq:number,cursor:string) {
    const gateway=app.globalData.gateway
    if (!gateway || !this.valid(seq)) return
    const {month,filter}=this.data
    const result=await gateway.transactions.list({month,...(filter.categoryId ? {categoryId:filter.categoryId} : {}),...(filter.status ? {status:filter.status} : {}),...(cursor ? {cursor} : {})})
    if (!this.valid(seq)) return
    if (!result.ok) {
      this.setData(this.data.groups.length ? {loading:false,loadingMore:false,refreshError:result.message} : {loading:false,loadingMore:false,error:result.message})
      return
    }
    const rows=cursor ? this.data.groups.flatMap(group=>group.items) : []
    const known=new Set(rows.map(item=>item.id))
    for (const item of result.data.items) if (!known.has(item.id)) { known.add(item.id); rows.push(transactionRow(item)) }
    const summary=result.data.summary
    this.setData({loading:false,loadingMore:false,groups:groupedRows(rows),nextCursor:result.data.nextCursor || '',
      spentText:summary ? formatMoney(summary.spentFen) : '—',incomeText:summary ? formatMoney(summary.incomeFen) : '—'})
  },
  async loadMore() {
    if (!this.valid(this.sequence) || this.data.loadingMore || this.data.loading || !this.data.nextCursor || this.data.active!=='all') return
    this.setData({loadingMore:true,refreshError:''})
    await this.fetchPage(this.sequence,this.data.nextCursor)
  },
  switchView(event:WechatMiniprogram.BaseEvent) {
    const active=String(event.currentTarget.dataset.key)
    if (active==='recurring') { this.openRules(); return }
    this.setData({active,groups:[]}); void this.load()
  },
  changeMonth(event:WechatMiniprogram.PickerChange) {
    const month=String(event.detail.value)
    this.setData({month,date:today().startsWith(month)?today():month+'-01',groups:[]}); void this.load()
  },
  jumpToday() { this.setData({month:today().slice(0,7),date:today(),groups:[]}); void this.load() },
  selectDate(event:WechatMiniprogram.BaseEvent) {
    const date=String(event.currentTarget.dataset.date)
    this.setData({date,hasEvents:this.data.calendarItems.some(e=>e.localDate===date),dayLabel:dayText(date)})
  },
  openEvent(event:WechatMiniprogram.BaseEvent) {
    const {type,id}=event.currentTarget.dataset
    if (type==='transaction') this.openRecord(event)
    if (type==='recurring_occurrence') this.openOccurrence(event)
    if (type==='credit_card_statement' || type==='liability') wx.navigateTo({url:'/flows/pages/account/index?view='+(type==='liability'?'loan':'statement')+'&id='+encodeURIComponent(id)})
  },
  async actOccurrence(event:WechatMiniprogram.BaseEvent) {
    const gateway=app.globalData.gateway
    const {id,action}=event.currentTarget.dataset
    const occurrence=this.data.occurrences.find(item=>item.id===id)
    if (!gateway || !this.data.writable || !canWrite() || !this.valid(this.sequence) || !occurrence || occurrence.status!=='pending' || !['confirm','skip'].includes(action) || this.data.occurrenceBusyId) return
    const seq=this.sequence
    this.setData({occurrenceBusyId:id,occurrenceError:''})
    const result=action==='confirm' ? await gateway.recurringOccurrences.confirm(id) : await gateway.recurringOccurrences.skip(id)
    if (this.scope===ledgerScope()) this.setData({occurrenceBusyId:''})
    if (!this.valid(seq)) return
    if (!result.ok) { this.setData({occurrenceError:result.message}); return }
    await this.load()
    if (this.valid(seq+1)) this.setData({occurrenceSuccess:action==='confirm' ? '已确认并写入账本' : '已跳过，未写入账本'})
  },
  retryTransactions() { void this.load() },
  gotoLogin() { wx.navigateTo({url:'/auth/pages/login/index'}) },
  openRecord(event:WechatMiniprogram.BaseEvent) { wx.navigateTo({url:'/flows/pages/record/index?id='+encodeURIComponent(event.currentTarget.dataset.id)}) },
  openRules() { wx.navigateTo({url:'/flows/pages/rules/index?view=recurring'}) },
  openOccurrence(event:WechatMiniprogram.BaseEvent) { wx.navigateTo({url:'/flows/pages/occurrence/index?id='+encodeURIComponent(event.currentTarget.dataset.id)}) },
  openInbox() { wx.navigateTo({url:'/flows/pages/capture/index?mode=inbox'}) },
  openTools() { this.setData({toolsOpen:true}) },
  closeTools() { this.setData({toolsOpen:false}) },
  openImport() { this.closeTools(); wx.navigateTo({url:'/flows/pages/import/index'}) },
  openRecycle() { this.closeTools(); wx.navigateTo({url:'/flows/pages/record/index?view=recycle'}) },
  openFilter() {
    const {bookId,filter}=this.data
    wx.navigateTo({url:'/flows/pages/record/index?view=filter&selected='+encodeURIComponent(filter.key),events:{
      applyFilter:(value:Filter)=>{ if (this.valid(this.sequence) && book()===bookId) this.setData({filter:value,groups:[]}) }
    }})
  },
  resetFilter() { this.setData({filter:allRecords,groups:[]}); void this.load() },
  openCapture() { wx.navigateTo({url:'/flows/pages/capture/index?mode=manual'}) },
})
