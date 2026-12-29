import type { Transaction, TransactionKind, TimelineEvent } from '../../core/types'
import { categoryIcon, formatMoney } from '../../utils/format'

export const kindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }
export const statusNames = { confirmed: '已入账', pending: '待确认', duplicate: '疑似重复' }
const eventNames: Record<string, string> = { transaction: '流水', recurring_occurrence: '周期账', credit_card_statement: '信用卡账单', credit_card_repayment: '信用卡还款', liability: '贷款还款' }
export type Filter = { key:string; label:string; categoryId?:string; status?:Transaction['status'] }
export const allRecords: Filter = {key:'all', label:'全部'}

// The ledger calendar uses Asia/Shanghai, independent of the device timezone.
export function ledgerTime(instant = Date.now()) {
  return new Date(instant + 8 * 3600000).toISOString()
}
export function dayText(date:string) {
  return Number(date.slice(5,7)) + ' 月 ' + Number(date.slice(8,10)) + ' 日'
}
export function amountView(kind:string, amountFen:number) {
  const income = kind === 'income' || kind === 'refund'
  const sign = income ? '+' : kind === 'expense' ? '−' : ''
  return { amountText: sign + formatMoney(amountFen), amountTone: income ? 'income' : sign ? 'expense' : 'transfer' }
}
export function transactionRow(item:Transaction) {
  const kind = item.kind || 'expense'
  const local = ledgerTime(Date.parse(item.occurredAt))
  const icon = categoryIcon(kind === 'income' ? '收入' : item.merchant+' '+(item.category || kindNames[kind]))
  return { id:item.id, merchant:item.merchant, category:item.category || kindNames[kind], kind, status:item.status, statusText:statusNames[item.status],
    icon, date:local.slice(0,10), time:local.slice(11,16), amountFen:item.amountFen, ...amountView(kind,item.amountFen) }
}
export function groupedRows(rows:ReturnType<typeof transactionRow>[]) {
  const groups = new Map<string,typeof rows>()
  const today = ledgerTime().slice(0,10)
  const yesterday = ledgerTime(Date.now()-86400000).slice(0,10)
  for (const row of rows) {
    if (!groups.has(row.date)) groups.set(row.date,[])
    groups.get(row.date)!.push(row)
  }
  return Array.from(groups, ([date, items]) => {
    const net = items.reduce((sum,item) => sum + (item.status !== 'confirmed' ? 0 : item.kind === 'expense' ? -item.amountFen : item.kind === 'income' || item.kind === 'refund' ? item.amountFen : 0),0)
    return {date, title:date === today ? '今天' : date === yesterday ? '昨天' : dayText(date), weekday:'周'+'日一二三四五六'[new Date(date).getUTCDay()],
      net:(net < 0 ? '支 ' : net > 0 ? '收 ' : '净 ')+formatMoney(Math.abs(net)), items}
  })
}
export function calendarRows(events:TimelineEvent[]) {
  return events.map(item => {
    const kind = item.kind as TransactionKind
    return {...item, ...amountView(kind,item.amountFen), name:kindNames[kind] || eventNames[item.type] || '资金事件',
      time:ledgerTime(Date.parse(item.eventAt)).slice(11,16), icon:categoryIcon(item.title+' '+(kindNames[kind] || eventNames[item.type] || ''))}
  })
}
export function monthGrid(month:string, events:TimelineEvent[]) {
  const [year, m] = month.split('-').map(Number)
  const offset = new Date(Date.UTC(year,m-1,1)).getUTCDay()
  return Array.from({length:offset+new Date(Date.UTC(year,m,0)).getUTCDate()}, (_,i) => {
    const day = i-offset+1
    const date = month+'-'+String(day).padStart(2,'0')
    const list = events.filter(event=>event.localDate===date)
    return {date, day:day>0 ? String(day) : '', actual:list.some(e=>e.actual), scheduled:list.some(e=>e.scheduled)}
  })
}

// switchTab cannot carry query parameters.
let intent:{bookId:string;view:'calendar'|'pending'|'all'}|null=null
export function openLedger(bookId:string,view:'calendar'|'pending'|'all') {
  intent={bookId,view}
  wx.switchTab({url:'/pages/transactions/index',fail:()=>{intent=null}})
}
export function consumeView(bookId:string) {
  const view=bookId===intent?.bookId ? intent.view : ''
  intent=null
  return view
}

export function ledgerScope() {
  const store=getApp<IAppOption>().globalData.store
  return JSON.stringify([store?.session?.accountId,store?.currentBookId])
}
export function canWrite() {
  const store=getApp<IAppOption>().globalData.store
  const role=store?.currentBook?.role
  return !!store?.currentBookId && !store.requiresOnboarding && !store.requiresLogin && !store.requiresPrivacyConsent && (role==='editor' || role==='owner')
}
