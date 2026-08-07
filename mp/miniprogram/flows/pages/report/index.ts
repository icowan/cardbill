import type { AnalyticsSnapshot, Budget, Category, Goal, WeeklyReport } from '../../../core/types'
import { formatMoney } from '../../../utils/format'

const app = getApp<IAppOption>()

const titles: Record<string, string> = { action: '下周行动', budget: '预算', goal: '储蓄目标', monthly: '月度现金流', category: '分类报表', yearly: '年度报表' }

function currentPeriod(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
}

Page({
  data: {
    view: 'action', title: '下周行动', loading: true, error: '', report: null as WeeklyReport | null, analytics: null as AnalyticsSnapshot | null,
    points: [] as Array<{ label: string; amountText: string; height: number }>, budgets: [] as Budget[], goals: [] as Goal[], actionText: '',
    budgetCategories: [] as Category[], budgetCategoryOptions: [] as string[], budgetCategoryIndex: 0, budgetEditorOpen: false,
    addingBudgetCategory: false, budgetCategoryName: '', budgetLimit: '', savingBudget: false,
    goalEditorOpen: false, goalName: '', goalTarget: '', savingGoal: false,
  },
  onLoad(query: Record<string, string>) { const view = query.view ?? 'action'; this.setData({ view, title: titles[view] ?? '报表' }); void this.load() },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    if (this.data.view === 'action') { const result = await gateway.weeklyReports.current(); this.setData(result.ok ? { loading: false, report: result.data, actionText: result.data.action } : { loading: false, error: result.message }); return }
    if (this.data.view === 'budget') {
      const [budgetsResult, categoriesResult] = await Promise.all([gateway.budgets.list(), gateway.categories.list()])
      if (!budgetsResult.ok || !categoriesResult.ok) { this.setData({ loading: false, error: !budgetsResult.ok ? budgetsResult.message : categoriesResult.ok ? '' : categoriesResult.message }); return }
      const categories = categoriesResult.data.filter(item => item.kind === 'expense')
      this.setData({ loading: false, budgets: budgetsResult.data, budgetCategories: categories, budgetCategoryOptions: [...categories.map(item => item.name), '新增分类…'], budgetCategoryIndex: 0, addingBudgetCategory: categories.length === 0 })
      return
    }
    if (this.data.view === 'goal') { const result = await gateway.goals.list(); this.setData(result.ok ? { loading: false, goals: result.data } : { loading: false, error: result.message }); return }
    const result = this.data.view === 'yearly' ? await gateway.analytics.yearly() : this.data.view === 'category' ? await gateway.analytics.byCategory() : await gateway.analytics.monthly()
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    const max = Math.max(...result.data.points.map(item => item.amountFen), 1)
    this.setData({ loading: false, analytics: result.data, points: result.data.points.map(item => ({ label: item.label, amountText: formatMoney(item.amountFen), height: Math.max(12, Math.round(item.amountFen / max * 100)) })) })
  },
  retry() { this.setData({ loading: true, error: '' }); void this.load() },
  inputAction(event: WechatMiniprogram.Input) { this.setData({ actionText: event.detail.value }) },
  async saveAction() { const gateway = app.globalData.gateway; if (!gateway) return; const result = await gateway.weeklyReports.updateAction(this.data.actionText); wx.showToast({ title: result.ok ? '行动已更新' : result.message, icon: result.ok ? 'success' : 'none' }) },
  addBudget() { this.setData({ budgetEditorOpen: true, budgetCategoryIndex: 0, addingBudgetCategory: this.data.budgetCategories.length === 0, budgetCategoryName: '', budgetLimit: '' }) },
  changeBudgetCategory(event: WechatMiniprogram.PickerChange) {
    const index = Number(event.detail.value)
    this.setData({ budgetCategoryIndex: index, addingBudgetCategory: index === this.data.budgetCategories.length, budgetCategoryName: '' })
  },
  inputBudgetCategory(event: WechatMiniprogram.Input) { this.setData({ budgetCategoryName: event.detail.value }) },
  inputBudgetLimit(event: WechatMiniprogram.Input) { this.setData({ budgetLimit: event.detail.value }) },
  cancelBudget() { if (!this.data.savingBudget) this.setData({ budgetEditorOpen: false, budgetCategoryName: '', budgetLimit: '' }) },
  async saveBudget() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.savingBudget) return
    const limitFen = Math.round(Number(this.data.budgetLimit) * 100)
    if (!Number.isFinite(limitFen) || limitFen <= 0) { wx.showToast({ title: '请输入有效预算金额', icon: 'none' }); return }
    this.setData({ savingBudget: true })
    let category = this.data.budgetCategories[this.data.budgetCategoryIndex]
    if (this.data.addingBudgetCategory) {
      const name = this.data.budgetCategoryName.trim()
      if (!name) { this.setData({ savingBudget: false }); wx.showToast({ title: '请输入分类名称', icon: 'none' }); return }
      const created = await gateway.categories.create({ name, kind: 'expense' })
      if (!created.ok) { this.setData({ savingBudget: false }); wx.showToast({ title: created.message, icon: 'none' }); return }
      category = created.data
    }
    if (!category) { this.setData({ savingBudget: false }); wx.showToast({ title: '请选择预算分类', icon: 'none' }); return }
    const saved = await gateway.budgets.save({ id: '', categoryId: category.id, category: category.name, limitFen, spentFen: 0, period: currentPeriod() })
    this.setData({ savingBudget: false })
    if (!saved.ok) { wx.showToast({ title: saved.message, icon: 'none' }); return }
    this.setData({ budgetEditorOpen: false, budgetCategoryName: '', budgetLimit: '' })
    wx.showToast({ title: '预算已保存', icon: 'success' })
    void this.load()
  },
  addGoal() { this.setData({ goalEditorOpen: true, goalName: '', goalTarget: '' }) },
  inputGoalName(event: WechatMiniprogram.Input) { this.setData({ goalName: event.detail.value }) },
  inputGoalTarget(event: WechatMiniprogram.Input) { this.setData({ goalTarget: event.detail.value }) },
  cancelGoal() { if (!this.data.savingGoal) this.setData({ goalEditorOpen: false, goalName: '', goalTarget: '' }) },
  async saveGoal() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.savingGoal) return
    const name = this.data.goalName.trim()
    const targetFen = Math.round(Number(this.data.goalTarget) * 100)
    if (!name) { wx.showToast({ title: '请输入目标名称', icon: 'none' }); return }
    if (!Number.isFinite(targetFen) || targetFen <= 0) { wx.showToast({ title: '请输入有效目标金额', icon: 'none' }); return }
    this.setData({ savingGoal: true })
    const dueAt = new Date()
    dueAt.setFullYear(dueAt.getFullYear() + 1)
    const saved = await gateway.goals.save({ id: '', name, targetFen, savedFen: 0, dueAt: dueAt.toISOString() })
    this.setData({ savingGoal: false })
    if (!saved.ok) { wx.showToast({ title: saved.message, icon: 'none' }); return }
    this.setData({ goalEditorOpen: false, goalName: '', goalTarget: '' })
    wx.showToast({ title: '目标已保存', icon: 'success' })
    void this.load()
  },
})
