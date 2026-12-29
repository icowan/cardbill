import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { designURL, launch } from './design-browser.mjs'

const config = JSON.parse(fs.readFileSync('miniprogram/app.json', 'utf8'))
const routes = [...config.pages, ...config.subpackages.flatMap(p => p.pages.map(name=>p.root+'/'+name))].sort()
const folder = new URL('./2026-12-29-02-明账逐页设计稿/',designURL)
const index = fs.readFileSync(new URL('./2026-12-29-04-明账设计索引.md',designURL),'utf8')
const images = fs.readdirSync(folder, { recursive:true }).filter(f=>f.endsWith('.png'))
const browser = await launch()
try {
  const page = await browser.newPage({ viewport:{width:1440,height:1000},colorScheme:'light' })
  const errors = []
  page.on('pageerror',e=>errors.push(e.message))
  await page.goto(designURL)
  const screens = await page.evaluate(()=>directory.map(id=>({
    id,number:no(id),name:all[id].name,route:routeOf(all[id].route).split('?')[0],
  })))
  assert.equal(screens.length,86)
  assert.equal(images.length,screens.length)
  assert.deepEqual([...new Set(screens.filter(s=>s.id!=='pro').map(s=>s.route))].sort(),routes)
  for (const s of screens) {
    const img = images.find(f=>path.basename(f)===s.number+'-'+s.name+'.png')
    assert.ok(img && index.includes(img),'设计稿或索引缺失 '+s.id)
    if(s.id==='pro')continue
    const entry = index.split('\n').find(line=>line.includes('`'+s.route+'`'))
    assert.ok(entry?.includes(img),'路由与画板不一致 '+s.id)
    assert.ok(fs.existsSync(path.resolve('miniprogram',s.route+'.wxml')))
  }
  for (const [width,height] of [[320,640],[375,812],[390,844],[430,932]]) {
    await page.setViewportSize({width,height})
    for (const theme of ['light','dark']) {
      const problems = await page.evaluate(mode=>{
        document.documentElement.dataset.theme=mode
        const problems=[]
        for(const id of directory){
          openBoard(id)
          const main=document.querySelector('.screen')
          if(!main || main.scrollWidth>main.clientWidth+1) problems.push(id+' horizontal overflow')
          const dock=document.querySelector('.dock,.tabs')
          if(dock && main?.lastElementChild){
            main.scrollTop=main.scrollHeight
            if(main.lastElementChild.getBoundingClientRect().bottom>dock.getBoundingClientRect().top+2) problems.push(id+' obscured by dock')
          }
          for(const node of main.querySelectorAll('button')) {
            if(!node.textContent.trim() && !node.getAttribute('aria-label'))problems.push(id+' unlabeled button')
          }
        }
        return problems
      },theme)
      assert.deepEqual(problems,[],width+'px '+theme+': '+problems.join(', '))
    }
  }
  await page.emulateMedia({ reducedMotion:'reduce' })
  await checkBookFlows(page)
  assert.deepEqual(errors,[])
  console.log('Prototype only:',images.length,'boards,',routes.length,'registered routes. Four mobile widths in light and dark.')
} finally {
  await browser.close()
}

async function checkBookFlows(page) {
  const open = id => page.evaluate(id => openBoard(id), id)
  const phone = page.locator('.phone')
  async function click(...actions) {
    for (const to of actions) await phone.locator('[data-to="'+to+'"]').first().click({ timeout:3000 })
  }
  const field = key => phone.locator('[data-key="'+key+'"]')
  const text = () => phone.innerText()

  await open('transactions')
  await click('entry:0')
  await field('editNote').fill('原流水备注')
  await click('!saveEntry', 'manual')
  await field('merchant').fill('个人午餐')
  for (const key of '25.60') await click('digit:'+key)
  await click('!post', 'transactions', 'entry:0')
  assert.equal(await field('editNote').inputValue(), '', '新增流水不应继承旧备注')
  await click('back', 'entry:1')
  assert.equal(await field('editNote').inputValue(), '原流水备注')
  await click('back', 'today')
  const personal = await page.evaluate(()=>monthSpent())
  await click('books', 'book:我们的小家')
  assert.doesNotMatch(await text(), /个人午餐/)
  await click('transactions')
  assert.doesNotMatch(await text(), /个人午餐/)
  await click('today', 'books', 'book:我的账本')
  assert.match(await text(), /个人午餐/)
  assert.equal(await page.evaluate(()=>monthSpent()),personal)

  await click('books', 'intro-book')
  await field('name').fill('旅行账本')
  await click('!book', 'add-account')
  await field('accName').fill('旅行备用金')
  await field('accVal').fill('500')
  await click('!account', 'intro-reminders', 'intro-check', '!createBook')
  await click('assets')
  assert.match(await text(), /旅行备用金/)
  await click('books', 'book:我的账本', 'assets')
  assert.doesNotMatch(await text(), /旅行备用金/)

  await open('baseline')
  await field('income').fill('6000')
  await field('fixed').fill('3000')
  await field('saving').fill('1000')
  await click('!base', '!book', 'intro-reminders', 'intro-check')
  await click('!createBook', 'manual', 'add-account')
  await field('accName').fill('零钱')
  await field('accVal').fill('1000')
  await click('!account')
  assert.equal(await field('account').inputValue(), '零钱')
  assert.equal(await page.evaluate(()=>available()), 200000)

  for (const [target,bill,remaining] of [
    ['助学贷款','不关联',128000], ['招行信用卡','不关联',128000], ['招行信用卡','11 月账单',28000],
  ]) {
    await open('draft-pay')
    const before = await page.evaluate(()=>monthSpent())
    await field('draftDst').selectOption({label:target})
    await field('draftBill').selectOption({label:bill})
    await click('!draftpay')
    assert.equal(await page.evaluate(()=>pendingAmount()), remaining, target+' '+bill)
    assert.equal(await page.evaluate(()=>monthSpent()), before)
    if (bill==='不关联') assert.ok((await text()).includes('还款至'+target))
  }

  await open('import-review')
  const count = () => page.evaluate(()=>liveRecords().length)
  const original = await count()
  await click('!import', 'back')
  assert.equal(await page.evaluate(()=>current), 'transactions')
  await page.evaluate(()=>actionFor('import'))
  assert.equal(await count(), original+3, '重复确认同一次导入')
  await click('@ledger', 'import', '@file', '!chooseFile')
  await click('importing', 'import-review', '!import')
  assert.equal(await count(), original+6, '独立批次应能正常导入')

  await open('today')
  await click('books', 'book:我们的小家', 'settings', 'family')
  await click('member', '@transfer', '!transfer', 'back')
  await click('export', 'pick:scope:完整账本')
  assert.match(await text(), /只有账本所有者可以导出/)
  assert.equal(await phone.locator('[data-to="export-ready"]').count(), 0)
  await click('!profile', 'export-ready')
  assert.match(await text(), /个人资料/)
  await click('back', 'back', 'books', 'book:我的账本')
  await click('settings', 'export', 'pick:scope:完整账本', 'export-ready')
  assert.match(await text(), /完整账本/)
  console.log('Prototype interactions passed: notes, books, repayments, import and export permissions.')
}
