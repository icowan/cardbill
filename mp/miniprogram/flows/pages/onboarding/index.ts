import type { Account, Book, NotificationPreferences, NotificationTemplateState, OnboardingInput } from '../../../core/types'

const app = getApp<IAppOption>()

const steps = [
  { title: '先定一个方向', subtitle: '首页会根据这个目标安排提醒和行动。' },
  { title: '先给一条收支基线', subtitle: '金额只用于计算可支配空间，之后可以随时修改。' },
  { title: '这本账谁一起记', subtitle: '家庭账本可以邀请成员共同维护。' },
  { title: '把现有账户带进来', subtitle: '可以跳过，之后在家底页继续添加。' },
  { title: '只在真正需要时提醒', subtitle: '提醒开关可以在设置里随时关闭。' },
  { title: '确认并进入明账', subtitle: '完成后会创建你的第一本账和初始配置。' },
]

const goalOptions: Array<{ value: OnboardingInput['primaryGoal']; label: string }> = [
  { value: 'control_spending', label: '控制某类支出' },
  { value: 'track_card_debt', label: '掌握信用卡欠款' },
  { value: 'plan_repayment', label: '安排还款' },
  { value: 'increase_savings', label: '判断每月能存多少' },
]

const kindOptions: Array<{ value: Book['kind']; label: string; detail: string }> = [
  { value: 'personal', label: '我的明账', detail: '适合个人记录和规划' },
  { value: 'family', label: '我们的小家', detail: '适合共同记账和家庭协作' },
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

function yuanToFen(value: string): number {
  const amount = Number(value)
  return Number.isFinite(amount) && amount >= 0 ? Math.round(amount * 100) : 0
}

Page({
  data: {
    step: 0,
    total: steps.length,
    title: steps[0].title,
    subtitle: steps[0].subtitle,
    progress: 17,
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
    const step = Math.max(0, Math.min(steps.length - 1, Number(query.step ?? 1) - 1))
    this.showStep(step)
  },
  showStep(step: number) {
    const item = steps[step]
    this.setData({ step, title: item.title, subtitle: item.subtitle, progress: Math.round((step + 1) / steps.length * 100), error: '' })
    if (step === 4 && !this.data.templatesLoaded) void this.loadTemplates()
  },
  setTemplateGroups(preferences: NotificationPreferences) {
    const entries = Object.entries(preferences.templates).map(([code, template]) => ({ code, template }))
    this.setData({ templatesLoaded: true, templateError: '', oneTimeTemplates: entries.filter(item => item.template.mode === 'one_time'), longTermTemplates: entries.filter(item => item.template.mode === 'long_term') })
    if (entries.length === 0) this.setData({ 'draft.reminders.weeklyReportReminder': false, 'draft.reminders.cardDueReminder': false })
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
    const entries = mode === 'one_time' ? this.data.oneTimeTemplates : this.data.longTermTemplates
    if (!gateway || !entries.length || this.data.authorizing) return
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
        if (decisions.weekly_report) reminders.weeklyReportReminder = decisions.weekly_report === 'accept'
        if (decisions.card_due) reminders.cardDueReminder = decisions.card_due === 'accept'
        this.setTemplateGroups(saved.data)
        this.setData({ authorizing: false, draft: { ...this.data.draft, reminders } })
      },
      fail: error => { this.setData({ authorizing: false, error: error.errMsg || '微信提醒授权未完成' }) },
    })
  },
  selectGoal(event: WechatMiniprogram.BaseEvent) { this.setData({ 'draft.primaryGoal': event.currentTarget.dataset.value }) },
  selectKind(event: WechatMiniprogram.BaseEvent) {
    const kind = event.currentTarget.dataset.value as Book['kind']
    this.setData({ 'draft.book.kind': kind, 'draft.book.name': kind === 'family' ? '我们的小家' : '我的明账' })
  },
  onBookNameInput(event: WechatMiniprogram.Input) { this.setData({ 'draft.book.name': event.detail.value }) },
  onAmountInput(event: WechatMiniprogram.Input) {
    const field = event.currentTarget.dataset.field as 'incomeYuan' | 'fixedCostsYuan' | 'goalYuan'
    this.setData({ [field]: event.detail.value, [`draft.baseline.${field === 'incomeYuan' ? 'monthlyIncomeFen' : field === 'fixedCostsYuan' ? 'monthlyFixedCostsFen' : 'monthlyGoalFen'}`]: yuanToFen(event.detail.value) })
  },
  selectAccountType(event: WechatMiniprogram.BaseEvent) { this.setData({ 'accountDraft.type': event.currentTarget.dataset.value }) },
  onAccountInput(event: WechatMiniprogram.Input) { this.setData({ [`accountDraft.${event.currentTarget.dataset.field}`]: event.detail.value }) },
  onAccountBalanceInput(event: WechatMiniprogram.Input) { this.setData({ accountBalanceYuan: event.detail.value, 'accountDraft.openingBalanceFen': yuanToFen(event.detail.value) }) },
  addAccount() {
    const account = this.data.accountDraft
    if (!account.name.trim()) { this.setData({ error: '请填写账户名称，或直接跳过' }); return }
    const accounts = [...this.data.draft.accounts, { ...account, name: account.name.trim(), institution: account.institution.trim() }]
    this.setData({ 'draft.accounts': accounts, accountDraft: { ...emptyAccount }, accountBalanceYuan: '', error: '' })
  },
  removeAccount(event: WechatMiniprogram.BaseEvent) {
    const index = Number(event.currentTarget.dataset.index)
    this.setData({ 'draft.accounts': this.data.draft.accounts.filter((_item, itemIndex) => itemIndex !== index) })
  },
  toggleReminder(event: WechatMiniprogram.SwitchChange) {
    const field = event.currentTarget.dataset.field as 'weeklyReportReminder' | 'cardDueReminder'
    this.setData({ [`draft.reminders.${field}`]: event.detail.value })
  },
  previous() { if (this.data.step === 0) { wx.navigateBack(); return }; this.showStep(this.data.step - 1) },
  async next() {
    if (this.data.step < steps.length - 1) { this.showStep(this.data.step + 1); return }
    const gateway = app.globalData.gateway
    const store = app.globalData.store
    if (!gateway || !store) { this.setData({ error: '运行时尚未就绪' }); return }
    if (!this.data.draft.book.name.trim()) { this.setData({ error: '请填写账本名称' }); return }
    for (const [code, enabled] of [['weekly_report', this.data.draft.reminders.weeklyReportReminder], ['card_due', this.data.draft.reminders.cardDueReminder] ] as const) {
      if (enabled && this.data.draft.reminders.subscriptionDecisions[code] !== 'accept') { this.setData({ error: '请先授权已开启的微信提醒，或关闭对应开关' }); return }
    }
    this.setData({ saving: true, error: '' })
    const result = await gateway.onboarding.complete(this.data.draft)
    if (!result.ok) { this.setData({ saving: false, error: result.message }); return }
    await store.bootstrap()
    this.setData({ saving: false })
    app.routeFromStore('/pages/today/index')
  },
})
