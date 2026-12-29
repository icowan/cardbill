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
  assert.deepEqual(errors,[])
  console.log('Prototype only:',images.length,'boards,',routes.length,'registered routes. Four mobile widths in light and dark.')
} finally {
  await browser.close()
}
