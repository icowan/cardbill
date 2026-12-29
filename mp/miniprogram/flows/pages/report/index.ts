import type { BudgetInput, Category, GoalInput } from '../../../core/types'
import { formatMoney, parseAmountFen } from '../../../utils/format'
import { ledgerScope, canWrite, ledgerTime,dayText,openLedger } from '../../../pages/transactions/ledger'
import { distribution,bars,budgetRows,goalRows,periodRows } from '../../../pages/weekly/charts'

const app=getApp<IAppOption>()
const titles:Record<string,string>={action:'下周行动',budget:'本月预算',goal:'储蓄目标',reports:'报表',category:'分类报表',monthly:'月度现金流',yearly:'年度趋势'}
const currentPeriod=()=>ledgerTime().slice(0,7)
Page({
  data:{
    view:'action',title:'下周行动',bookId:'',bookName:'',writable:false,hiddenAmount:false,loading:true,error:'',
    actionText:'',nextWeek:'',savingAction:false,spentText:'',incomeText:'',balanceText:'',targetText:'',savedText:'',editingSpent:'',
    month:0,year:0,period:'',periods:[] as ReturnType<typeof periodRows>,columns:[] as ReturnType<typeof bars>,selected:0,
    incomeWidth:0,spentWidth:0,categories:[] as ReturnType<typeof distribution>,budgets:[] as ReturnType<typeof budgetRows>,goals:[] as ReturnType<typeof goalRows>,
    budgetCategories: [] as Category[], budgetCategoryOptions: [] as string[], budgetCategoryIndex: 0, budgetEditorOpen: false,
    addingBudgetCategory: false, budgetCategoryName: '', budgetLimit: '', savingBudget: false, editingBudgetId: '', budgetPeriod: '', budgetCategoryLabel: '',
    goalEditorOpen: false, goalName: '', goalTarget: '', goalSaved: '', goalDueDate: '', savingGoal: false, editingGoalId: '',
  },
  scope:'',
  sequence:0,
  onLoad(query:Record<string,string>) {
    const view=query.view||'action'
    this.setData({view,title:titles[view]||'报表'})
    void this.load()
  },
  onShow() {
    if (this.data.bookId && !this.valid()) { this.setData({loading:false,error:'账本已切换，请返回周刊'}); return }
    if (!this.data.loading && this.data.view==='reports') void this.load()
  },
  onUnload() { ++this.sequence; this.scope='closed' },
  valid(seq?:number) { return this.scope===ledgerScope() && (seq===undefined || seq===this.sequence) && this.data.bookId===app.globalData.store?.currentBookId },
  editable() { return this.valid() && this.data.writable && canWrite() },
  async load() {
    const seq=++this.sequence
    if (!app.globalData.store?.ready) await app.globalData.runtimeReady
    const {store,gateway}=app.globalData
    if (!this.scope) this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (this.scope!==ledgerScope() || !gateway || !bookId || this.data.bookId && !this.valid(seq)) { this.setData({loading:false,error:'请先返回周刊选择账本'}); return }
    const period=currentPeriod()
    const {view}=this.data
    this.setData({loading:true,error:'',bookId,bookName:store.currentBook?.name||'',writable:canWrite(),
      period,year:Number(period.slice(0,4)),month:Number(period.slice(5)),hiddenAmount:!!store.amountsHidden})
    if (view==='action') {
      const result=await gateway.weeklyReports.current()
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      const start=result.data.daily?.[0]?.date
      const date=Date.parse(start||'')
      const nextWeek=start?dayText(ledgerTime(date+7*86400000))+' – '+dayText(ledgerTime(date+13*86400000)):'下周'
      this.setData({loading:false,nextWeek,actionText:result.data.action,spentText:formatMoney(result.data.spentFen)})
      return
    }
    if (view==='budget') {
      const [result,list]=await Promise.all([gateway.budgets.list(),gateway.categories.list()])
      if (!this.valid(seq)) return
      if (!result.ok || !list.ok) { this.setData({loading:false,error:!result.ok?result.message:!list.ok?list.message:'未找到分类'}); return }
      const categories=list.data.filter(c=>c.kind==='expense')
      const budgets=budgetRows(result.data,period)
      const target=budgets.reduce((sum,b)=>sum+b.limitFen,0)
      const spent=budgets.reduce((sum,b)=>sum+b.spentFen,0)
      this.setData({loading:false,budgets,budgetCategories:categories,budgetCategoryOptions:[...categories.map(c=>c.name),'新增分类…'],
        targetText:formatMoney(target),spentText:formatMoney(spent),balanceText:formatMoney(target-spent)})
      return
    }
    if (view==='goal') {
      const result=await gateway.goals.list()
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      this.setData({loading:false,goals:goalRows(result.data),targetText:formatMoney(result.data.reduce((sum,g)=>sum+g.targetFen,0)),
        savedText:formatMoney(result.data.reduce((sum,g)=>sum+g.savedFen,0))})
      return
    }
    const result=await (view==='yearly'?gateway.analytics.yearly():view==='category'?gateway.analytics.byCategory():gateway.analytics.monthly())
    if (!this.valid(seq)) return
    if (!result.ok) { this.setData({loading:false,error:result.message}); return }
    if (view==='category') {
      const categories=distribution(result.data.points.map(p=>({name:p.label,amountFen:p.amountFen})))
      this.setData({loading:false,categories,spentText:formatMoney(result.data.totalFen??categories.reduce((sum,c)=>sum+c.amountFen,0))})
      return
    }
    const rows=periodRows(result.data)
    if (!rows.length) { this.setData({loading:false,error:'当前服务未返回完整收支明细'}); return }
    const periods=rows.filter(p=>p.transactionCount>0)
    if (view==='yearly') {
      const columns=bars(rows.map(p=>({label:String(p.month),amountFen:p.balanceFen,empty:!p.transactionCount})))
      const selected=Math.max(0,rows.findIndex(p=>p.period===(periods[periods.length-1]?.period||period)))
      this.setData({loading:false,periods:periods.reverse(),columns,selected,
        balanceText:formatMoney(rows.reduce((sum,p)=>sum+p.balanceFen,0)),
        incomeText:formatMoney(rows.reduce((sum,p)=>sum+p.incomeFen,0)),spentText:formatMoney(rows.reduce((sum,p)=>sum+p.spentFen,0))})
      return
    }
    const current=rows.find(p=>p.period===period)
    if (!current) { this.setData({loading:false,error:'未返回本月收支'}); return }
    const max=Math.max(1,current.incomeFen,Math.abs(current.spentFen))
    this.setData({loading:false,periods:periods.reverse(),incomeText:current.incomeText,spentText:current.spentText,balanceText:current.balanceText,
      incomeWidth:100*current.incomeFen/max,spentWidth:100*Math.abs(current.spentFen)/max})
  },
  chooseMonth(event:WechatMiniprogram.BaseEvent) { this.setData({selected:Number(event.currentTarget.dataset.index)}) },
  openView(event:WechatMiniprogram.BaseEvent) { wx.navigateTo({url:'/flows/pages/report/index?view='+event.currentTarget.dataset.view}) },
  openToday() { wx.switchTab({url:'/pages/today/index'}) },
  openTransactions() { openLedger(this.data.bookId,'all') },
  inputAction(event:WechatMiniprogram.Input) { this.setData({actionText:event.detail.value}) },
  async saveAction() {
    const gateway=app.globalData.gateway
    if (!gateway || !this.editable() || this.data.savingAction || !this.data.actionText.trim()) return
    this.setData({savingAction:true})
    const result=await gateway.weeklyReports.updateAction(this.data.actionText.trim())
    if (!this.valid()) return
    this.setData({savingAction:false})
    if (!result.ok) { wx.showToast({title:result.message,icon:'none'}); return }
    wx.showToast({title:'行动已更新',icon:'success'})
    wx.navigateBack()
  },
  newCategory() { this.setData({addingBudgetCategory:true,budgetCategoryIndex:this.data.budgetCategories.length}) },
  addBudget() { if (!this.editable()) return; this.setData({ budgetEditorOpen: true, editingBudgetId: '', budgetPeriod: currentPeriod(), budgetCategoryLabel: '', budgetCategoryIndex: 0, addingBudgetCategory: this.data.budgetCategories.length === 0, budgetCategoryName: '', budgetLimit: '' }) },
  editBudget(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || '')
    const budget = this.data.budgets.find(item => item.id === id)
    if (!budget || !this.editable()) return
    const budgetCategoryIndex = Math.max(0, this.data.budgetCategories.findIndex(item => item.id === budget.categoryId))
    this.setData({ budgetEditorOpen: true, editingBudgetId: budget.id, budgetPeriod: budget.period, editingSpent:formatMoney(budget.spentFen),budgetCategoryLabel: budget.category, budgetCategoryIndex, addingBudgetCategory: false, budgetCategoryName: '', budgetLimit: (budget.limitFen / 100).toFixed(2) })
  },
  changeBudgetCategory(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    this.setData({ budgetCategoryIndex: index, addingBudgetCategory: index === this.data.budgetCategories.length, budgetCategoryName: '' })
  },
  inputBudgetCategory(event: WechatMiniprogram.Input) { this.setData({ budgetCategoryName: event.detail.value }) },
  inputBudgetLimit(event: WechatMiniprogram.Input) { this.setData({ budgetLimit: event.detail.value }) },
  cancelBudget() { if (!this.data.savingBudget) this.setData({ budgetEditorOpen: false, editingBudgetId: '', budgetCategoryName: '', budgetLimit: '' }) },
  async saveBudget() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.editable() || this.data.savingBudget) return
    const limitFen = parseAmountFen(this.data.budgetLimit)
    if (limitFen===null) { wx.showToast({ title: '请输入有效预算金额', icon: 'none' }); return }
    this.setData({ savingBudget: true })
    const editingBudget = this.data.budgets.find(item => item.id === this.data.editingBudgetId)
    if (this.data.editingBudgetId && !editingBudget) { this.setData({savingBudget:false}); return }
    let category = editingBudget ? this.data.budgetCategories.find(item => item.id === editingBudget.categoryId) : this.data.budgetCategories[this.data.budgetCategoryIndex]
    if (!editingBudget && this.data.addingBudgetCategory) {
      const name = this.data.budgetCategoryName.trim()
      if (!name) { this.setData({ savingBudget: false }); wx.showToast({ title: '请输入分类名称', icon: 'none' }); return }
      const created = await gateway.categories.create({ name, kind: 'expense' })
      if (!this.valid()) return
      if (!created.ok) { this.setData({ savingBudget: false }); wx.showToast({ title: created.message, icon: 'none' }); return }
      category = created.data
      const options=[...this.data.budgetCategories,category]
      this.setData({budgetCategories:options,addingBudgetCategory:false,budgetCategoryIndex:options.length-1,budgetCategoryOptions:[...options.map(c=>c.name),'新增分类…']})
    }
    if (!category) { this.setData({ savingBudget: false }); wx.showToast({ title: '请选择预算分类', icon: 'none' }); return }
    const input: BudgetInput = { categoryId: category.id, category: category.name, limitFen, period: editingBudget?.period || this.data.budgetPeriod || currentPeriod() }
    if (editingBudget) input.id = editingBudget.id
    const saved = await gateway.budgets.save(input)
    if (!this.valid()) return
    this.setData({ savingBudget: false })
    if (!saved.ok) { wx.showToast({ title: saved.message, icon: 'none' }); return }
    this.setData({ budgetEditorOpen: false, editingBudgetId: '', budgetCategoryName: '', budgetLimit: '' })
    wx.showToast({ title: editingBudget ? '预算已更新' : '预算已保存', icon: 'success' })
    await this.load()
  },
  addGoal() { if (!this.editable()) return; const dueAt = new Date(ledgerTime()); dueAt.setUTCFullYear(dueAt.getUTCFullYear() + 1); this.setData({ goalEditorOpen: true, editingGoalId: '', goalName: '', goalTarget: '', goalSaved: '0.00', goalDueDate: dueAt.toISOString().slice(0, 10) }) },
  editGoal(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || '')
    const goal = this.data.goals.find(item => item.id === id)
    if (!goal || !this.editable()) return
    this.setData({ goalEditorOpen: true, editingGoalId: goal.id, goalName: goal.name, goalTarget: (goal.targetFen / 100).toFixed(2), goalSaved: (goal.savedFen / 100).toFixed(2), goalDueDate: ledgerTime(Date.parse(goal.dueAt)).slice(0,10) })
  },
  inputGoalName(event: WechatMiniprogram.Input) { this.setData({ goalName: event.detail.value }) },
  inputGoalTarget(event: WechatMiniprogram.Input) { this.setData({ goalTarget: event.detail.value }) },
  inputGoalSaved(event: WechatMiniprogram.Input) { this.setData({ goalSaved: event.detail.value }) },
  changeGoalDueDate(event: WechatMiniprogram.PickerChange) { this.setData({ goalDueDate: String(event.detail.value) }) },
  cancelGoal() { if (!this.data.savingGoal) this.setData({ goalEditorOpen: false, editingGoalId: '', goalName: '', goalTarget: '', goalSaved: '', goalDueDate: '' }) },
  async saveGoal() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.editable() || this.data.savingGoal) return
    const name = this.data.goalName.trim()
    const targetFen = parseAmountFen(this.data.goalTarget)
    const savedFen = parseAmountFen(this.data.goalSaved)
    if (!name) { wx.showToast({ title: '请输入目标名称', icon: 'none' }); return }
    if (!targetFen) { wx.showToast({ title: '请输入有效目标金额', icon: 'none' }); return }
    if (savedFen===null) { wx.showToast({ title: '请输入有效已存金额', icon: 'none' }); return }
    if (!/^\d{4}-\d{2}-\d{2}$/.test(this.data.goalDueDate) || Number.isNaN(Date.parse(`${this.data.goalDueDate}T23:59:59+08:00`))) { wx.showToast({ title: '请选择有效目标日期', icon: 'none' }); return }
    this.setData({ savingGoal: true })
    const input: GoalInput = { name, targetFen, savedFen, dueAt: `${this.data.goalDueDate}T23:59:59+08:00` }
    if (this.data.editingGoalId) input.id = this.data.editingGoalId
    const saved = await gateway.goals.save(input)
    if (!this.valid()) return
    this.setData({ savingGoal: false })
    if (!saved.ok) { wx.showToast({ title: saved.message, icon: 'none' }); return }
    const updated = Boolean(this.data.editingGoalId)
    this.setData({ goalEditorOpen: false, editingGoalId: '', goalName: '', goalTarget: '', goalSaved: '', goalDueDate: '' })
    wx.showToast({ title: updated ? '目标已更新' : '目标已保存', icon: 'success' })
    await this.load()
  },
})
