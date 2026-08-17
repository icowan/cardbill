import type { Account, CreditCardStatement, Liability, TimelineEvent, TransactionKind } from '../../../core/types'
import { formatMoney, formatShortDate } from '../../../utils/format'

const app = getApp<IAppOption>()
const titles: Record<string, string> = { account: '账户详情', 'account-edit': '账户编辑', statement: '信用卡账单', timeline: '资金时间线', loan: '贷款详情', 'loan-edit': '贷款管理' }
const eventTypeNames: Record<string, string> = { transaction: '流水', recurring_occurrence: '周期账', credit_card_statement: '信用卡账单', credit_card_repayment: '信用卡还款', liability: '贷款还款' }
const transactionKindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }

type LiabilityRow = Liability & { balanceText: string; paymentText: string; dueText: string }
type TimelineRow = TimelineEvent & { amountText: string; amountPrefix: string; typeText: string; statusText: string; timingText: string; tone: string }
type TimelineGroup = { date: string; dateText: string; weekdayText: string; items: TimelineRow[] }
const eventStatusNames: Record<string, string> = { confirmed: '已确认', pending: '待确认', duplicate: '疑似重复', open: '待还', partial: '部分已还', paid: '已还清', overdue: '已逾期', skipped: '已跳过' }
const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']

function localDateInput(value = new Date()): string {
  const month = String(value.getMonth() + 1).padStart(2, '0')
  const day = String(value.getDate()).padStart(2, '0')
  return `${value.getFullYear()}-${month}-${day}`
}

function asDueAt(value: string): string {
  return value.includes('T') ? value : `${value}T23:59:59+08:00`
}

function isValidDueAt(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T/.test(value) && !Number.isNaN(Date.parse(value))
}

function timelineWindow(): { from: string; to: string } {
  const now = new Date()
  const from = new Date(now.getFullYear(), now.getMonth(), 1)
  const to = new Date(now.getFullYear(), now.getMonth() + 2, 1)
  return { from: localDateInput(from), to: localDateInput(to) }
}

function groupTimeline(items: TimelineEvent[]): TimelineGroup[] {
  const groups: TimelineGroup[] = []
  items.forEach(item => {
    const [year, month, day] = item.localDate.split('-').map(Number)
    let group = groups.find(value => value.date === item.localDate)
    if (!group) {
      const today = localDateInput()
      group = { date: item.localDate, dateText: item.localDate === today ? '今天' : `${month}月${day}日`, weekdayText: weekdays[new Date(year, month - 1, day).getDay()], items: [] }
      groups.push(group)
    }
    group.items.push(timelineRow(item))
  })
  return groups
}

function timelineRow(item: TimelineEvent): TimelineRow {
  const kind = (item.kind || 'expense') as TransactionKind
  const transaction = item.type === 'transaction' && kind in transactionKindNames
  return { ...item, amountText: formatMoney(item.amountFen), amountPrefix: transaction ? kind === 'income' || kind === 'refund' ? '+' : kind === 'expense' ? '-' : '' : '', typeText: transaction ? transactionKindNames[kind] : eventTypeNames[item.type] ?? '资金事件', statusText: eventStatusNames[item.status || ''] || item.status || '', timingText: item.actual ? '已发生' : '待发生', tone: item.actual ? transaction && (kind === 'income' || kind === 'refund') ? 'income' : transaction && (kind === 'transfer' || kind === 'repayment') ? 'transfer' : 'actual' : 'scheduled' }
}

Page({
  data: {
    view: 'account',
    title: '账户详情',
    id: '',
    loading: true,
    error: '',
    account: null as Account | null,
    statement: null as CreditCardStatement | null,
    liability: null as Liability | null,
    balanceText: '',
    remainingText: '',
    paidText: '',
    dueText: '',
    repayAmount: '',
    accounts: [] as Account[],
    liabilities: [] as LiabilityRow[],
    timelineItems: [] as TimelineRow[],
    timelineGroups: [] as TimelineGroup[],
    timelineActualCount: 0,
    timelineScheduledCount: 0,
    accountName: '',
    accountInstitution: '',
    accountBalance: '',
    accountLastFour: '',
    accountAliases: '',
    accountIncludeInNetWorth: true,
    accountTypeEditable: true,
    accountTypeIndex: 1,
    accountTypes: [{ value: 'cash', label: '现金' }, { value: 'debit', label: '储蓄卡' }, { value: 'credit', label: '信用卡' }, { value: 'loan', label: '贷款账户' }] as Array<{ value: Account['type']; label: string }>,
    savingAccount: false,
    savingRepay: false,
    savingAccountRule: false,
    loanEditorOpen: false,
    editingLiabilityId: '',
    loanName: '',
    loanBalance: '',
    loanPayment: '',
    loanDueAt: localDateInput(),
    savingLiability: false,
    deletingLiabilityId: '',
  },
  onLoad(query: Record<string, string>) {
    const view = query.view ?? 'account'
    this.setData({ view, id: query.id ?? '', title: titles[view] ?? '家底详情' })
    void this.load()
  },
  onShow() { if (this.data.view === 'account' && this.data.id && !this.data.loading) { this.setData({ loading: true }); void this.load() } },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    if (this.data.view === 'account-edit') {
      if (!this.data.id) { this.setData({ loading: false, accountTypeEditable: true, accountIncludeInNetWorth: true }); return }
      const result = await gateway.accounts.list()
      if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
      const account = result.data.find(item => item.id === this.data.id)
      if (!account) { this.setData({ loading: false, error: '账户不存在' }); return }
      const accountTypeIndex = Math.max(0, this.data.accountTypes.findIndex(item => item.value === account.type))
      this.setData({ loading: false, account, accountName: account.name, accountInstitution: account.institution, accountBalance: (account.balanceFen / 100).toFixed(2), accountLastFour: account.lastFour || '', accountAliases: (account.recognitionAliases || []).join('，'), accountIncludeInNetWorth: account.includeInNetWorth !== false, accountTypeEditable: account.typeEditable !== false, accountTypeIndex })
      return
    }
    if (this.data.view === 'timeline') {
      let capabilities = app.globalData.store?.capabilities
      if (!capabilities) {
        const capabilityResult = await gateway.capabilities.get()
        capabilities = capabilityResult.ok ? capabilityResult.data : null
      }
      if (!capabilities || !capabilities.timeline) { this.setData({ loading: false, error: '资金时间线暂不可用，请稍后再试' }); return }
      const result = await gateway.timeline.list(timelineWindow())
      if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
      this.setData({ loading: false, error: '', timelineItems: result.data.items.map(timelineRow), timelineGroups: groupTimeline(result.data.items), timelineActualCount: result.data.items.filter(item => item.actual).length, timelineScheduledCount: result.data.items.filter(item => item.scheduled).length })
      return
    }
    if (this.data.view === 'statement') {
      const statements = await gateway.creditCards.statements()
      if (!statements.ok) { this.setData({ loading: false, error: statements.message }); return }
      const statement = statements.data.find(item => item.id === this.data.id) ?? statements.data[0]
      if (!statement) { this.setData({ loading: false }); return }
      this.setData({ loading: false, statement, remainingText: formatMoney(statement.totalFen - statement.paidFen), paidText: formatMoney(statement.paidFen), dueText: formatShortDate(statement.dueAt) })
      return
    }
    if (this.data.view.startsWith('loan')) {
      const result = await gateway.liabilities.list()
      if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
      const liability = result.data.find(item => item.id === this.data.id) ?? result.data[0]
      this.setData({ loading: false, liabilities: result.data.map(item => ({ ...item, balanceText: formatMoney(item.balanceFen), paymentText: formatMoney(item.monthlyPaymentFen), dueText: formatShortDate(item.nextDueAt) })), liability: liability ?? null, balanceText: liability ? formatMoney(liability.balanceFen) : '' })
      return
    }
    const result = await gateway.accounts.list()
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    const account = result.data.find(item => item.id === this.data.id) ?? result.data[0]
    this.setData({ loading: false, accounts: result.data, account: account ?? null, balanceText: account ? formatMoney(account.balanceFen) : '' })
  },
  retry() { this.setData({ loading: true, error: '' }); void this.load() },
  inputRepayment(event: WechatMiniprogram.Input) { this.setData({ repayAmount: event.detail.value }) },
  inputAccountName(event: WechatMiniprogram.Input) { this.setData({ accountName: event.detail.value }) },
  inputAccountInstitution(event: WechatMiniprogram.Input) { this.setData({ accountInstitution: event.detail.value }) },
  inputAccountBalance(event: WechatMiniprogram.Input) { this.setData({ accountBalance: event.detail.value }) },
  inputAccountLastFour(event: WechatMiniprogram.Input) { this.setData({ accountLastFour: event.detail.value.replace(/\D/g, '').slice(0, 4) }) },
  inputAccountAliases(event: WechatMiniprogram.Input) { this.setData({ accountAliases: event.detail.value }) },
  changeAccountNetWorth(event: WechatMiniprogram.SwitchChange) { this.setData({ accountIncludeInNetWorth: event.detail.value }) },
  changeAccountType(event: WechatMiniprogram.PickerChange) { if (this.data.accountTypeEditable) this.setData({ accountTypeIndex: Number(event.detail.value) }) },
  async repay() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.statement || this.data.savingRepay) return
    this.setData({ savingRepay: true })
    const result = await gateway.repayments.record(this.data.statement.id, Math.round(Number(this.data.repayAmount) * 100))
    this.setData({ savingRepay: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ statement: result.data, remainingText: formatMoney(result.data.totalFen - result.data.paidFen), paidText: formatMoney(result.data.paidFen), repayAmount: '' })
    wx.showToast({ title: result.data.status === 'paid' ? '本期已还清' : '已记录部分还款', icon: 'success' })
  },
  async saveAccount() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const balanceFen = this.data.accountBalance === '' ? 0 : Math.round(Number(this.data.accountBalance) * 100)
    const type = this.data.accountTypes[this.data.accountTypeIndex]?.value
    const lastFour = this.data.accountLastFour.trim()
    const recognitionAliases = [...new Set(this.data.accountAliases.split(/[,，\n]/).map(value => value.trim()).filter(Boolean))]
    if (!this.data.accountName.trim() || !type || !Number.isFinite(balanceFen)) { wx.showToast({ title: '请填写账户名称和有效余额', icon: 'none' }); return }
    if (lastFour && !/^\d{4}$/.test(lastFour)) { wx.showToast({ title: '账户尾号应为 4 位数字', icon: 'none' }); return }
    if (recognitionAliases.length > 10 || recognitionAliases.some(value => value.length > 32 || value.replace(/\D/g, '').length >= 8)) { wx.showToast({ title: '别名最多 10 个、每个 32 字，且不能含完整卡号', icon: 'none' }); return }
    this.setData({ savingAccount: true })
    const input = { name: this.data.accountName.trim(), institution: this.data.accountInstitution.trim(), balanceFen, includeInNetWorth: this.data.accountIncludeInNetWorth, lastFour, recognitionAliases }
    const result = this.data.id
      ? await gateway.accounts.update(this.data.id, { ...input, ...(this.data.accountTypeEditable ? { type } : {}) })
      : await gateway.accounts.save({ id: '', ...input, type })
    this.setData({ savingAccount: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    wx.showToast({ title: '账户已保存', icon: 'success' })
    wx.navigateBack()
  },
  beginAccountEdit() {
    if (!this.data.account) return
    wx.navigateTo({ url: `/flows/pages/account/index?view=account-edit&id=${encodeURIComponent(this.data.account.id)}` })
  },
  async toggleNetWorth(event: WechatMiniprogram.SwitchChange) {
    const gateway = app.globalData.gateway
    const account = this.data.account
    if (!gateway || !account || this.data.savingAccountRule) return
    const includeInNetWorth = event.detail.value
    this.setData({ savingAccountRule: true })
    const result = await gateway.accounts.updateRules(account.id, { includeInNetWorth })
    if (!result.ok) { this.setData({ savingAccountRule: false, account: { ...account } }); wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ savingAccountRule: false, account: result.data })
    wx.showToast({ title: '账户规则已保存', icon: 'success' })
  },
  beginNewLiability() { this.setData({ loanEditorOpen: true, editingLiabilityId: '', loanName: '', loanBalance: '', loanPayment: '', loanDueAt: localDateInput() }) },
  editLiability(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || '')
    const liability = this.data.liabilities.find(item => item.id === id)
    if (!liability) return
    this.setData({ loanEditorOpen: true, editingLiabilityId: liability.id, loanName: liability.name, loanBalance: (liability.balanceFen / 100).toFixed(2), loanPayment: (liability.monthlyPaymentFen / 100).toFixed(2), loanDueAt: liability.nextDueAt.slice(0, 10) })
  },
  inputLoanName(event: WechatMiniprogram.Input) { this.setData({ loanName: event.detail.value }) },
  inputLoanBalance(event: WechatMiniprogram.Input) { this.setData({ loanBalance: event.detail.value }) },
  inputLoanPayment(event: WechatMiniprogram.Input) { this.setData({ loanPayment: event.detail.value }) },
  inputLoanDueAt(event: WechatMiniprogram.Input) { this.setData({ loanDueAt: event.detail.value }) },
  cancelLiabilityEdit() { this.setData({ loanEditorOpen: false, editingLiabilityId: '' }) },
  async saveLiability() {
    const gateway = app.globalData.gateway
    const balanceFen = Math.round(Number(this.data.loanBalance) * 100)
    const monthlyPaymentFen = Math.round(Number(this.data.loanPayment) * 100)
    const nextDueAt = asDueAt(this.data.loanDueAt.trim())
    if (!gateway || !this.data.loanName.trim() || !Number.isInteger(balanceFen) || balanceFen < 0 || !Number.isInteger(monthlyPaymentFen) || monthlyPaymentFen < 0 || !isValidDueAt(nextDueAt)) { wx.showToast({ title: '请填写完整且有效的贷款信息', icon: 'none' }); return }
    const editingLiabilityId = this.data.editingLiabilityId
    this.setData({ savingLiability: true })
    const input = { name: this.data.loanName.trim(), balanceFen, monthlyPaymentFen, nextDueAt }
    const result = editingLiabilityId ? await gateway.liabilities.update(editingLiabilityId, input) : await gateway.liabilities.create(input)
    this.setData({ savingLiability: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ loanEditorOpen: false, editingLiabilityId: '' })
    wx.showToast({ title: editingLiabilityId ? '贷款已更新' : '贷款已添加', icon: 'success' })
    this.setData({ loading: true })
    await this.load()
  },
  deleteLiability(event: WechatMiniprogram.BaseEvent) {
    const id = String(event.currentTarget.dataset.id || this.data.editingLiabilityId)
    const gateway = app.globalData.gateway
    if (!gateway || !id || this.data.deletingLiabilityId) return
    wx.showModal({ title: '删除这笔贷款？', content: '删除只会移除贷款记录，不会修改已经记账的流水。', confirmColor: '#c33d36', success: async result => {
      if (!result.confirm) return
      this.setData({ deletingLiabilityId: id })
      const response = await gateway.liabilities.remove(id)
      this.setData({ deletingLiabilityId: '' })
      if (!response.ok) { wx.showToast({ title: response.message, icon: 'none' }); return }
      this.setData({ loanEditorOpen: false, editingLiabilityId: '', loading: true })
      wx.showToast({ title: '贷款已删除', icon: 'success' })
      await this.load()
    } })
  },
})
