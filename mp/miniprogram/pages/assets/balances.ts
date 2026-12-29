import type { Account, CreditCardStatement, Liability } from '../../core/types'
import { formatMoney } from '../../utils/format'
import { ledgerTime, dayText } from '../transactions/ledger'

export function balances(accounts:Account[],loans:Liability[]) {
  let assets = 0
  let debt = loans.reduce((sum,loan)=>sum+loan.balanceFen,0)
  // Statement payments are already reflected in signed account balances.
  for (const account of accounts) {
    if (!account.includeInNetWorth) continue
    if (account.balanceFen < 0) debt -= account.balanceFen
    else assets += account.balanceFen
  }
  return {assets,debt,net:assets-debt}
}

export function accountRow(account:Account) {
  const types={credit:'信用卡',cash:'现金',debit:'储蓄卡',loan:'贷款'}
  const icon=account.type==='credit'?'credit-card':account.type==='debit'?'landmark':account.name.includes('微信')?'message-circle':'wallet'
  const tone=account.type==='credit' || account.name.includes('招商')?'red':account.name.includes('微信')?'green':'blue'
  const label=types[account.type]+(account.lastFour ? ' · '+account.lastFour : '')
  return {...account,icon,tone,label,balanceText:formatMoney(account.balanceFen)}
}
export function statementRow(item:CreditCardStatement,accounts:Account[]) {
  const names={overdue:'已逾期',partial:'部分还款',paid:'已还清',open:'待还款'}
  const card=accounts.find(a=>a.id===item.cardId)
  return {...item,cardName:card?.name || '信用卡',remainingText:formatMoney(item.totalFen-item.paidFen),
    dueText:dayText(ledgerTime(Date.parse(item.dueAt))),statusText:names[item.status]}
}
export function loanRow(item:Liability) {
  const date=ledgerTime(Date.parse(item.nextDueAt)).slice(0,10)
  return {...item,date,dueDay:Number(date.slice(8)),balanceText:formatMoney(item.balanceFen),paymentText:formatMoney(item.monthlyPaymentFen),dueText:dayText(date)}
}
