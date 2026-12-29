import type { Account, Book, NotificationPreferences, NotificationTemplateState, OnboardingInput } from '../../../core/types'
import { formatMoney, parseAmountFen } from '../../../utils/format'

const app = getApp<IAppOption>()

const steps = [
  { title: '想先管好哪件事？', subtitle: '选择一个最想关注的目标。' },
  { title: '每月收支大约多少？', subtitle: '先填个大概，之后可以再调整。' },
  { title: '这本账和谁一起记？', subtitle: '家庭成员看不到你的个人账本。' },
  { title: '带入常用账户', subtitle: '选择日常使用的账户，不需要填写完整卡号。' },
  { title: '希望收到哪些提醒？', subtitle: '只在选中的时间提醒你。' },
  { title: '确认账本信息', subtitle: '点按条目可以回去修改。' },
]

const goalOptions = [
  { value: 'control_spending', label: '控制某类支出', detail: '先设一项分类预算', icon: 'chart-pie', tone: 'orange' },
  { value: 'track_card_debt', label: '掌握信用卡欠款', detail: '看清每张卡还要还多少', icon: 'credit-card', tone: 'blue' },
  { value: 'plan_repayment', label: '安排还款', detail: '按到期时间规划支出', icon: 'calendar-check', tone: 'violet' },
  { value: 'increase_savings', label: '判断每月能存多少', detail: '给储蓄目标留出空间', icon: 'piggy-bank', tone: 'green' },
]

const kindOptions = [
  { value: 'personal', label: '个人账本', detail: '只有你能看到这本账', icon: 'user-round', tone: 'orange' },
  { value: 'family', label: '家庭账本', detail: '邀请家人一起记账，按角色分享', icon: 'users', tone: 'blue' },
]

const accountOptions: Array<{ value: Account['type']; label: string }> = [
  { value: 'debit', label: '储蓄卡' },
  { value: 'credit', label: '信用卡' },
  { value: 'cash', label: '现金或零钱' },
  { value: 'loan', label: '贷款' },
]

const emptyAccount = { name: '', type: 'debit' as Account['type'], institution: '', openingBalanceFen: 0 }
type TemplateEntry = { code: string; template: NotificationTemplateState }

function defaultDraft(): OnboardingInput {
  return {
    primaryGoal: 'control_spending',
    book: { name: '我的明账', kind: 'personal' },
    baseline: { monthlyIncomeFen: 0, monthlyFixedCostsFen: 0, monthlyGoalFen: 0 },
    accounts: [],
    reminders: { weeklyReportReminder: true, cardDueReminder: true, subscriptionDecisions: {} },
  }
}

function remainder(baseline: OnboardingInput['baseline']) {
  return formatMoney(baseline.monthlyIncomeFen - baseline.monthlyFixedCostsFen - baseline.monthlyGoalFen)
}

Page({
  data: {
    step: 0,
    total: steps.length,
    title: steps[0].title,
    subtitle: steps[0].subtitle,
    mode: 'setup',
    loading: false,
    readError: '',
    createdBookId: '',
    editing: false,
    showAccount: false,
    quickAccounts: [{ name: '微信钱包', selected: false }, { name: '支付宝余额', selected: false }, { name: '现金', selected: false }],
    steps,
    goalLabel: goalOptions[0].label,
    remainder: formatMoney(0),
    saving: false,
    error: '',
    draft: defaultDraft(),
    accountDraft: emptyAccount,
    goalOptions,
    kindOptions,
    accountOptions,
    incomeYuan: '',
    fixedCostsYuan: '',
    goalYuan: '',
    accountBalanceYuan: '',
    templatesLoaded: false,
    templateError: '',
    oneTimeTemplates: [] as TemplateEntry[],
    longTermTemplates: [] as TemplateEntry[],
    authorizing: false,
  },
  onLoad(query: Record<string, string>) {
    const active = app.globalData.store?.session?.status === 'active'
    if (active || query.mode === 'baseline' || query.mode === 'book') {
      const baseline = query.mode === 'baseline' || query.step === '2'
      this.setData({ mode: baseline ? 'baseline' : 'book' })
      this.showStep(baseline ? 1 : 2)
      if (baseline) void this.loadBaseline()
      return
    }
    const step = Number(query.step) - 1
    this.showStep(steps[step] ? step : 0)
  },
  async loadBaseline() {
    this.setData({ loading: true, readError: '' })
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, readError: '运行时尚未就绪' }); return }
    const result = await gateway.baselines.get()
    if (!result.ok) { this.setData({ loading: false, readError: result.message }); return }
    const baseline = result.data
    this.setData({
      loading: false, 'draft.baseline': baseline, remainder: remainder(baseline),
      incomeYuan: String(baseline.monthlyIncomeFen / 100), fixedCostsYuan: String(baseline.monthlyFixedCostsFen / 100),
      goalYuan: String(baseline.monthlyGoalFen / 100),
    })
  },
  editStep(event: WechatMiniprogram.BaseEvent) {
    this.setData({ editing: true })
    this.showStep(Number(event.currentTarget.dataset.step))
  },
  showStep(step: number) {
    const item = steps[step]
    this.setData({ step, title: item.title, subtitle: item.subtitle, error: '' })
    if (step === 4 && !this.data.templatesLoaded) void this.loadTemplates()
  },
  setTemplateGroups(preferences: NotificationPreferences) {
    const entries = Object.entries(preferences.templates).map(([code, template]) => ({ code, template }))
    this.setData({ templatesLoaded: true, templateError: '', oneTimeTemplates: entries.filter(item => item.template.mode === 'one_time'), longTermTemplates: entries.filter(item => item.template.mode === 'long_term') })
    if (!preferences.templates.weekly_report) this.setData({ 'draft.reminders.weeklyReportReminder': false })
    if (!preferences.templates.card_due) this.setData({ 'draft.reminders.cardDueReminder': false })
  },
  async loadTemplates() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const result = await gateway.notificationPreferences.get()
    if (result.ok) this.setTemplateGroups(result.data)
    else this.setData({ templatesLoaded: true, templateError: result.message })
  },
  async authorizeSubscriptions(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const mode = String(event.currentTarget.dataset.mode || 'one_time') as 'one_time' | 'long_term'
    const reminders = this.data.draft.reminders
    const entries = (mode === 'one_time' ? this.data.oneTimeTemplates : this.data.longTermTemplates)
      .filter(item => item.code === 'weekly_report' ? reminders.weeklyReportReminder : item.code === 'card_due' && reminders.cardDueReminder)
    if (!gateway || this.data.authorizing) return
    if (!entries.length) { this.setData({ error: '请先开启要订阅的提醒' }); return }
    this.setData({ authorizing: true, error: '' })
    wx.requestSubscribeMessage({
      tmplIds: entries.map(item => item.template.templateId),
      success: async response => {
        const values = response as unknown as Record<string, string>
        const decisions: Record<string, string> = {}
        entries.forEach(item => { if (values[item.template.templateId]) decisions[item.code] = values[item.template.templateId] })
        if (!Object.keys(decisions).length) { this.setData({ authorizing: false, error: '微信没有返回订阅结果' }); return }
        const saved = await gateway.notificationPreferences.authorize(decisions)
        if (!saved.ok) { this.setData({ authorizing: false, error: saved.message }); return }
        const reminders = { ...this.data.draft.reminders, subscriptionDecisions: { ...this.data.draft.reminders.subscriptionDecisions, ...decisions } }
        if (decisions.weekly_report !== undefined && decisions.weekly_report !== 'accept') reminders.weeklyReportReminder = false
        if (decisions.card_due !== undefined && decisions.card_due !== 'accept') reminders.cardDueReminder = false
        this.setTemplateGroups(saved.data)
        this.setData({ authorizing: false, draft: { ...this.data.draft, reminders } })
      },
      fail: error => { this.setData({ authorizing: false, error: error.errMsg || '微信提醒授权未完成' }) },
    })
  },
  selectOption(event: WechatMiniprogram.BaseEvent) {
    if (this.data.step === 0) { this.setData({ 'draft.primaryGoal': event.currentTarget.dataset.value, goalLabel: event.currentTarget.dataset.label }); return }
    const kind = event.currentTarget.dataset.value as Book['kind']
    const current = this.data.draft.book.name
    const name = current && !['我的明账', '我们的小家'].includes(current) ? current : kind === 'family' ? '我们的小家' : '我的明账'
    this.setData({ 'draft.book.kind': kind, 'draft.book.name': name })
  },
  onBookNameInput(event: WechatMiniprogram.Input) { this.setData({ 'draft.book.name': event.detail.value }) },
  onAmountInput(event: WechatMiniprogram.Input) {
    const field = event.currentTarget.dataset.field as 'incomeYuan' | 'fixedCostsYuan' | 'goalYuan'
    const key = field === 'incomeYuan' ? 'monthlyIncomeFen' : field === 'fixedCostsYuan' ? 'monthlyFixedCostsFen' : 'monthlyGoalFen'
    const amount = parseAmountFen(event.detail.value || '0')
    const baseline = { ...this.data.draft.baseline, [key]: amount ?? 0 }
    this.setData({ [field]: event.detail.value, 'draft.baseline': baseline, remainder: remainder(baseline), error: '' })
  },
  toggleQuick(event: WechatMiniprogram.BaseEvent) {
    const name = String(event.currentTarget.dataset.name)
    const quickAccounts = this.data.quickAccounts.map(item => item.name === name ? { ...item, selected: !item.selected } : item)
    const accounts = this.data.draft.accounts.filter(account => account.name !== name)
    if (quickAccounts.some(item => item.name === name && item.selected)) accounts.push({ ...emptyAccount, name, type: 'cash' })
    this.setData({ quickAccounts, 'draft.accounts': accounts })
  },
  toggleAccount() { this.setData({ showAccount: !this.data.showAccount, error: '' }) },
  selectAccountType(event: WechatMiniprogram.BaseEvent) { this.setData({ 'accountDraft.type': event.currentTarget.dataset.value }) },
  onAccountInput(event: WechatMiniprogram.Input) { this.setData({ [`accountDraft.${event.currentTarget.dataset.field}`]: event.detail.value }) },
  onAccountBalanceInput(event: WechatMiniprogram.Input) { this.setData({ accountBalanceYuan: event.detail.value, 'accountDraft.openingBalanceFen': parseAmountFen(event.detail.value || '0') ?? -1 }) },
  addAccount() {
    const account = this.data.accountDraft
    if (!account.name.trim()) { this.setData({ error: '请填写账户名称，或直接跳过' }); return }
    if (account.openingBalanceFen < 0) { this.setData({ error: '请输入有效金额，最多两位小数' }); return }
    if (this.data.quickAccounts.some(item => item.name === account.name.trim()) || this.data.draft.accounts.some(item => item.name === account.name.trim())) {
      this.setData({ error: '已有同名账户，请直接选择或换个名称' }); return
    }
    const accounts = [...this.data.draft.accounts, { ...account, name: account.name.trim(), institution: account.institution.trim() }]
    this.setData({ 'draft.accounts': accounts, accountDraft: { ...emptyAccount }, accountBalanceYuan: '', showAccount: false, error: '' })
  },
  removeAccount(event: WechatMiniprogram.BaseEvent) {
    const index = Number(event.currentTarget.dataset.index)
    const name = this.data.draft.accounts[index].name
    this.setData({ quickAccounts: this.data.quickAccounts.map(item => item.name === name ? { ...item, selected: false } : item), 'draft.accounts': this.data.draft.accounts.filter((_item, itemIndex) => itemIndex !== index) })
  },
  toggleReminder(event: WechatMiniprogram.SwitchChange) {
    const field = event.currentTarget.dataset.field as 'weeklyReportReminder' | 'cardDueReminder'
    this.setData({ [`draft.reminders.${field}`]: event.detail.value })
  },
  previous() {
    this.showStep(this.data.step - 1)
  },
  async next() {
    if (this.data.saving || this.data.authorizing || this.data.readError || this.data.loading) return
    const { draft, mode, step, incomeYuan, fixedCostsYuan, goalYuan } = this.data
    if (step === 1 && [incomeYuan, fixedCostsYuan, goalYuan].some(value => parseAmountFen(value || '0') === null)) {
      this.setData({ error: '请输入非负金额，最多两位小数' }); return
    }
    if ((step === 2 || step === 5) && !draft.book.name.trim()) { this.setData({ error: '请填写账本名称' }); return }
    if (step === 3 && this.data.showAccount) { this.setData({ error: '请先添加账户，或取消填写' }); return }
    const gateway = app.globalData.gateway
    const store = app.globalData.store
    if (!gateway || !store) { this.setData({ error: '运行时尚未就绪' }); return }
    if (mode === 'baseline') {
      if (store.currentBook?.role === 'viewer') { this.setData({ error: '当前账本仅可查看，请联系账本所有者' }); return }
      this.setData({ saving: true, error: '' })
      const result = await gateway.baselines.save(draft.baseline)
      if (!result.ok) { this.setData({ saving: false, error: result.message }); return }
      wx.navigateBack({ fail: () => wx.switchTab({ url: '/pages/today/index' }) })
      return
    }
    if (mode === 'book') {
      this.setData({ saving: true, error: '' })
      if (!this.data.createdBookId) {
        const result = await gateway.books.create({ ...draft.book, name: draft.book.name.trim() })
        if (!result.ok) { this.setData({ saving: false, error: result.message }); return }
        this.setData({ createdBookId: result.data.id })
      }
      await store.bootstrap()
      await store.switchBook(this.data.createdBookId)
      if (store.error || store.currentBookId !== this.data.createdBookId) {
        this.setData({ saving: false, error: '账本已创建，切换失败。' + store.error }); return
      }
      wx.switchTab({ url: '/pages/today/index' })
      return
    }
    if (step < steps.length - 1 && step !== 4) { this.showStep(this.data.editing ? 5 : step + 1); this.setData({ editing: false }); return }
    for (const [code, enabled] of [['weekly_report', this.data.draft.reminders.weeklyReportReminder], ['card_due', this.data.draft.reminders.cardDueReminder] ] as const) {
      if (enabled && this.data.draft.reminders.subscriptionDecisions[code] !== 'accept') { this.setData({ error: '请先授权已开启的微信提醒，或关闭对应开关' }); return }
    }
    if (step === 4) { this.setData({ editing: false }); this.showStep(5); return }
    this.setData({ saving: true, error: '' })
    if (store.session?.status === 'active') { this.setData({ saving: false, error: '账本已设置，请返回今天' }); return }
    const result = await gateway.onboarding.complete(this.data.draft)
    if (!result.ok) { this.setData({ saving: false, error: result.message }); return }
    await store.bootstrap()
    this.setData({ saving: false })
    app.routeFromStore('/pages/today/index')
  },
})
