import assert from 'node:assert/strict'
import { withService } from './test-service.mjs'
import { HttpFinanceGateway } from '../miniprogram/core/http-gateway.ts'

await withService(async origin=>{
  const storage = new Map()
  globalThis.wx = {
    getStorageSync: key=>storage.get(key),
    setStorageSync: (key,value)=>storage.set(key,value),
    request({url,method,header,data,success,fail}) {
      assert.equal(new URL(url).origin, origin)
      fetch(url, { method, headers:header, body:JSON.stringify(data), redirect:'error', signal:AbortSignal.timeout(10000) })
        .then(async r=>success({statusCode:r.status,header:Object.fromEntries(r.headers),data:await r.json()}))
        .catch(error=>fail({errMsg:error.message}))
    },
  }
  async function read(request) {
    const result = await request
    assert.ok(result.ok, result.code+' '+result.message)
    return result.data
  }
  let gateway = new HttpFinanceGateway(origin)
  await read(gateway.session.loginWithWechatCode('lunch','午餐验收'))
  const [book] = await read(gateway.books.list())
  await read(gateway.books.switchBook(book.id))
  assert.ok((await read(gateway.capabilities.get())).repayment.sourceSelection)
  const now = new Date()
  const month = new Date(now.getTime()+8*3600*1000).toISOString().slice(0,7)
  const baseline = { monthlyIncomeFen:600000, monthlyFixedCostsFen:300000, monthlyGoalFen:100000 }
  await read(gateway.baselines.save(baseline))
  assert.deepEqual(await read(gateway.baselines.get()),baseline)
  const card = await read(gateway.accounts.save({name:'午餐卡', type:'debit', balanceFen:100000}))
  const category = await read(gateway.categories.create({name:'工作午餐',kind:'expense'}))
  await read(gateway.budgets.save({categoryId:category.id,category:category.name,period:month,limitFen:10000}))
  async function verify(count) {
    const expense = count*2560
    const [accounts, home, page, weekly, monthly, yearly, byCategory, budgets] = await Promise.all([
      gateway.accounts.list(),gateway.homeSnapshot.get(book.id),gateway.transactions.list({month,categoryId:category.id}),
      gateway.weeklyReports.current(),gateway.analytics.monthly(),gateway.analytics.yearly(),gateway.analytics.byCategory(),gateway.budgets.list(),
    ].map(read))
    assert.equal(page.items.length,count)
    assert.equal(accounts.find(a=>a.id===card.id).balanceFen,100000-expense)
    assert.equal(home.safeToSpend.amountFen,200000-expense)
    assert.equal(home.safeToSpend.monthlySpentFen,expense)
    assert.equal(weekly.daily.reduce((sum,x)=>sum+x.amountFen,0),expense)
    assert.equal(page.summary.spentFen,expense)
    assert.equal(monthly.periods.find(x=>x.period===month).spentFen,expense)
    assert.equal(yearly.periods.find(x=>x.period===month).balanceFen,0-expense)
    assert.equal(byCategory.totalFen,expense)
    assert.equal(budgets.find(b=>b.categoryId===category.id).spentFen,expense)
    console.log('Active entries',count,'balance and available (fen)',100000-expense,200000-expense)
  }
  await verify(0)
  const input = { merchant:'午餐', sourceAccountId:card.id, accountName:card.name, categoryId:category.id,
    kind:'expense', category:category.name, amountFen:2560, occurredAt:now.toISOString(), status:'confirmed' }
  const created = await read(gateway.transactions.save(input,'first-lunch'))
  await verify(1)
  assert.equal((await read(gateway.transactions.save(input,'first-lunch'))).id,created.id)
  assert.equal((await gateway.transactions.save({...input,amountFen:2900},'first-lunch')).code,'conflict')
  await verify(1)
  const changed = await read(gateway.transactions.save({...created,note:'食堂'}))
  assert.equal((await gateway.transactions.remove(created.id,created.version)).code,'conflict')
  await read(gateway.transactions.remove(changed.id,changed.version))
  await verify(0)
  const [deleted] = await read(gateway.transactions.trash())
  await read(gateway.transactions.restore(deleted.id,deleted.version))
  await verify(1)
  gateway = new HttpFinanceGateway(origin)
  await read(gateway.session.get())
  await read(gateway.books.list())
  await verify(1)
  console.log('Lunch HTTP checks passed.')

  // Seed a statement using the existing administrator-free HTTP API. Everything else uses the app gateway.
  const credit = await read(gateway.accounts.save({ name:'信用卡', type:'credit', balanceFen:-228000 }))
  const source = await read(gateway.accounts.save({ name:'还款账户', type:'debit', balanceFen:300000 }))
  const tokens = storage.get('mingzhang.http.tokens.v1.'+encodeURIComponent(origin))
  const response = await fetch(origin+'/api/v1/books/'+book.id+'/statements', {
    method:'PUT', redirect:'error',
    headers:{ 'Content-Type':'application/json', Authorization:'Bearer '+tokens.accessToken },
    body:JSON.stringify({ accountId:credit.id, period:month, dueAt:now.toISOString(), totalFen:228000, openingAmountFen:228000 }),
  })
  const { data: statement } = await response.json()
  assert.ok(response.ok && statement.id)
  assert.ok((await read(gateway.capabilities.get())).repayment.reversible)
  const pay = (key, version, amount = 100000) => gateway.repayments.record(statement.id, amount, {
    sourceAccountId:source.id, key, version, occurredAt:now.toISOString(),
  })
  async function verifyPayment(remaining, version) {
    const snapshot = await read(gateway.statements.get(statement.id))
    assert.equal(snapshot.totalFen - snapshot.paidFen, remaining)
    assert.equal(snapshot.version, version)
    const accounts = await read(gateway.accounts.list())
    assert.equal(accounts.find(a=>a.id === source.id).balanceFen, 300000 - snapshot.paidFen)
    assert.equal(accounts.find(a=>a.id === credit.id).balanceFen, -remaining)
    assert.equal(accounts.find(a=>a.id === card.id).balanceFen, 97440)
    assert.equal((await read(gateway.weeklyReports.current())).spentFen, 2560)
    assert.equal((await read(gateway.analytics.byCategory())).totalFen, 2560)
    console.log('Statement version', version, 'remaining (fen)', remaining)
  }
  await read(pay('initial', statement.version))
  await verifyPayment(128000, 2)
  const payment = await read(pay('second', 2))
  await verifyPayment(28000, 3)
  assert.equal((await read(pay('second', 2))).transactionId, payment.transactionId)
  await verifyPayment(28000, 3)
  const entry = await read(gateway.transactions.get(payment.transactionId))
  await read(gateway.transactions.remove(entry.id, entry.version))
  await verifyPayment(128000, 4)
  await read(gateway.transactions.restore(entry.id, entry.version+1))
  await verifyPayment(28000, 5)
  assert.equal((await pay('too-much', 5, 30000)).ok, false)
  await verifyPayment(28000, 5)
  console.log('Repayment HTTP checks passed.')
})
