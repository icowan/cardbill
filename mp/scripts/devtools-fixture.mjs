import assert from 'node:assert/strict'
import { setTimeout as wait } from 'node:timers/promises'

// Only disposable accounts created via the local application API. No production session or wx.login.
export async function seed(origin) {
  assert.equal(new URL(origin).hostname,'127.0.0.1')
  let token
  const request = async (path, body, method = body ? 'POST' : 'GET', key) => {
    const response = await fetch(origin + '/api/v1' + path, {
      method, body: JSON.stringify(body), redirect:'error',
      headers:{ 'Content-Type':'application/json', ...(token && { Authorization:'Bearer '+token }), ...(key && {'Idempotency-Key':key}) },
    })
    const envelope = await response.json()
    assert.ok(response.ok && envelope.success, path+' '+envelope.message)
    return envelope.data
  }
  const session = await request('/session/wechat',{code:'layout-local',displayName:'林然'})
  token = session.accessToken
  const [personal] = await request('/books')
  const book = await request('/books',{name:'我们的小家',kind:'family'})
  const root = '/books/'+book.id
  const account = await request(root+'/accounts',{name:'招商银行',type:'debit',institution:'招商银行',lastFour:'6829',openingBalanceFen:2842860})
  const credit = await request(root+'/accounts',{name:'招商信用卡',type:'credit',institution:'招商银行',lastFour:'4321',openingBalanceFen:-128000})
  await request(root+'/accounts',{name:'微信钱包',type:'cash',openingBalanceFen:432000})
  const category = (await request(root+'/categories')).find(c=>c.name==='餐饮')
  const day = new Date(Date.now()+28800000).toISOString().slice(0,10)
  const future = new Date(Date.now()+86400000).toISOString()
  const loan = await request(root+'/liabilities', { name:'住房贷款', balanceFen:1200000, monthlyPaymentFen:260000, nextDueAt:future })
  await request(root+'/goals', { name:'旅行基金', targetFen:1000000, savedFen:320000, dueAt:future }, 'PUT')
  const statement = await request(root+'/statements',{accountId:credit.id,period:day.slice(0,7),dueAt:future,totalFen:128000,openingAmountFen:128000},'PUT')
  await request(root+'/baselines',{monthlyIncomeFen:1500000,monthlyFixedCostsFen:480000,monthlyGoalFen:300000},'PUT')
  let transaction
  for (const [name,value,cat] of [['盒马鲜生',6860,'餐饮'],['Manner Coffee',3200,'餐饮'],['地铁出行',800,'交通']]) {
    const categoryId = (await request(root+'/categories')).find(c=>c.name===cat).id
    transaction = await request(root+'/transactions',{merchant:name,amountFen:value,categoryId,sourceAccountId:account.id,kind:'expense',occurredAt:new Date().toISOString()},'POST',name==='地铁出行'?'metro':name==='盒马鲜生'?'market':'coffee')
  }
  await request(root+'/budgets',{categoryId:category.id,limitFen:150000,period:day.slice(0,7)},'PUT')
  await request(root+'/category-rules',{merchant:'午餐',priority:1,enabled:true,categoryId:category.id})
  await request(root+'/recurring-rules',{categoryId:category.id,accountId:account.id,kind:'expense',interval:1,frequency:'daily',localTime:'00:00',merchant:'工作餐',amountFen:1500,startDate:day,enabled:true})
  let occurrence
  for(let i=0; i<30 && !occurrence; i++){
    await wait(200)
    ;[occurrence] = await request(root+'/recurring-occurrences?status=pending')
  }
  assert.ok(occurrence,'未生成可验证的真实周期账')
  return { bookId:book.id, personalId:personal.id, accountId:account.id, loanId:loan.id, statementId:statement.id, queries:{
    '/flows/pages/report/index':'?view=monthly',
    '/flows/pages/record/index':'?id='+transaction.id,
    '/flows/pages/account/index':'?view=account&id='+account.id,
    '/flows/pages/occurrence/index':'?id='+occurrence.id,
    '/flows/pages/onboarding/index':'?mode=baseline',
  }}
}

export async function connectLocal(mini,origin,bookId,guestImage){
  await mini.evaluate(function (url) { return getApp().initializeRuntime(url).then(() => true) }, origin)
  await wait(800)
  const guest = await mini.currentPage()
  assert.equal(await guest.data('needsLogin'), true)
  if (guestImage) await mini.screenshot({ path:guestImage })
  // The 2.x evaluation bridge wraps the function body in a synchronous function.
  await mini.evaluate(function (id) {
    const { gateway, store } = getApp().globalData
    return gateway.session.loginWithWechatCode('layout-local', '林然').then(result => {
      if (!result.ok) throw Error(result.message)
      return store.bootstrap()
    }).then(() => store.switchBook(id)).then(() => {
      if (store.currentBookId !== id) throw Error('未进入验收账本')
      return true
    })
  }, bookId)
  await mini.reLaunch('/pages/today/index')
  await wait(800)
  const page=await mini.currentPage()
  assert.equal(await page.data('bookId'),bookId,'未载入隔离测试数据')
}
