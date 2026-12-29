import type { Account, TimelineEvent, TransactionKind } from '../../../core/types'
import { accountRow, loanRow, statementRow } from '../../../pages/assets/balances'
import { ledgerScope, canWrite, ledgerTime, openLedger } from '../../../pages/transactions/ledger'
import { formatMoney, parseAmountFen, newSubmission } from '../../../utils/format'

const app = getApp<IAppOption>()
const titles: Record<string, string> = { account: '账户详情', 'account-edit': '编辑账户', repay:'记录还款', liabilities:'信用卡与贷款', statement: '信用卡账单', timeline: '资金时间线', loan: '贷款详情', 'loan-edit': '编辑贷款' }
const eventTypeNames: Record<string, string> = { transaction: '流水', recurring_occurrence: '周期账', credit_card_statement: '信用卡账单', credit_card_repayment: '信用卡还款', liability: '贷款还款' }
const transactionKindNames: Record<TransactionKind, string> = { expense: '支出', income: '收入', transfer: '转账', repayment: '还款', refund: '退款' }

function signedFen(value:string) {
  const n=parseAmountFen(value.replace(/^-/, ''))
  return n===null ? null : value.startsWith('-') ? -n : n
}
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
  const now = new Date(ledgerTime().slice(0,10)+'T12:00:00')
  const from = new Date(now.getFullYear(), now.getMonth(), 1)
  const to = new Date(now.getFullYear(), now.getMonth() + 2, 0)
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
    account: null as ReturnType<typeof accountRow> | null,
    statement: null as ReturnType<typeof statementRow> | null,
    liability: null as ReturnType<typeof loanRow> | null,
    bookId:'',writable:false,hiddenAmount:false,canOpenTimeline:false,periodLabel:'',
    sources:[] as Account[],sourceOptions:[] as string[],sourceIndex:-1,repayAmount:'',repayError:'',previewText:'',blocked:'',
    cardLastFour:'',paidText:'',totalText:'',progress:0,statements:[] as ReturnType<typeof statementRow>[],liabilities:[] as ReturnType<typeof loanRow>[],
    timelineItems: [] as TimelineRow[],
    timelineGroups: [] as TimelineGroup[],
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
    editingLiabilityId: '',
    loanName: '',
    loanBalance: '',
    loanPayment: '',
    loanDueAt: localDateInput(),
    savingLiability: false,
    deletingLiabilityId: '',
  },
  onLoad(query: Record<string,string>) {
    const view=query.view||'account'
    const id=query.id||''
    const title=view==='account-edit' && !id ? '新增账户' : view==='loan-edit' && !id ? '新增贷款' : titles[view]||'账户'
    this.setData({view,id,title})
    void this.load()
  },
  scope:'',
  sequence:0,
  submission:null as null | {fingerprint:string;key:string;occurredAt:string},
  onUnload() { ++this.sequence; this.scope='closed' },
  onShow() {
    if (this.data.bookId && !this.valid()) { this.setData({loading:false,error:'账本已切换，请返回家底'}); return }
    if (!this.data.loading && this.data.view==='repay' && !this.data.error && !this.data.sources.length) { void this.load(); return }
    if (!this.data.loading && !['loan-edit','account-edit','repay'].includes(this.data.view)) void this.load()
  },
  valid(seq?:number) {
    return this.scope===ledgerScope() && (seq===undefined || seq===this.sequence) && !!this.data.bookId && app.globalData.store?.currentBookId===this.data.bookId
  },
  editable() { return this.valid() && this.data.writable && canWrite() && !this.data.loading && !this.data.error },
  async load() {
    const seq=++this.sequence
    if (!app.globalData.store?.ready) await app.globalData.runtimeReady
    const {gateway,store}=app.globalData
    if (!this.scope) this.scope=ledgerScope()
    const bookId=store?.currentBookId
    if (this.scope!==ledgerScope() || !gateway || !bookId || (this.data.bookId && bookId!==this.data.bookId)) {
      this.setData({loading:false,error:'请先返回家底选择账本'}); return
    }
    if (seq!==this.sequence) return
    const {id,view}=this.data
    const writable=canWrite()
    const capabilities=store.capabilities
    this.setData({loading:true,error:'',bookId,writable,hiddenAmount:!!store.amountsHidden,canOpenTimeline:!!capabilities?.timeline})
    if (!writable && ['account-edit','loan-edit','repay'].includes(view)) { this.setData({loading:false,error:'当前账本仅可查看'}); return }
    if (view==='timeline') {
      if (!capabilities?.timeline) { this.setData({loading:false,error:'资金时间线暂不可用，请稍后再试'}); return }
      const period=timelineWindow()
      const result=await gateway.timeline.list(period)
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      const events=result.data.items
      this.setData({loading:false,periodLabel:Number(period.from.slice(5,7))+' 月 – '+(Number(period.from.slice(5,7))%12+1)+' 月',
        timelineGroups:groupTimeline(events.filter(e=>e.scheduled && !e.actual)),
        timelineItems:events.filter(e=>e.actual || !e.scheduled).map(timelineRow).reverse()})
      return
    }
    if (view==='loan-edit' && !id || view==='account-edit' && !id) { this.setData({loading:false}); return }
    if (view==='loan' || view==='loan-edit' || view==='liabilities') {
      const result=await gateway.liabilities.list()
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      const liabilities=result.data.map(loanRow)
      if (view!=='liabilities') {
        const liability=liabilities.find(item=>item.id===id)
        if (!liability) { this.setData({loading:false,error:'贷款不存在'}); return }
        this.setData({loading:false,liability,editingLiabilityId:id,loanName:liability.name,
          loanBalance:(liability.balanceFen/100).toFixed(2),loanPayment:(liability.monthlyPaymentFen/100).toFixed(2),loanDueAt:liability.date})
        return
      }
      this.setData({liabilities})
    }
    const accounts=await gateway.accounts.list()
    if (!this.valid(seq)) return
    if (!accounts.ok) { this.setData({loading:false,error:accounts.message}); return }
    if (view==='statement' || view==='repay' || view==='liabilities') {
      const statements=await gateway.creditCards.statements()
      if (!this.valid(seq)) return
      if (!statements.ok) { this.setData({loading:false,error:statements.message}); return }
      const rows=statements.data.map(item=>statementRow(item,accounts.data))
      if (view==='liabilities') { this.setData({loading:false,statements:rows}); return }
      const statement=rows.find(item=>item.id===id)
      if (!statement) { this.setData({loading:false,error:'账单不存在，请返回家底重新选择'}); return }
      const card=accounts.data.find(a=>a.id===statement.cardId)
      const sources=accounts.data.filter(a=>(a.type==='cash'||a.type==='debit') && a.id!==statement.cardId)
      const sourceIndex=sources.length===1?0:-1
      const blocked=!card || card.type!=='credit' ? '账单对应的信用卡账户不存在' : !capabilities?.repayment?.sourceSelection || !statement.version ? '当前服务暂不支持指定来源账户，无法记录还款。'
        : statement.status==='paid' || statement.paidFen>=statement.totalFen ? '本期已还清' : !sources.length ? '请先添加现金或储蓄卡账户。' : ''
      this.setData({loading:false,statement,cardLastFour:card?.lastFour||'',sources,sourceIndex,
        sourceOptions:sources.map((a,i)=>(i+1)+' · '+a.name+(a.lastFour?' · '+a.lastFour:'')),blocked,
        progress:statement.totalFen ? Math.round(statement.paidFen*100/statement.totalFen) : 0,
        totalText:formatMoney(statement.totalFen),paidText:formatMoney(statement.paidFen),previewText:statement.remainingText})
      if (this.data.repayAmount) this.preview(this.data.repayAmount)
      return
    }
    const account=accounts.data.find(item=>item.id===id)
    if (!account) { this.setData({loading:false,error:'账户不存在'}); return }
    this.setData({loading:false,account:accountRow(account),accountName:account.name,accountInstitution:account.institution,
      accountBalance:(account.balanceFen/100).toFixed(2),accountLastFour:account.lastFour||'',accountAliases:(account.recognitionAliases||[]).join('，'),
      accountIncludeInNetWorth:account.includeInNetWorth!==false,accountTypeEditable:account.typeEditable!==false,
      accountTypeIndex:this.data.accountTypes.findIndex(item=>item.value===account.type)})
  },
  addSource() { wx.navigateTo({url:'/flows/pages/account/index?view=account-edit'}) },
  openView(event:WechatMiniprogram.BaseEvent) {
    const {view,id}=event.currentTarget.dataset
    wx.navigateTo({url:'/flows/pages/account/index?view='+view+(id?'&id='+encodeURIComponent(id):'')})
  },
  openCalendar() { openLedger(this.data.bookId,'calendar') },
  openEvent(event:WechatMiniprogram.BaseEvent) {
    const {type,id}=event.currentTarget.dataset
    const route:Record<string,string>={transaction:'record/index?',recurring_occurrence:'occurrence/index?',credit_card_statement:'account/index?view=statement&',liability:'account/index?view=loan&'}
    if (route[type]) wx.navigateTo({url:'/flows/pages/'+route[type]+'id='+encodeURIComponent(id)})
  },
  retry() { void this.load() },
  inputRepayment(event:WechatMiniprogram.Input) { this.preview(event.detail.value) },
  repayAll() {
    const s=this.data.statement
    if (s) this.preview(((s.totalFen-s.paidFen)/100).toFixed(2))
  },
  preview(repayAmount:string) {
    const s=this.data.statement
    const amount=parseAmountFen(repayAmount)
    if (!s || this.data.savingRepay) return
    const remaining=s.totalFen-s.paidFen
    this.setData({repayAmount,previewText:amount===null || amount>remaining?'—':formatMoney(remaining-amount),
      repayError:amount!==null && amount>remaining?'金额超过本期剩余应还':''})
  },
  selectSource(event:WechatMiniprogram.PickerChange) { this.setData({sourceIndex:Number(event.detail.value),repayError:''}) },
  inputAccountName(event: WechatMiniprogram.Input) { this.setData({ accountName: event.detail.value }) },
  inputAccountInstitution(event: WechatMiniprogram.Input) { this.setData({ accountInstitution: event.detail.value }) },
  inputAccountBalance(event: WechatMiniprogram.Input) { this.setData({ accountBalance: event.detail.value }) },
  inputAccountLastFour(event: WechatMiniprogram.Input) { this.setData({ accountLastFour: event.detail.value.replace(/\D/g, '').slice(0, 4) }) },
  inputAccountAliases(event: WechatMiniprogram.Input) { this.setData({ accountAliases: event.detail.value }) },
  changeAccountNetWorth(event: WechatMiniprogram.SwitchChange) { this.setData({ accountIncludeInNetWorth: event.detail.value }) },
  changeAccountType(event: WechatMiniprogram.PickerChange) { if (this.data.accountTypeEditable) this.setData({ accountTypeIndex: Number(event.detail.value) }) },
  async repay() {
    const {gateway,store}=app.globalData
    const {statement,sources,sourceIndex,repayAmount,savingRepay,blocked}=this.data
    if (this.data.view!=='repay' || !gateway || !this.editable() || savingRepay || blocked || !statement?.version || !store?.capabilities?.repayment?.sourceSelection || statement.id!==this.data.id) return
    const sourceAccountId=sources[sourceIndex]?.id
    if (!sourceAccountId) { this.setData({repayError:'请选择实际扣款的来源账户'}); return }
    const amount=parseAmountFen(repayAmount)
    if (!amount || amount>statement.totalFen-statement.paidFen) { this.setData({repayError:'请填写有效金额，不能超过本期剩余应还'}); return }
    const fingerprint=JSON.stringify([this.data.bookId,statement.id,statement.version,sourceAccountId,amount])
    if (this.submission?.fingerprint!==fingerprint) this.submission={fingerprint,...newSubmission('repay')}
    const {key,occurredAt}=this.submission
    const seq=this.sequence
    this.setData({savingRepay:true,repayError:''})
    const result=await gateway.repayments.record(statement.id,amount,{sourceAccountId,version:statement.version,key,occurredAt})
    if (!this.valid(seq)) return
    if (!result.ok) {
      this.setData({savingRepay:false,repayError:result.message})
      if (result.code==='conflict') this.setData({error:'账单已有更新，请重新核对后再记录',repayAmount:'',repayError:''})
      return
    }
    this.setData({blocked:'已记录还款',savingRepay:false,repayAmount:''})
    wx.showToast({title:result.data.status==='paid'?'本期已还清':'已记录部分还款',icon:'success'})
    wx.navigateBack()
  },
  async saveAccount() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.editable() || this.data.savingAccount) return
    const balanceFen = !this.data.id && this.data.accountBalance === '' ? 0 : signedFen(this.data.accountBalance)
    const type = this.data.accountTypes[this.data.accountTypeIndex]?.value
    const lastFour = this.data.accountLastFour.trim()
    const recognitionAliases = [...new Set(this.data.accountAliases.split(/[,，\n]/).map(value => value.trim()).filter(Boolean))]
    if (!this.data.accountName.trim() || !type || balanceFen===null) { wx.showToast({ title: '请填写账户名称和有效余额', icon: 'none' }); return }
    if (lastFour && !/^\d{4}$/.test(lastFour)) { wx.showToast({ title: '账户尾号应为 4 位数字', icon: 'none' }); return }
    if (recognitionAliases.length > 10 || recognitionAliases.some(value => value.length > 32 || value.replace(/\D/g, '').length >= 8)) { wx.showToast({ title: '别名最多 10 个、每个 32 字，且不能含完整卡号', icon: 'none' }); return }
    this.setData({ savingAccount: true })
    const input = { name: this.data.accountName.trim(), institution: this.data.accountInstitution.trim(), balanceFen, includeInNetWorth: this.data.accountIncludeInNetWorth, lastFour, recognitionAliases }
    const result = this.data.id
      ? await gateway.accounts.update(this.data.id, { ...input, ...(this.data.accountTypeEditable ? { type } : {}) })
      : await gateway.accounts.save({ id: '', ...input, type })
    if (!this.valid()) return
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
    if (!gateway || !this.editable() || !account || this.data.savingAccountRule) return
    const includeInNetWorth = event.detail.value
    this.setData({ savingAccountRule: true })
    const result = await gateway.accounts.updateRules(account.id, { includeInNetWorth })
    if (!this.valid()) return
    if (!result.ok) { this.setData({ savingAccountRule: false, account: { ...account } }); wx.showToast({ title: result.message, icon: 'none' }); return }
    this.setData({ savingAccountRule: false, account: accountRow(result.data) })
    await this.load()
  },
  inputLoanName(event: WechatMiniprogram.Input) { this.setData({ loanName: event.detail.value }) },
  inputLoanBalance(event: WechatMiniprogram.Input) { this.setData({ loanBalance: event.detail.value }) },
  inputLoanPayment(event: WechatMiniprogram.Input) { this.setData({ loanPayment: event.detail.value }) },
  inputLoanDueAt(event: WechatMiniprogram.PickerChange) { this.setData({ loanDueAt: String(event.detail.value) }) },
  async saveLiability() {
    const gateway = app.globalData.gateway
    if (!this.editable() || this.data.savingLiability || this.data.deletingLiabilityId) return
    const balanceFen = parseAmountFen(this.data.loanBalance)
    const monthlyPaymentFen = parseAmountFen(this.data.loanPayment)
    const nextDueAt = asDueAt(this.data.loanDueAt.trim())
    if (!gateway || !this.data.loanName.trim() || balanceFen===null || monthlyPaymentFen===null || !isValidDueAt(nextDueAt)) { wx.showToast({ title: '请填写完整且有效的贷款信息', icon: 'none' }); return }
    const editingLiabilityId = this.data.editingLiabilityId
    this.setData({ savingLiability: true })
    const input = { name: this.data.loanName.trim(), balanceFen, monthlyPaymentFen, nextDueAt }
    const result = editingLiabilityId ? await gateway.liabilities.update(editingLiabilityId, input) : await gateway.liabilities.create(input)
    if (!this.valid()) return
    this.setData({ savingLiability: false })
    if (!result.ok) { wx.showToast({ title: result.message, icon: 'none' }); return }
    wx.showToast({ title: editingLiabilityId ? '贷款已更新' : '贷款已添加', icon: 'success' })
    wx.navigateBack()
  },
  deleteLiability() {
    const id = this.data.editingLiabilityId
    const gateway = app.globalData.gateway
    if (!gateway || !this.editable() || this.data.savingLiability || !id || this.data.deletingLiabilityId) return
    wx.showModal({ title: '删除这笔贷款？', content: '删除只会移除贷款记录，不会修改已经记账的流水。', confirmColor: '#c33d36', success: async result => {
      if (!result.confirm || !this.editable() || this.data.deletingLiabilityId) return
      this.setData({ deletingLiabilityId: id })
      const response = await gateway.liabilities.remove(id)
      if (!this.valid()) return
      this.setData({ deletingLiabilityId: '' })
      if (!response.ok) { wx.showToast({ title: response.message, icon: 'none' }); return }
      wx.showToast({ title: '贷款已删除', icon: 'success' })
      const stack=getCurrentPages()
      const previous=stack[stack.length-2]
      wx.navigateBack({delta:previous?.route==='flows/pages/account/index' && previous.data.view==='loan' ? 2 : 1})
    } })
  },
})
