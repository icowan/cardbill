import fs from 'node:fs'
import path from 'node:path'
import { chromium } from 'playwright'

const designPath = path.resolve('../docs/design/2026-07-11-01-明账微信小程序全页面交互设计稿.html')
const html = fs.readFileSync(designPath, 'utf8')
const screensBlock = html.slice(html.indexOf('const screens = ['), html.indexOf('const states = ['))
const statesBlock = html.slice(html.indexOf('const states = ['), html.indexOf('const tabTargets = ['))
const screenCount = (screensBlock.match(/\{id:'/g) ?? []).length
const stateCount = (statesBlock.match(/\{id:'/g) ?? []).length
if (screenCount !== 56) throw new Error(`设计稿主视图应为 56，实际 ${screenCount}`)
if (stateCount !== 14) throw new Error(`状态画廊应为 14，实际 ${stateCount}`)

const executablePath = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
if (!fs.existsSync(executablePath)) throw new Error('未找到用于设计检查的本机 Google Chrome')
const browser = await chromium.launch({ headless: true, executablePath })
const viewports = [{ width: 1440, height: 1000 }, { width: 320, height: 760 }, { width: 390, height: 844 }, { width: 430, height: 932 }]

try {
  for (const viewport of viewports) {
    const page = await browser.newPage({ viewport })
    await page.goto(`file://${designPath}`)
    await page.waitForSelector('[data-od-id="phone-prototype"]')
    const overflow = await page.evaluate(() => ({ scrollWidth: document.documentElement.scrollWidth, clientWidth: document.documentElement.clientWidth }))
    if (overflow.scrollWidth > overflow.clientWidth + 1) throw new Error(`${viewport.width}px 存在页面级水平溢出：${JSON.stringify(overflow)}`)
    const buttons = await page.locator('button').evaluateAll(nodes => nodes.map(node => { const rect = node.getBoundingClientRect(); return { text: node.textContent?.trim(), width: rect.width, height: rect.height, visible: rect.width > 0 && rect.height > 0 } }).filter(item => item.visible && (item.width < 44 || item.height < 44)))
    if (buttons.length) throw new Error(`${viewport.width}px 存在小于 44px 的按钮：${JSON.stringify(buttons.slice(0, 3))}`)
    await page.screenshot({ path: path.join('/tmp', `mingzhang-design-${viewport.width}.png`), fullPage: true })
    await page.close()
  }
} finally {
  await browser.close()
}

console.log(`Design check passed: ${screenCount} views, ${stateCount} states, desktop and 320/390/430px screenshots.`)
