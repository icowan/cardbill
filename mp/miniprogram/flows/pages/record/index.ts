import type { Category, Transaction } from '../../../core/types'
import { categoryIcon } from '../../../utils/format'
import { ledgerScope, canWrite, allRecords, dayText, transactionRow } from '../../../pages/transactions/ledger'
import type { Filter } from '../../../pages/transactions/ledger'

const app = getApp<IAppOption>()
const store = () => app.globalData.store
type Option = Filter & { icon:ReturnType<typeof categoryIcon> }

function mutationWarning(item:Transaction) {
  if (!item.version) return '缺少流水版本，请重新读取'
  if (item.kind!=='repayment' && !item.repaymentLink && !item.statementId) return ''
  if (item.repaymentLink==='standalone' && !item.statementId) return ''
  if (item.repaymentLink==='linked' && item.statementId && store()?.capabilities?.repayment?.reversible) return ''
  return '无法核实还款关联或服务暂不支持撤销，已保护这笔还款。'
}
function recycleRow(item:Transaction) {
  const row=transactionRow(item)
  return {...row,dateText:dayText(row.date),version:item.version,warning:mutationWarning(item),linked:item.repaymentLink==='linked'}
}
Page({
  data: {
    view:'detail',id:'',bookId:'',writable:false,loading:true,error:'',hiddenAmount:false,
    transaction:null as Transaction|null,row:null as ReturnType<typeof transactionRow>|null,
    original:null as Transaction|null,latest:null as Transaction|null,conflict:false,warning:'',dateText:'',destination:'',
    selected:'all',filterOptions:[] as Option[],recycleItems:[] as ReturnType<typeof recycleRow>[],restoreBusyId:'',
    categories:[] as Category[],categoryOptions:[] as string[],categoryIndex:0,addingCategory:false,categoryName:'',
    saving:false,categoryRequired:true,confirmDelete:false,saveError:'',
  },
  scope:'',
  sequence:0,
  async onLoad(query:Record<string,string>) {
    if (!store()?.ready) await app.globalData.runtimeReady
    this.scope=ledgerScope()
    const bookId=store()?.currentBookId
    if (!bookId || !app.globalData.gateway) { this.setData({loading:false,error:'请先登录并选择账本'}); return }
    this.setData({view:query.view||'detail',id:query.id||'',selected:decodeURIComponent(query.selected||'all'),bookId,
      hiddenAmount:!!store()?.amountsHidden,writable:canWrite()})
    await this.load()
  },
  onShow() { if (this.data.bookId && !this.valid()) this.setData({loading:false,error:'账本已切换，请返回流水列表'}) },
  onUnload() { ++this.sequence; this.scope='closed' },
  valid(seq?:number) { return this.scope===ledgerScope() && (seq===undefined || seq===this.sequence) && this.data.bookId===store()?.currentBookId },
  editable() { return this.valid() && this.data.writable && canWrite() && !this.data.loading && !this.data.conflict },
  async load() {
    const gateway=app.globalData.gateway
    if (!gateway || !this.valid()) { wx.switchTab({url:'/pages/transactions/index'}); return }
    const seq=++this.sequence
    const {id,view}=this.data
    this.setData({loading:true,error:'',saveError:'',confirmDelete:false})
    if (view==='recycle') {
      const result=await gateway.transactions.trash()
      if (!this.valid(seq)) return
      this.setData(result.ok ? {loading:false,recycleItems:result.data.map(recycleRow)} : {loading:false,error:result.message})
      return
    }
    if (view==='import') { this.setData({loading:false}); return }
    if (view==='filter') {
      const result=await gateway.categories.list()
      if (!this.valid(seq)) return
      if (!result.ok) { this.setData({loading:false,error:result.message}); return }
      const filterOptions:Option[]=[
        {...allRecords,icon:{name:'layers',tone:'muted'}},
        ...result.data.map(c=>({key:'category-'+c.id,categoryId:c.id,label:c.name,icon:categoryIcon(c.name)})),
        {key:'pending',label:'待确认',status:'pending',icon:{name:'clock-3',tone:'muted'}},
        {key:'duplicate',label:'疑似重复',status:'duplicate',icon:{name:'copy',tone:'muted'}},
      ]
      this.setData({loading:false,filterOptions,selected:filterOptions.some(item=>item.key===this.data.selected)?this.data.selected:'all'})
      return
    }
    if (!id) { this.setData({loading:false,error:'未指定流水'}); return }
    const [result,categoryList,accounts]=await Promise.all([gateway.transactions.get(id),gateway.categories.list(),gateway.accounts.list()])
    if (!this.valid(seq)) return
    if (!result.ok || !categoryList.ok || result.data.id!==id) {
      this.setData({loading:false,error:!result.ok ? result.message : !categoryList.ok ? categoryList.message : '流水不存在'}); return
    }
    const transaction=result.data
    const row=transactionRow(transaction)
    const categoryRequired=['expense','income','refund'].includes(row.kind)
    const categories=categoryList.data.filter(item=>item.kind===(row.kind==='refund'?'expense':row.kind))
    const index=categories.findIndex(item=>transaction.categoryId ? item.id===transaction.categoryId : item.name===transaction.category)
    const destination=(accounts.ok && accounts.data.find(item=>item.id===transaction.destinationAccountId)?.name) || transaction.destinationAccountId || ''
    this.setData({loading:false,transaction,original:{...transaction},row,destination,dateText:dayText(row.date)+' '+row.time,
      categoryRequired,categories,categoryOptions:[...categories.map(item=>item.name),'新增分类…'],categoryIndex:index<0 ? categories.length : index,
      addingCategory:categoryRequired && index<0,categoryName:index<0 ? transaction.category : '',warning:mutationWarning(transaction),conflict:false,latest:null})
  },
  chooseFilter(event:WechatMiniprogram.BaseEvent) { this.setData({selected:event.currentTarget.dataset.key}) },
  resetFilter() { this.setData({selected:'all'}) },
  applyFilter() {
    if (!this.valid()) return
    this.getOpenerEventChannel().emit('applyFilter',this.data.filterOptions.find(item=>item.key===this.data.selected) || allRecords)
    wx.navigateBack()
  },
  openImport() { wx.navigateTo({url:'/flows/pages/import/index'}) },
  editField(event:WechatMiniprogram.Input) {
    const transaction=this.data.transaction
    if (transaction && !this.data.saving) this.setData({transaction:{...transaction,[event.currentTarget.dataset.key]:event.detail.value}})
  },
  changeCategory(event:WechatMiniprogram.PickerChange) {
    const index=Number(event.detail.value)
    this.setData({categoryIndex:index,addingCategory:index===this.data.categories.length,categoryName:''})
  },
  inputCategoryName(event:WechatMiniprogram.Input) { this.setData({categoryName:event.detail.value}) },
  async showConflict() {
    const gateway=app.globalData.gateway
    if (!gateway || !this.valid()) return
    this.setData({conflict:true,confirmDelete:false,saving:false})
    const seq=this.sequence
    const result=await gateway.transactions.get(this.data.id)
    if (this.valid(seq)) this.setData({latest:result.ok && result.data.id===this.data.id ? result.data : null})
  },
  async save() {
    const gateway=app.globalData.gateway
    const {transaction,categoryRequired,addingCategory,categories,categoryIndex}=this.data
    if (!gateway || !transaction?.version || !this.editable() || this.data.saving) return
    if (!transaction.merchant.trim()) { this.setData({saveError:'请填写摘要'}); return }
    const seq=this.sequence
    this.setData({saving:true,saveError:''})
    let category=categories[categoryIndex]
    if (categoryRequired && addingCategory) {
      const name=this.data.categoryName.trim()
      if (!name) { this.setData({saving:false,saveError:'请输入分类名称'}); return }
      const created=await gateway.categories.create({name,kind:transaction.kind==='income' ? 'income':'expense'})
      if (!this.valid(seq)) return
      if (!created.ok) { this.setData({saving:false,saveError:created.message}); return }
      category=created.data
      this.setData({addingCategory:false,categories:[...categories,category],categoryOptions:[...categories.map(c=>c.name),name,'新增分类…'],categoryIndex:categories.length})
    }
    if (categoryRequired && !category) { this.setData({saving:false,saveError:'请选择分类'}); return }
    const result=await gateway.transactions.save({...transaction,merchant:transaction.merchant.trim(),...(categoryRequired ? {categoryId:category.id,category:category.name} : {})})
    if (!this.valid(seq)) return
    this.setData({saving:false})
    if (!result.ok) {
      if (result.code==='conflict') await this.showConflict()
      else this.setData({saveError:result.message})
      return
    }
    wx.showToast({title:'已保存',icon:'success'})
    await this.load()
  },
  askDelete() { if (this.editable() && !this.data.warning) this.setData({confirmDelete:true}) },
  cancelDelete() { if (!this.data.saving) this.setData({confirmDelete:false}) },
  async remove() {
    const gateway=app.globalData.gateway
    const {transaction,saving,confirmDelete}=this.data
    if (!gateway || !transaction?.version || !confirmDelete || !this.editable() || saving || mutationWarning(transaction)) return
    const seq=this.sequence
    this.setData({saving:true,saveError:''})
    const result=await gateway.transactions.remove(transaction.id,transaction.version)
    if (!this.valid(seq)) return
    this.setData({confirmDelete:false,saving:false})
    if (result.ok) { wx.switchTab({url:'/pages/transactions/index'}); return }
    if (result.code==='conflict') await this.showConflict()
    else this.setData({saveError:result.message})
  },
  async restore(event:WechatMiniprogram.BaseEvent) {
    const gateway=app.globalData.gateway
    const item=this.data.recycleItems.find(row=>row.id===event.currentTarget.dataset.id)
    if (!gateway || !item?.version || item.warning || !this.editable() || this.data.restoreBusyId) return
    const seq=this.sequence
    this.setData({restoreBusyId:item.id,saveError:''})
    if (item.linked) {
      const answer=await wx.showModal({title:'恢复这笔还款？',content:'恢复后会重新扣减来源账户余额，并更新信用卡账单。',confirmText:'确认恢复'})
      if (!this.valid(seq)) return
      if (!answer.confirm || !this.editable()) { this.setData({restoreBusyId:''}); return }
    }
    const result=await gateway.transactions.restore(item.id,item.version)
    if (!this.valid(seq)) return
    this.setData({restoreBusyId:''})
    if (!result.ok && result.code!=='conflict') { this.setData({saveError:result.message}); return }
    wx.showToast({title:result.ok?'流水已恢复':'流水已更新，请重新核对',icon:result.ok?'success':'none'})
    await this.load()
  },
})
