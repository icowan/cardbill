import fs from 'node:fs'
import path from 'node:path'
import { chromium } from 'playwright'

const root = path.resolve('miniprogram/assets')
const sourceRoot = path.resolve('node_modules/lucide-static/icons')
const chromeCandidates = [
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
]
const executablePath = chromeCandidates.find(candidate => fs.existsSync(candidate))

const icons = [
  ['tabbar/today.png', 'house', '#667069'],
  ['tabbar/today-active.png', 'house', '#176b4d'],
  ['tabbar/transactions.png', 'receipt-text', '#667069'],
  ['tabbar/transactions-active.png', 'receipt-text', '#176b4d'],
  ['tabbar/weekly.png', 'chart-no-axes-column-increasing', '#667069'],
  ['tabbar/weekly-active.png', 'chart-no-axes-column-increasing', '#176b4d'],
  ['tabbar/assets.png', 'wallet-cards', '#667069'],
  ['tabbar/assets-active.png', 'wallet-cards', '#176b4d'],
  ['icons/settings.png', 'settings', '#171c18'],
  ['icons/plus.png', 'plus', '#ffffff'],
  ['icons/image.png', 'image', '#171c18'],
  ['icons/camera.png', 'camera', '#171c18'],
  ['icons/clipboard-paste.png', 'clipboard-paste', '#171c18'],
  ['icons/message-square.png', 'message-square', '#171c18'],
  ['icons/pen-line.png', 'pen-line', '#171c18'],
  ['icons/filter-green.png', 'filter', '#176b4d'],
  ['icons/file-up-green.png', 'file-up', '#176b4d'],
  ['icons/trash-2-green.png', 'trash-2', '#176b4d'],
  ['icons/chevron-right.png', 'chevron-right', '#667069'],
  ['icons/users-green.png', 'users', '#176b4d'],
  ['icons/ellipsis.png', 'ellipsis', '#667069'],
  ['icons/user-round-plus-green.png', 'user-round-plus', '#176b4d'],
  ['icons/crown-green.png', 'crown', '#176b4d'],
  ['icons/pen-line-green.png', 'pen-line', '#176b4d'],
  ['icons/eye-green.png', 'eye', '#176b4d'],
  ['icons/triangle-alert-red.png', 'triangle-alert', '#c33d36'],
]

const browser = await chromium.launch({ headless: true, ...(executablePath ? { executablePath } : {}) })
const page = await browser.newPage({ viewport: { width: 81, height: 81 }, deviceScaleFactor: 1 })

try {
  for (const [output, name, color] of icons) {
    const isTabBar = output.startsWith('tabbar/')
    const canvasSize = isTabBar ? 81 : 48
    const iconSize = isTabBar ? 48 : 40
    const source = fs.readFileSync(path.join(sourceRoot, `${name}.svg`), 'utf8')
      .replace(/width="[^"]+"/, `width="${iconSize}"`)
      .replace(/height="[^"]+"/, `height="${iconSize}"`)
    await page.setViewportSize({ width: canvasSize, height: canvasSize })
    await page.setContent(`<style>html,body{margin:0;width:${canvasSize}px;height:${canvasSize}px;background:transparent}body{display:grid;place-items:center;color:${color}}svg{display:block}</style>${source}`)
    const target = path.join(root, output)
    fs.mkdirSync(path.dirname(target), { recursive: true })
    await page.screenshot({ path: target, omitBackground: true })
  }
} finally {
  await browser.close()
}

console.log(`Generated ${icons.length} local Lucide PNG assets.`)
