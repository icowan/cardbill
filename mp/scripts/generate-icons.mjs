import fs from 'node:fs'
import path from 'node:path'
import { designURL, launch } from './design-browser.mjs'

// Dynamic category, account and action names, plus all literal names in templates.
const names = new Set([
  'utensils', 'coffee', 'shopping-bag', 'shopping-basket', 'train-front', 'house', 'music-2',
  'package', 'credit-card', 'briefcase-business', 'ellipsis', 'corner-up-left', 'arrow-left-right',
  'wallet', 'landmark', 'message-circle', 'graduation-cap', 'chart-pie', 'flag', 'calendar-check',
  'piggy-bank', 'user-round', 'users', 'layers', 'clock-3', 'copy', 'settings', 'scan-text',
  'triangle-alert', 'circle-check', 'eye', 'eye-off', 'chevron-right', 'chevron-down', 'plus',
  'refresh-cw', 'circle-alert', 'x', 'check', 'book-open', 'chart-column', 'scan-line', 'inbox',
])
for (const file of fs.globSync('miniprogram/{auth,pages,flows,components}/**/*.wxml')) {
  for (const [, name] of fs.readFileSync(file, 'utf8').matchAll(/<mz-icon\b[^>]*?\bname="([a-z0-9-]+)"/g)) names.add(name)
}
const root = 'miniprogram/assets'
for (const dir of ['art','symbols','tabbar']) fs.mkdirSync(path.join(root,dir), { recursive: true })
fs.copyFileSync('node_modules/lucide-static/LICENSE', path.join(root, 'symbols/LICENSE.txt'))
const svg = name => fs.readFileSync(path.join('node_modules/lucide-static/icons', name + '.svg'), 'utf8')
const browser = await launch()
try {
  const sheet = await browser.newPage({ viewport: { width: 96, height: 480 } })
  // The row order is shared with components/mz-icon. A single strip avoids separate theme files.
  const tones = ['#19191d','#ffffff','#74757e','#ed5726','#3873de','#11835e','#815aca','#cc303a','#bb720b','#128995']
  const capture = async (name, file, colors, size = 48, glyph = 45) => {
    const cells = colors.map(c => '<div style="color:'+c+'">'+svg(name)+'</div>').join('')
    await sheet.setContent('<style>body{margin:0}div{width:'+size+'px;height:'+size+'px;display:grid;place-items:center}svg{height:'+glyph+'px;width:'+glyph+'px;stroke-width:1.9}</style>'+cells)
    await sheet.screenshot({ path: path.join(root,file+'.png'), omitBackground: true, clip: { x:0,y:0,width:size,height:size*colors.length } })
  }
  for (const name of names) await capture(name, 'symbols/'+name, tones)
  for (const [key, name] of Object.entries({ today:'house', transactions:'receipt-text', weekly:'chart-no-axes-column', assets:'wallet' })) {
    await capture(name,'tabbar/'+key,['#75757f'],81,47)
    await capture(name,'tabbar/'+key+'-active',['#f45a28'],81,47)
  }

  // Rasterize only the original vector artwork. All amounts, navigation and buttons remain native.
  const page = await browser.newPage({ viewport: {width:390,height:320}, deviceScaleFactor: 2, colorScheme:'light' })
  await page.goto(designURL)
  await page.evaluate(() => {
    document.getElementById('app').innerHTML = '<div id="artwork" class="land" style="margin:0;padding:0;width:390px;height:320px"></div>'
  })
  for (const mode of ['dawn','dusk']) {
    await page.evaluate(key => { document.getElementById('artwork').innerHTML = landscape(key) }, mode)
    await page.screenshot({ path:path.join(root,'art',mode+'.jpg'), quality:94 })
  }
  await page.evaluate(() => {
    document.body.style.background = 'transparent'
    document.getElementById('app').innerHTML = mark()
    document.querySelector('.mark').style.cssText='width:72px;height:72px'
  })
  await page.screenshot({ path:path.join(root,'art/mark.png'), clip:{x:0,y:0,width:72,height:72}, omitBackground:true })
  console.log('Generated', names.size, 'Lucide strips, 8 tab icons and 3 art assets.')
} finally {
  await browser.close()
}
