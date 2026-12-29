import { existsSync } from 'node:fs'
import { chromium } from 'playwright'

export const designURL = new URL('../../docs/design/2026-12-29-01-明账小程序全页面交互设计稿.html', import.meta.url).href
export const launch = () => {
  const executablePath = [
    process.env.CHROME_BIN,
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
  ].find(file => file && existsSync(file))
  return chromium.launch({ headless: true, ...(executablePath && { executablePath }) })
}
