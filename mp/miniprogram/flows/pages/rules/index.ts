import type { Account, Capabilities, Category, CategoryRule, CategoryRuleInput, RecurringFrequency, RecurringRule, RecurringRuleInput } from '../../../core/types'
import { ledgerScope, canWrite, ledgerTime, dayText, openLedger } from '../../../pages/transactions/ledger'
import { formatMoney, parseAmountFen, categoryIcon } from '../../../utils/format'

const app = getApp<IAppOption>()
type RuleView = 'category' | 'recurring'
type CategoryRuleRow = CategoryRule & { categoryName: string; icon:ReturnType<typeof categoryIcon> }
type RecurringRuleRow = RecurringRule & { categoryName: string; accountName: string; amountText: string; nextText: string; frequencyText: string; icon:ReturnType<typeof categoryIcon> }

const frequencyOptions: Array<{ value: RecurringFrequency; label: string }> = [{ value: 'daily', label: '每天' }, { value: 'weekly', label: '每周' }, { value: 'monthly', label: '每月' }]
const weekdayOptions = [{ value: 0, label: '周日' }, { value: 1, label: '周一' }, { value: 2, label: '周二' }, { value: 3, label: '周三' }, { value: 4, label: '周四' }, { value: 5, label: '周五' }, { value: 6, label: '周六' }]
const kindOptions = [{ value: 'expense', label: '支出' }, { value: 'income', label: '收入' }]

function todayInput(): string {
  return ledgerTime().slice(0,10)
}

Page({
  data: {
    view: 'category' as RuleView,
    loading: true, bookId:'',writable:false,hiddenAmount:false,initialId:'',recurringCategories:[] as Category[],
    error: '',
    unavailable: false,
    capabilities: null as Capabilities | null,
    categories: [] as Category[],
    accounts: [] as Account[],
    categoryRules: [] as CategoryRuleRow[],
    recurringRules: [] as RecurringRuleRow[],
    categoryEditorOpen: false,
    categoryEditingId: '',
    categoryMerchant: '',
    categoryPriority: '10',
    categoryIndex: 0,
    categoryEnabled: true,
    recurringEditorOpen: false,
    recurringEditingId: '',
    recurringKindIndex: 0,
    recurringFrequencyIndex: 2,
    recurringInterval: '1',
    recurringLocalTime: '09:00',
    recurringWeekdayIndex: 1,
    recurringMonthday: '1',
    recurringMerchant: '',
    recurringAmount: '',
    recurringAccountIndex: 0,
    recurringCategoryIndex: 0,
    recurringStartDate: todayInput(),
    recurringEndDate: '',
    recurringEnabled: true,
    kindOptions,
    frequencyOptions,
    weekdayOptions,
    saving: false,
    deletingId: '',
  },
  onLoad(query: Record<string, string>) {
    const view = query.view === 'recurring' ? 'recurring' : 'category'
    this.setData({ view,initialId:query.id||'' })
    void this.load()
  },
  async capabilityState(gateway: NonNullable<IAppOption['globalData']['gateway']>): Promise<Capabilities | null> {
    const current = app.globalData.store?.capabilities
    if (current) return current
    const result = await gateway.capabilities.get()
    return result.ok ? result.data : null
  },
  scope:'',
  sequence:0,
  onUnload() { ++this.sequence; this.scope='closed' },
  onShow() { if (this.data.bookId && !this.valid()) this.setData({error:'账本已切换，请返回重新打开',loading:false}) },
  valid(seq?:number) { return this.scope===ledgerScope() && (seq===undefined || seq===this.sequence) && !!this.data.bookId && this.data.bookId===app.globalData.store?.currentBookId },
  editable() { return this.valid() && !this.data.loading && !this.data.saving && !this.data.deletingId && this.data.writable && canWrite() },
  pending() { openLedger(this.data.bookId,'pending') },
  clearEnd() { this.setData({recurringEndDate:''}) },
  async load() {
    const seq=++this.sequence
    if (!app.globalData.store?.ready) await app.globalData.runtimeReady
    const {store,gateway}=app.globalData
    if (!this.scope) this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (this.scope!==ledgerScope() || !bookId || this.data.bookId && !this.valid(seq)) { this.setData({error:'请先返回选择账本',loading:false}); return }
    this.setData({bookId,writable:canWrite(),hiddenAmount:!!store.amountsHidden,error:'',loading:true})
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const capabilities = await this.capabilityState(gateway)
    if (!this.valid(seq)) return
    const enabled = this.data.view === 'category' ? capabilities?.rules : capabilities?.recurring
    if (!capabilities || !enabled) { this.setData({ loading: false, capabilities, unavailable: true }); return }
    this.setData({ capabilities, unavailable: false, error: '' })
    if (this.data.view === 'category') {
      const [rules, categories] = await Promise.all([gateway.categoryRules.list(), gateway.categories.list()])
      if (!this.valid(seq)) return
      if (!rules.ok) { this.setData({ loading: false, error: rules.message }); return }
      if (!categories.ok) { this.setData({ loading: false, error: categories.message }); return }
      this.setData({ loading: false, categories: categories.data, categoryRules: rules.data.filter(r=>r.bookId===bookId).map(rule => ({ ...rule,icon:categoryIcon(rule.merchant+' '+categories.data.find(c=>c.id===rule.categoryId)?.name), categoryName: categories.data.find(category => category.id === rule.categoryId)?.name ?? '未找到分类' })) })
      return
    }
    const [rules, categories, accounts] = await Promise.all([gateway.recurringRules.list(), gateway.categories.list(), gateway.accounts.list()])
    if (!this.valid(seq)) return
    if (!rules.ok) { this.setData({ loading: false, error: rules.message }); return }
    if (!categories.ok) { this.setData({ loading: false, error: categories.message }); return }
    if (!accounts.ok) { this.setData({ loading: false, error: accounts.message }); return }
    const recurringRules=rules.data.filter(r=>r.bookId===bookId).map(rule=>{
      const next=rule.nextOccurrenceAt ? ledgerTime(Date.parse(rule.nextOccurrenceAt)) : ''
      const categoryName=categories.data.find(category=>category.id===rule.categoryId)?.name||'未找到分类'
      const interval=rule.interval>1?' '+rule.interval+' ':''
      const frequencyText=rule.frequency==='monthly'?'每'+interval+'月 '+rule.monthday+' 日':rule.frequency==='weekly'?'每'+interval+weekdayOptions[rule.weekday||0].label:'每'+interval+'天'
      return {...rule,categoryName,frequencyText,icon:categoryIcon(rule.merchant+' '+categoryName),accountName:accounts.data.find(a=>a.id===rule.accountId)?.name||'未找到账户',
        amountText:formatMoney(rule.amountFen),nextText:next?dayText(next)+' '+next.slice(11,16):rule.enabled?'待生成':'已暂停'}
    })
    this.setData({loading:false,categories:categories.data,accounts:accounts.data,recurringRules})
    if (this.data.initialId) {
      const id=this.data.initialId
      this.setData({initialId:''})
      if (recurringRules.some(rule=>rule.id===id)) this.openRecurringEditor(undefined,id)
      else this.setData({error:'规则已移除或不存在'})
    }
  },
  switchView(event: WechatMiniprogram.BaseEvent) {
    if (this.data.saving || this.data.deletingId) return
    const view = String(event.currentTarget.dataset.view || 'category') as RuleView
    this.setData({ view, loading: true, error: '', categoryEditorOpen: false, recurringEditorOpen: false })
    void this.load()
  },
  openCategoryEditor(event?: WechatMiniprogram.BaseEvent) {
    if (!this.editable()) return
    const id = String(event?.currentTarget.dataset.id || '')
    const rule = this.data.categoryRules.find(item => item.id === id)
    if (id && !rule) return
    this.setData({ categoryEditorOpen: true, categoryEditingId: id, categoryMerchant: rule?.merchant ?? '', categoryPriority: String(rule?.priority ?? 10), categoryIndex: rule ? this.data.categories.findIndex(category => category.id === rule.categoryId) : 0, categoryEnabled: rule?.enabled ?? true })
  },
  inputCategoryMerchant(event: WechatMiniprogram.Input) { this.setData({ categoryMerchant: event.detail.value }) },
  inputCategoryPriority(event: WechatMiniprogram.Input) { this.setData({ categoryPriority: event.detail.value }) },
  changeCategory(event: WechatMiniprogram.PickerChange) { this.setData({ categoryIndex: Number(event.detail.value) }) },
  changeCategoryEnabled(event: WechatMiniprogram.SwitchChange) { this.setData({ categoryEnabled: event.detail.value }) },
  cancelCategoryEditor() { this.setData({ categoryEditorOpen: false, categoryEditingId: '' }) },
  async saveCategoryRule() {
    if (!this.editable()) return
    const gateway = app.globalData.gateway
    const category = this.data.categories[this.data.categoryIndex]
    const priority = Number(this.data.categoryPriority)
    if (!gateway || !this.data.categoryPriority.trim() || !this.data.categoryMerchant.trim() || !category || !Number.isInteger(priority) || priority < 0) { wx.showToast({ title: '请填写关键字、分类和有效优先级', icon: 'none' }); return }
    const editingId = this.data.categoryEditingId
    const input: CategoryRuleInput = { merchant: this.data.categoryMerchant.trim(), categoryId: category.id, priority, enabled: this.data.categoryEnabled }
    this.setData({ saving: true })
    const result = editingId ? await gateway.categoryRules.update(editingId, input) : await gateway.categoryRules.create(input)
    if (!this.valid()) return
    this.setData({ saving: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ categoryEditorOpen: false, categoryEditingId: '', loading: true })
    wx.showToast({ title: editingId ? '分类规则已更新' : '分类规则已添加', icon: 'success' })
    await this.load()
  },
  deleteCategoryRule(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || '')
    const gateway = app.globalData.gateway
    if (!gateway || !id || !this.editable()) return
    wx.showModal({ title: '删除这条分类规则？', content: '已存在的流水不会被改写，只会停止以后使用这条规则。', confirmColor: '#c33d36', success: async result => {
      if (!result.confirm || !this.editable()) return
      this.setData({ deletingId: id })
      const response = await gateway.categoryRules.remove(id)
      if (!this.valid()) return
      this.setData({ deletingId: '' })
      if (!response.ok) { wx.showToast({ title: response.message, icon: 'none' }); return }
      wx.showToast({ title: '分类规则已删除', icon: 'success' })
      this.setData({ loading: true,categoryEditorOpen:false,recurringEditorOpen:false })
      await this.load()
    } })
  },
  async toggleCategoryRule(event: WechatMiniprogram.SwitchChange) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const rule = this.data.categoryRules.find(item => item.id === id)
    if (!gateway || !rule || !this.editable()) return
    const category = this.data.categories.find(item => item.id === rule.categoryId)
    if (!category) return
    this.setData({ saving: true })
    const result = await gateway.categoryRules.update(id, { merchant: rule.merchant, categoryId: rule.categoryId, priority: rule.priority, enabled: event.detail.value })
    if (!this.valid()) return
    this.setData({ saving: false })
    if (!result.ok) wx.showToast({ title: result.message, icon: 'none' })
    await this.load()
  },
  openRecurringEditor(event?: WechatMiniprogram.BaseEvent, initialId="") {
    if (!this.editable()) return
    const id = String(event?.currentTarget.dataset.id || initialId)
    const rule = this.data.recurringRules.find(item => item.id === id)
    if (id && !rule) return
    const frequencyIndex = Math.max(0, frequencyOptions.findIndex(option => option.value === (rule?.frequency ?? 'monthly')))
    const kindIndex = Math.max(0, kindOptions.findIndex(option => option.value === (rule?.kind ?? 'expense')))
    const accountIndex = rule ? this.data.accounts.findIndex(account => account.id === rule.accountId) : 0
    const recurringCategories=this.data.categories.filter(c=>c.kind===kindOptions[kindIndex].value)
    const categoryIndex = rule ? recurringCategories.findIndex(category => category.id === rule.categoryId) : 0
    const weekdayIndex = Math.max(0, weekdayOptions.findIndex(option => option.value === (rule?.weekday ?? 1)))
    this.setData({ recurringEditorOpen: true, recurringCategories, recurringEditingId: id, recurringKindIndex: kindIndex, recurringFrequencyIndex: frequencyIndex, recurringInterval: String(rule?.interval ?? 1), recurringLocalTime: rule?.localTime ?? '09:00', recurringWeekdayIndex: weekdayIndex, recurringMonthday: String(rule?.monthday ?? 1), recurringMerchant: rule?.merchant ?? '', recurringAmount: rule ? (rule.amountFen / 100).toFixed(2) : '', recurringAccountIndex: accountIndex, recurringCategoryIndex: categoryIndex, recurringStartDate: rule?.startDate ?? todayInput(), recurringEndDate: rule?.endDate ?? '', recurringEnabled: rule?.enabled ?? true })
  },
  inputRecurringInterval(event: WechatMiniprogram.Input) { this.setData({ recurringInterval: event.detail.value }) },
  inputRecurringTime(event: WechatMiniprogram.Input) { this.setData({ recurringLocalTime: event.detail.value }) },
  inputRecurringMonthday(event: WechatMiniprogram.Input) { this.setData({ recurringMonthday: event.detail.value }) },
  inputRecurringMerchant(event: WechatMiniprogram.Input) { this.setData({ recurringMerchant: event.detail.value }) },
  inputRecurringAmount(event: WechatMiniprogram.Input) { this.setData({ recurringAmount: event.detail.value }) },
  inputRecurringStart(event: WechatMiniprogram.Input) { this.setData({ recurringStartDate: event.detail.value }) },
  inputRecurringEnd(event: WechatMiniprogram.Input) { this.setData({ recurringEndDate: event.detail.value }) },
  changeRecurringKind(event: WechatMiniprogram.PickerChange) { const recurringKindIndex=Number(event.detail.value); this.setData({recurringKindIndex,recurringCategories:this.data.categories.filter(c=>c.kind===kindOptions[recurringKindIndex].value),recurringCategoryIndex:0}) },
  changeRecurringFrequency(event: WechatMiniprogram.PickerChange) { this.setData({ recurringFrequencyIndex: Number(event.detail.value) }) },
  changeRecurringWeekday(event: WechatMiniprogram.PickerChange) { this.setData({ recurringWeekdayIndex: Number(event.detail.value) }) },
  changeRecurringAccount(event: WechatMiniprogram.PickerChange) { this.setData({ recurringAccountIndex: Number(event.detail.value) }) },
  changeRecurringCategory(event: WechatMiniprogram.PickerChange) { this.setData({ recurringCategoryIndex: Number(event.detail.value) }) },
  changeRecurringEnabled(event: WechatMiniprogram.SwitchChange) { this.setData({ recurringEnabled: event.detail.value }) },
  cancelRecurringEditor() { this.setData({ recurringEditorOpen: false, recurringEditingId: '' }) },
  async saveRecurringRule() {
    if (!this.editable()) return
    const gateway = app.globalData.gateway
    const frequency = frequencyOptions[this.data.recurringFrequencyIndex]?.value
    const kind = kindOptions[this.data.recurringKindIndex]?.value
    const account = this.data.accounts[this.data.recurringAccountIndex]
    const category = this.data.recurringCategories[this.data.recurringCategoryIndex]
    const interval = Number(this.data.recurringInterval)
    const amountFen = parseAmountFen(this.data.recurringAmount)
    const monthday = Number(this.data.recurringMonthday)
    if (!gateway || !frequency || !kind || !account || !category || !this.data.recurringMerchant.trim() || !/^\d{2}:\d{2}$/.test(this.data.recurringLocalTime) || !/^\d{4}-\d{2}-\d{2}$/.test(this.data.recurringStartDate) || !Number.isInteger(interval) || interval < 1 || !amountFen || (this.data.recurringEndDate && this.data.recurringEndDate<this.data.recurringStartDate) || (frequency === 'monthly' && (!Number.isInteger(monthday) || monthday < 1 || monthday > 31)) || (frequency === 'weekly' && this.data.recurringWeekdayIndex < 0)) { wx.showToast({ title: '请填写完整且有效的周期账信息', icon: 'none' }); return }
    const editingId = this.data.recurringEditingId
    const input: RecurringRuleInput = { kind, frequency, interval, localTime: this.data.recurringLocalTime, merchant: this.data.recurringMerchant.trim(), amountFen, accountId: account.id, categoryId: category.id, startDate: this.data.recurringStartDate, enabled: this.data.recurringEnabled, ...(frequency === 'weekly' ? { weekday: weekdayOptions[this.data.recurringWeekdayIndex].value } : {}), ...(frequency === 'monthly' ? { monthday } : {}), ...(this.data.recurringEndDate.trim() ? { endDate: this.data.recurringEndDate.trim() } : {}) }
    this.setData({ saving: true })
    const result = editingId ? await gateway.recurringRules.update(editingId, input) : await gateway.recurringRules.create(input)
    if (!this.valid()) return
    this.setData({ saving: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ recurringEditorOpen: false, recurringEditingId: '', loading: true })
    wx.showToast({ title: editingId ? '周期账规则已更新' : '周期账规则已添加', icon: 'success' })
    await this.load()
  },
  deleteRecurringRule(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || '')
    const gateway = app.globalData.gateway
    if (!gateway || !id || !this.editable()) return
    wx.showModal({ title: '删除这条周期账规则？', content: '已生成的待确认项不会自动入账。', confirmColor: '#c33d36', success: async result => {
      if (!result.confirm || !this.editable()) return
      this.setData({ deletingId: id })
      const response = await gateway.recurringRules.remove(id)
      if (!this.valid()) return
      this.setData({ deletingId: '' })
      if (!response.ok) { wx.showToast({ title: response.message, icon: 'none' }); return }
      wx.showToast({ title: '周期账规则已删除', icon: 'success' })
      this.setData({ loading: true,categoryEditorOpen:false,recurringEditorOpen:false })
      await this.load()
    } })
  },
  async toggleRecurringRule(event: WechatMiniprogram.SwitchChange) {
    const gateway = app.globalData.gateway
    const id = String(event.currentTarget.dataset.id || '')
    const rule = this.data.recurringRules.find(item => item.id === id)
    if (!gateway || !rule || !this.editable()) return
    const input: RecurringRuleInput = { kind: rule.kind, frequency: rule.frequency, interval: rule.interval, localTime: rule.localTime, merchant: rule.merchant, amountFen: rule.amountFen, accountId: rule.accountId, categoryId: rule.categoryId, startDate: rule.startDate, enabled: event.detail.value, ...(rule.weekday === undefined ? {} : { weekday: rule.weekday }), ...(rule.monthday === undefined ? {} : { monthday: rule.monthday }), ...(rule.endDate ? { endDate: rule.endDate } : {}) }
    this.setData({ saving: true })
    const result = await gateway.recurringRules.update(id, input)
    if (!this.valid()) return
    this.setData({ saving: false })
    if (!result.ok) wx.showToast({ title: result.message, icon: 'none' })
    await this.load()
  },
})
