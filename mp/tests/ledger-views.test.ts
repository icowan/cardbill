import { afterEach, describe, expect, it, vi } from 'vitest'
import { bars, distribution, ringGradient } from '../miniprogram/pages/weekly/charts'
import { ledgerScope, monthGrid, groupedRows, transactionRow } from '../miniprogram/pages/transactions/ledger'
import { balances } from '../miniprogram/pages/assets/balances'

const ok=(data:unknown)=>({ok:true,data})
const result=(data:unknown)=>vi.fn().mockResolvedValue(ok(data))
const event=(dataset:Record<string,unknown>)=>({currentTarget:{dataset}})
const cash={type:'cash' as const,id:'one',name:'钱包',balanceFen:100000,includeInNetWorth:true,institution:''}
const debit={...cash,type:'debit' as const,id:'two'}
const credit={...cash,type:'credit' as const,id:'card',balanceFen:-25000}
const statement={id:'s',cardId:'card',period:'2026-11',dueAt:'2026-11-16T13:00:00Z',totalFen:25000,paidFen:0,version:4,status:'open'}
const item={id:'lunch',kind:'expense' as const,merchant:'午餐',categoryId:'food',category:'餐饮',status:'confirmed' as const,accountName:'钱包',
  sourceAccountId:'two',amountFen:2560,occurredAt:'2026-10-31T16:00:00Z',version:2}
const pages={
  transactions:()=>import('../miniprogram/pages/transactions/index'),
  record:()=>import('../miniprogram/flows/pages/record/index'),
  account:()=>import('../miniprogram/flows/pages/account/index'),
  assets:()=>import('../miniprogram/pages/assets/index'),
  weekly:()=>import('../miniprogram/pages/weekly/index'),
  report:()=>import('../miniprogram/flows/pages/report/index'),
  rules:()=>import('../miniprogram/flows/pages/rules/index'),
  occurrence:()=>import('../miniprogram/flows/pages/occurrence/index'),
}

async function mount(route:keyof typeof pages) {
  const store={ready:true,currentBookId:'b',currentBook:{id:'b',role:'owner'},session:{accountId:'user'},
    capabilities:{repayment:{sourceSelection:true,reversible:true},recurring:false,timeline:true,rules:true}}
  const gateway={
    accounts:{list:result([cash,debit,credit])},creditCards:{statements:result([statement])},liabilities:{list:result([])},
    categories:{list:result([{id:'food',name:'餐饮',kind:'expense'}])},repayments:{record:result({...statement,paidFen:1000})},
    transactions:{list:result({items:[item],summary:{incomeFen:0,spentFen:2560}}),get:result(item),save:result(item),remove:result(null),trash:result([]),restore:result(item)},
    timeline:{list:result({items:[]})},weeklyReports:{current:result({})},budgets:{list:result([])},goals:{list:result([])},
    analytics:{yearly:result({}),monthly:result({})},recurringRules:{get:result({bookId:'b',frequency:'monthly',interval:1}),list:result([]),create:result({})},
    recurringOccurrences:{get:result({}),confirm:result({}),skip:result({})},
  }
  const wx={showToast:vi.fn(),showModal:vi.fn().mockResolvedValue({confirm:true}),navigateBack:vi.fn(),switchTab:vi.fn(),navigateTo:vi.fn()}
  let page:Record<string,any>={}
  vi.stubGlobal('wx',wx)
  vi.stubGlobal('getApp',()=>({globalData:{store,gateway}}))
  vi.stubGlobal('Page',(definition:Record<string,any>)=>{page={...definition,data:structuredClone(definition.data),
    setData(patch:Record<string,unknown>){Object.assign(this.data,patch)}}})
  await pages[route]()
  return {page,wx,store,gateway}
}
afterEach(()=>{vi.unstubAllGlobals();vi.resetModules()})

describe('每一笔与账本隔离',()=>{
  it('按上海自然日跨月分组，退款减少净支出，转账和还款不影响收支',()=>{
    const rows=[transactionRow(item),...['refund','transfer','repayment'].map(kind=>transactionRow({...item,kind:kind as 'refund'|'transfer'|'repayment',amountFen:560}))]
    expect(groupedRows(rows)[0]).toMatchObject({date:'2026-11-01',net:'支 ¥20.00'})
    expect(monthGrid('2028-02',[]).filter(d=>d.day)).toHaveLength(29)
  })
  it('筛选条件随游标传递，按完整查询汇总，追加同一天的去重明细',async()=>{
    const {page,gateway}=await mount('transactions')
    page.scope=ledgerScope()
    page.setData({bookId:'b',month:'2026-11',filter:{key:'category-food',categoryId:'food',label:'餐饮'}})
    const summary={incomeFen:0,spentFen:5120}
    gateway.transactions.list.mockResolvedValueOnce(ok({items:[item],summary,nextCursor:'cursor'}))
      .mockResolvedValueOnce(ok({items:[item,{...item,id:'dinner'}],summary}))
    await page.load()
    expect(page.data.spentText).toBe('¥51.20')
    await page.loadMore()
    expect(gateway.transactions.list).toHaveBeenLastCalledWith({month:'2026-11',categoryId:'food',cursor:'cursor'})
    expect(page.data.groups[0].items).toHaveLength(2)
    expect(page.data.groups[0].net).toBe('支 ¥51.20')
  })
  it('刷新失败保留原列表，切账本后旧响应失效',async()=>{
    const {page,gateway,store}=await mount('transactions')
    await page.load()
    gateway.transactions.list.mockResolvedValueOnce({ok:false,message:'断网'})
    await page.load()
    expect(page.data.refreshError).toBe('断网')
    expect(page.data.groups).toHaveLength(1)
    let finish!:(data:unknown)=>void
    gateway.transactions.list.mockReturnValueOnce(new Promise(resolve=>{finish=resolve}))
    const old=page.load()
    store.currentBookId='next'
    gateway.transactions.list.mockResolvedValueOnce(ok({items:[],summary:{incomeFen:0,spentFen:0}}))
    await page.load()
    finish(ok({items:[item]}))
    await old
    expect(page.data.groups).toEqual([])
  })
  it('冲突时保留原文、当前草稿和最新版本，不覆盖新版本',async()=>{
    const {page,gateway}=await mount('record')
    await page.onLoad({id:item.id})
    page.editField({...event({key:'merchant'}),detail:{value:'工作餐'}})
    gateway.transactions.save.mockResolvedValueOnce({ok:false,code:'conflict'})
    gateway.transactions.get.mockResolvedValueOnce(ok({...item,merchant:'家庭午餐',version:3}))
    await page.save()
    expect(gateway.transactions.save).toHaveBeenCalledWith(expect.objectContaining({id:'lunch',version:2,sourceAccountId:'two',merchant:'工作餐'}))
    expect(page.data).toMatchObject({conflict:true,original:{merchant:'午餐'},transaction:{merchant:'工作餐'},latest:{merchant:'家庭午餐',version:3}})
  })
  it('删除需先确认，提交查看版本，恢复后重新读取',async()=>{
    const {page,gateway}=await mount('record')
    await page.onLoad({id:item.id})
    await page.remove()
    expect(gateway.transactions.remove).not.toHaveBeenCalled()
    page.askDelete()
    await page.remove()
    expect(gateway.transactions.remove).toHaveBeenCalledWith(item.id,2)
    gateway.transactions.trash.mockResolvedValueOnce(ok([{...item,version:3}]))
    await page.onLoad({view:'recycle'})
    await page.restore(event({id:item.id,version:123}))
    expect(gateway.transactions.restore).toHaveBeenCalledWith(item.id,3)
    expect(page.data.recycleItems).toEqual([])
  })
  it('历史关联未知的还款不能删除和恢复，已关联还款恢复需要确认',async()=>{
    const {page,gateway,wx}=await mount('record')
    const legacy={...item,kind:'repayment',repaymentLink:'legacy'}
    gateway.transactions.get.mockResolvedValueOnce(ok(legacy))
    await page.onLoad({id:item.id})
    page.askDelete()
    await page.remove()
    expect(gateway.transactions.remove).not.toHaveBeenCalled()
    gateway.transactions.trash.mockResolvedValueOnce(ok([legacy,{...legacy,id:'linked',repaymentLink:'linked',statementId:'s'}]))
    await page.onLoad({view:'recycle'})
    await page.restore(event({id:item.id}))
    wx.showModal.mockResolvedValueOnce({confirm:false})
    await page.restore(event({id:'linked'}))
    expect(wx.showModal).toHaveBeenCalledTimes(1)
    expect(gateway.transactions.restore).not.toHaveBeenCalled()
  })
})

describe('家底和还款',()=>{
  it('负余额归入负债，排除未计入账户，不重复减账单',async()=>{
    expect(balances([cash,credit,{...debit,includeInNetWorth:false}],[])).toEqual({assets:100000,debt:25000,net:75000})
    const {page,gateway}=await mount('assets')
    gateway.accounts.list.mockResolvedValueOnce(ok([cash,credit]))
    await page.load()
    expect(page.data).toMatchObject({assetsText:'¥1,000.00',debtText:'¥250.00',netWorthText:'¥750.00'})
  })
  it('失效账单不回退首张，旧服务和只读用户禁止还款',async()=>{
    const {page,gateway,store}=await mount('account')
    page.setData({view:'repay',id:'invalid'})
    await page.load()
    expect(page.data.statement).toBeNull()
    expect(page.data.error).toContain('账单不存在')
    page.setData({id:'s',repayAmount:'10'})
    store.capabilities.repayment.sourceSelection=false
    await page.load()
    await page.repay()
    store.capabilities.repayment.sourceSelection=true
    store.currentBook.role='viewer'
    await page.load()
    await page.repay()
    expect(gateway.repayments.record).not.toHaveBeenCalled()
  })
  it('唯一来源自动选中，拒绝超还和小数精度溢出',async()=>{
    const {page,gateway}=await mount('account')
    gateway.accounts.list.mockResolvedValueOnce(ok([debit,credit]))
    page.setData({view:'repay',id:'s'})
    await page.load()
    expect(page.data.sourceIndex).toBe(0)
    for (const amount of ['250.01','2.123','0','-1','']) { page.preview(amount); await page.repay() }
    expect(gateway.repayments.record).not.toHaveBeenCalled()
    page.repayAll()
    expect(page.data.previewText).toBe('¥0.00')
    await page.repay()
    expect(gateway.repayments.record).toHaveBeenCalledWith('s',25000,expect.objectContaining({sourceAccountId:'two',version:4}))
  })
  it('多个同名来源必须选择，双击只提交一次，超时重试的请求标识和时间相同',async()=>{
    const {page,gateway}=await mount('account')
    page.setData({view:'repay',id:'s'})
    await page.load()
    page.preview('10')
    await page.repay()
    expect(gateway.repayments.record).not.toHaveBeenCalled()
    page.selectSource({detail:{value:1}})
    gateway.repayments.record.mockResolvedValueOnce({ok:false,code:'timeout',message:'超时'})
    await Promise.all([page.repay(),page.repay()])
    expect(gateway.repayments.record).toHaveBeenCalledTimes(1)
    await page.repay()
    const [first,second]=gateway.repayments.record.mock.calls
    expect(first).toEqual(['s',1000,expect.objectContaining({sourceAccountId:'two',key:expect.any(String),occurredAt:expect.any(String)})])
    expect(second).toEqual(first)
  })
})

describe('报表和周期账',()=>{
  it('负值柱在基线下，零分母稳定，净退款不产生负扇区',()=>{
    const columns=bars([{label:'一',amountFen:-200},{label:'二',amountFen:300}])
    expect(columns[0]).toMatchObject({height:40,bottom:0,zero:40})
    expect(columns[1]).toMatchObject({height:60,bottom:40,zero:40})
    expect(distribution([{name:'退款',amountFen:-100}])[0]).toMatchObject({share:0,amountText:'-¥1.00'})
  })
  it('七日跨月，点击每日柱形切换选择',async()=>{
    const {page,gateway}=await mount('weekly')
    const daily=Array.from({length:7},(_,i)=>({date:new Date(Date.UTC(2026,7,31+i)).toISOString().slice(0,10),amountFen:i*100}))
    gateway.weeklyReports.current.mockResolvedValueOnce(ok({daily,status:'ready',categorySummary:[],spentFen:2100,incomeFen:6000,previousSpentFen:0,changePercent:0}))
    await page.load()
    expect(gateway.timeline.list).not.toHaveBeenCalled()
    expect(page.data).toMatchObject({incomeText:'¥60.00',balanceText:'¥39.00',changeText:''})
    expect(page.data.days.map((d:{label:string})=>d.label).join('')).toBe('一二三四五六日')
    page.chooseDay(event({index:2}))
    expect(page.data.days[page.data.selected].amountText).toBe('¥2.00')
  })
  it('未记录的月份和真实零结余区分，年度累计保留负结余',async()=>{
    const {page,gateway}=await mount('report')
    const base={incomeFen:0,spentFen:0,balanceFen:0,transactionCount:1}
    gateway.analytics.yearly.mockResolvedValueOnce(ok({periods:[{...base,period:'2026-01'},{...base,period:'2026-02',transactionCount:0},{...base,period:'2026-03',spentFen:1000,balanceFen:-1000}]}))
    page.setData({view:'yearly'})
    await page.load()
    expect(page.data.periods.map((r:{month:number})=>r.month)).toEqual([3,1])
    expect(page.data.balanceText).toBe('-¥10.00')
  })
  it('切换周期规则类型后只提交对应分类及日期字段',async()=>{
    const {page,gateway,store}=await mount('rules')
    store.capabilities.recurring=true
    gateway.categories.list.mockResolvedValueOnce(ok([{id:'food',kind:'expense'},{id:'salary',kind:'income'}]))
    page.setData({view:'recurring'})
    await page.load()
    page.openRecurringEditor()
    page.changeRecurringKind({detail:{value:1}})
    page.setData({recurringAmount:'90.06',recurringMerchant:'工资',recurringFrequencyIndex:1,recurringWeekdayIndex:2})
    await page.saveRecurringRule()
    const [input]=gateway.recurringRules.create.mock.calls[0]
    expect(input).toMatchObject({kind:'income',categoryId:'salary',frequency:'weekly',weekday:2,amountFen:9006})
    expect(input).not.toHaveProperty('monthday')
  })
  it('确认后重新读取到期实例，不重复确认',async()=>{
    const {page,gateway,store}=await mount('occurrence')
    store.capabilities.recurring=true
    const occurrence={bookId:'b',id:'o',merchant:'租金',ruleId:'r',scheduledAt:item.occurredAt,status:'pending',kind:'expense',amountFen:1000}
    gateway.recurringOccurrences.get.mockResolvedValueOnce(ok(occurrence)).mockResolvedValueOnce(ok({...occurrence,status:'confirmed'}))
    gateway.recurringOccurrences.confirm.mockResolvedValueOnce(ok({...occurrence,status:'confirmed'}))
    page.setData({id:'o'})
    await page.load()
    await Promise.all([page.act(event({action:'confirm'})),page.act(event({action:'confirm'}))])
    expect(gateway.recurringOccurrences.confirm).toHaveBeenCalledTimes(1)
    expect(page.data.occurrence.status).toBe('confirmed')
  })
})

describe('交互异常和跨用户保护',()=>{
  it('切换到同一家庭账本的另一用户后，禁止编辑前一用户的流水',async()=>{
    const {page,store,gateway}=await mount('record')
    await page.onLoad({id:item.id})
    store.session.accountId='another'
    await page.save()
    page.askDelete()
    await page.remove()
    expect(gateway.transactions.save).not.toHaveBeenCalled()
    expect(gateway.transactions.remove).not.toHaveBeenCalled()
  })
  it('来源为空时不能保存，返回新增账户后只使用真实账户',async()=>{
    const {page,gateway}=await mount('account')
    gateway.accounts.list.mockResolvedValueOnce(ok([credit]))
    page.setData({view:'repay',id:'s'})
    await page.load()
    expect(page.data.blocked).toContain('添加')
    page.preview('10')
    await page.repay()
    expect(gateway.repayments.record).not.toHaveBeenCalled()
    gateway.accounts.list.mockResolvedValueOnce(ok([cash,credit]))
    await page.load()
    expect(page.data.sources.map((a:{id:string})=>a.id)).toEqual(['one'])
  })
  it('只读成员不能新建周期账规则',async()=>{
    const {page,gateway,store}=await mount('rules')
    store.currentBook.role='viewer'
    store.capabilities.recurring=true
    page.setData({view:'recurring'})
    await page.load()
    page.openRecurringEditor()
    expect(page.data.recurringEditorOpen).toBe(false)
    await page.saveRecurringRule()
    expect(gateway.recurringRules.create).not.toHaveBeenCalled()
  })
  it('已关联还款撤销前强制确认，撤销使用原始展示版本',async()=>{
    const {page,gateway}=await mount('record')
    gateway.transactions.get.mockResolvedValueOnce(ok({...item,kind:'repayment',repaymentLink:'linked',statementId:'s'}))
    await page.onLoad({id:item.id})
    await page.remove()
    expect(gateway.transactions.remove).not.toHaveBeenCalled()
    page.askDelete()
    expect(page.data.confirmDelete).toBe(true)
    await page.remove()
    expect(gateway.transactions.remove).toHaveBeenCalledExactlyOnceWith(item.id,2)
  })
  it('选择待确认状态后向上一页回传条件，重置不更改原流水',async()=>{
    const {page,wx}=await mount('record')
    const emit=vi.fn()
    page.getOpenerEventChannel=()=>({emit})
    await page.onLoad({view:'filter',selected:'category-food'})
    expect(page.data.selected).toBe('category-food')
    page.resetFilter()
    expect(page.data.selected).toBe('all')
    page.chooseFilter(event({key:'pending'}))
    page.applyFilter()
    expect(emit).toHaveBeenCalledWith('applyFilter',expect.objectContaining({status:'pending'}))
    expect(wx.navigateBack).toHaveBeenCalled()
  })
  it('零收入且净退款时仍保留精确收支，图表不溢出',async()=>{
    const {page,gateway}=await mount('report')
    const period=new Date(Date.now()+28800000).toISOString().slice(0,7)
    gateway.analytics.monthly.mockResolvedValueOnce(ok({periods:[{period,transactionCount:1,incomeFen:0,spentFen:-512,balanceFen:512}]}))
    page.setData({view:'monthly'})
    await page.load()
    expect(page.data).toMatchObject({balanceText:'¥5.12',spentText:'-¥5.12',incomeText:'¥0.00',incomeWidth:0,spentWidth:100})
  })
  it('修改账户时只按选中的 ID 提交，更正负余额并保留锁定类型',async()=>{
    const {page,gateway}=await mount('account')
    const update=result(credit)
    Object.assign(gateway.accounts,{update})
    gateway.accounts.list.mockResolvedValueOnce(ok([{...credit,typeEditable:false}]))
    page.setData({view:'account-edit',id:credit.id})
    await page.load()
    page.inputAccountBalance({detail:{value:'-260.10'}})
    await page.saveAccount()
    expect(update).toHaveBeenCalledWith(credit.id,expect.objectContaining({balanceFen:-26010}))
    expect(update.mock.calls[0][1]).not.toHaveProperty('type')
  })
})

it('分类环图只画正支出，退款不占角度，单一类别完整闭合', () => {
  const refund = { name: '退货', amountFen: -1200 }
  const food = { name: '餐饮', amountFen: 800 }
  expect(ringGradient(distribution([refund]))).toBe('')
  const items = distribution([food, refund])
  expect(ringGradient(items)).toBe('conic-gradient(' + items[0].color + ' 0deg 360deg)')
  const paired = distribution([food, refund, { name: '通勤', amountFen: 800 }])
  const gradient = ringGradient(paired)
  expect(gradient).toContain(paired[0].color + ' 1deg 179deg')
  expect(gradient).toContain(paired[2].color + ' 181deg 359deg')
  expect(gradient).not.toContain(paired[1].color)
})
