import type { AnalyticsSnapshot, Budget, Goal } from '../../core/types'
import { categoryIcon, formatMoney } from '../../utils/format'

const colors=['#fc622d','#9871e3','#5599fb','#38ae99','#e9ac42','#81748c','#e8768a','#64a442']

export function distribution(items:Array<{name:string;amountFen:number}>) {
  const positive=items.reduce((sum,item)=>sum+Math.max(0,item.amountFen),0)
  return items.map((item,i)=>({
    ...item,color:colors[i%colors.length],amountText:formatMoney(item.amountFen),
    share:positive ? Math.max(0,item.amountFen)/positive : 0,
    percent:item.amountFen>0 ? Math.round(item.amountFen*100/positive)+'%' : '—',
  }))
}

// A CSS ring stays in the document flow when a subpackage replaces a previous page.
export function ringGradient(segments: ReturnType<typeof distribution>) {
  let start = 0
  const colors = []
  for (const item of segments) {
    if (!item.share) continue
    const end = start + item.share * 360
    const gap = item.share === 1 ? 0 : Math.min(1, (end - start) / 6)
    if (gap) colors.push('transparent '+start+'deg '+(start+gap)+'deg')
    colors.push(item.color+' '+(start+gap)+'deg '+(end-gap)+'deg')
    if (gap) colors.push('transparent '+(end-gap)+'deg '+end+'deg')
    start = end
  }
  return colors.length ? 'conic-gradient('+colors.join(', ')+')' : ''
}

export function bars(points:Array<{label:string;amountFen:number;empty?:boolean}>) {
  const max=Math.max(0,...points.map(item=>item.amountFen))
  const min=Math.min(0,...points.map(item=>item.amountFen))
  const range=max-min || 1
  return points.map(item=>({...item,height:Math.abs(item.amountFen)*100/range,
    bottom:(Math.min(0,item.amountFen)-min)*100/range,
    zero:-min*100/range,amountText:item.empty?'未记录':formatMoney(item.amountFen)}))
}

function progress(value:number,target:number) {
  return target>0 ? Math.max(0,Math.min(100,Math.round(value*100/target))) : value>0 ? 100 : 0
}
export function budgetRows(items:Budget[],period:string) {
  return items.filter(b=>b.period===period).map((b,i)=>({...b,icon:categoryIcon(b.category),color:colors[i%colors.length],
    limitText:formatMoney(b.limitFen),spentText:formatMoney(b.spentFen),progress:progress(b.spentFen,b.limitFen)}))
}
export function goalRows(items:Goal[]) {
  return items.map((g,i)=>({...g,color:colors[i%2?0:2],targetText:formatMoney(g.targetFen),
    savedText:formatMoney(g.savedFen),progress:progress(g.savedFen,g.targetFen)}))
}
export function periodRows(snapshot:AnalyticsSnapshot) {
  return (snapshot.periods||[]).map(p=>({...p,month:Number(p.period.slice(5)),incomeText:formatMoney(p.incomeFen),
    spentText:formatMoney(p.spentFen),balanceText:formatMoney(p.balanceFen)}))
}
