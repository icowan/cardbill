import assert from 'node:assert/strict'
import path from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

export async function checkScenarios(mini, fixture, width, dir) {
  const dataset = data => ({ currentTarget: { dataset: data } })
  const input = value => ({ detail: { value } })
  let page
  let count = 0

  async function open(name, query = '') {
    const route = name.startsWith('pages/') ? name : 'flows/pages/' + name + '/index'
    page = await mini.reLaunch('/' + route + query)
    await wait(700)
    assert.equal(page.path, route)
  }
  async function check(board, key, expected) {
    await wait(300)
    const data = await page.data()
    assert.ok(!data.loading && !data.error && !data.unavailable, board+' '+(data.error || '页面不可用'))
    assert.equal(data[key], expected, board+' '+key)
    assert.ok((await page.size()).width <= width, board+' 超过视口')
    if (dir) await mini.screenshot({ path:path.join(dir, board+'.png') })
    count++
    console.log('Checked board', board)
  }

  await open('pages/today/index')
  await page.callMethod('explain')
  await wait(650)
  await check('22', 'showDetails', true)
  await open('pages/transactions/index')
  for (const [board,key] of [['27','calendar'],['28','pending']]) {
    await page.callMethod('switchView', dataset({key}))
    await wait(400)
    await check(board, 'active', key)
  }
  for (const [board,name,view] of [
    ['23','family','books'], ['25','record','filter'], ['26','record','recycle'],
    ['36','report','action'], ['37','report','reports'], ['38','report','category'],
    ['40','report','yearly'], ['52','account','timeline'], ['53','account','liabilities'],
    ['49','account','account-edit'], ['56','account','loan-edit'],
  ]) {
    await open(name, '?view='+view)
    await check(board, 'view', view)
    if (board === '38') {
      const chart = await page.$('category-chart')
      const ring = await chart.$('.ring')
      const title = await page.$('.title')
      const { top } = await ring.offset()
      assert.ok(top >= (await title.offset()).top + (await title.size()).height, '分类环图覆盖标题')
      assert.ok((await ring.size()).width >= 160)
      const [,second] = await chart.$$('.legend button')
      await second.tap()
      await wait(300)
      assert.equal(await chart.data('selected'), 1)
    }
  }
  for (const [board,view,id] of [
    ['48','account-edit',fixture.accountId], ['50','statement',fixture.statementId],
    ['54','loan',fixture.loanId], ['55','loan-edit',fixture.loanId],
  ]) {
    assert.ok(id)
    await open('account', '?view='+view+'&id='+id)
    await check(board, 'id', id)
  }
  await open('account', '?view=repay&id='+fixture.statementId)
  assert.equal(await page.data('sourceIndex'), -1, '多个账户不能默认扣款')
  await page.callMethod('selectSource', input(0))
  await page.callMethod('inputRepayment', input('1000'))
  assert.match(await page.data('previewText'), /280\.00$/)
  await check('51', 'blocked', '')

  for (const [board,view] of [[41,'budget'], [44,'goal']]) {
    await open('report', '?view='+view)
    await check(String(board), 'view', view)
    const [item] = await page.data(view+'s')
    const type = view === 'budget' ? 'Budget' : 'Goal'
    await page.callMethod('edit'+type, dataset({id:item.id}))
    await check(String(board+1), 'editing'+type+'Id', item.id)
    await page.callMethod('cancel'+type)
    await page.callMethod('add'+type)
    await check(String(board+2), view+'EditorOpen', true)
  }
  for (const [board,view] of [[61,'category'],[64,'recurring']]) {
    await open('rules', '?view='+view)
    if (board === 64) await check('64', 'view', view)
    const [item] = await page.data(view+'Rules')
    const type = view === 'category' ? 'CategoryEditor' : 'RecurringEditor'
    await page.callMethod('open'+type, dataset({id:item.id}))
    await check(String(board+1), view+'EditingId', item.id)
    await page.callMethod('cancel'+type)
    await page.callMethod('open'+type)
    await check(String(board+2), view+'EditorOpen', true)
  }
  await open('capture', '?mode=manual')
  const categories = await page.data('manualCategories')
  const index = categories.findIndex(item => item.name === '餐饮')
  assert.notEqual(index, -1)
  await page.callMethod('changeManualCategory', dataset({index}))
  await page.callMethod('inputMerchant', input('午餐'))
  for (const key of '25.60') await page.callMethod('pressDigit', dataset({key}))
  await check('13', 'manualAmount', '25.60')
  await page.callMethod('saveManual')
  await wait(600)
  await check('21', 'phase', 'success')
  assert.match(await page.data('savedAmount'), /25\.60$/)
  await open('export')
  await page.callMethod('createExport')
  for (let i = 0; i < 24 && (await page.data('task'))?.status === 'preparing'; i++) await wait(500)
  assert.equal((await page.data('task'))?.status, 'ready')
  await check('72', 'downloadState', 'idle')
  await mini.evaluate(function (id) {
    const { store } = getApp().globalData
    return store.switchBook(id).then(() => {
      if (store.currentBookId !== id) throw Error('切换空账本失败')
      return true
    })
  }, fixture.personalId)
  await open('pages/today/index')
  assert.equal((await page.data('recent')).length, 0)
  await check('75', 'bookId', fixture.personalId)
  await open('pages/weekly/index')
  assert.equal((await page.data('report')).status, 'insufficient_data')
  await check('76', 'needsLogin', false)
  await open('capture', '?mode=manual')
  assert.equal((await page.data('manualAccounts')).length, 0)
  await check('79', 'loadingManualAccounts', false)
  console.log('Additional native scenarios passed:', count)
}
