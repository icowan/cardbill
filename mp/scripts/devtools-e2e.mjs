import assert from 'node:assert/strict'
import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import {
  assertCentered,
  assertInsideViewport,
  assertMinTouchTarget,
  assertNoOverlap,
  assertSameRow,
} from './layout-assertions.mjs'
import {
  classifyDevToolsOutcome,
  DEVTOOLS_LAYOUT_STATUS,
  errorText,
  isOnlyServicePortDisabledCLIError,
} from './devtools-status.mjs'

const require = createRequire(import.meta.url)
const projectPath = path.resolve('.')
const miniProgramRoot = path.join(projectPath, 'miniprogram')
const appConfig = JSON.parse(fs.readFileSync(path.join(miniProgramRoot, 'app.json'), 'utf8'))
const allRoutes = [
  ...appConfig.pages,
  ...appConfig.subpackages.flatMap(group => group.pages.map(page => `${group.root}/${page}`)),
].map(route => `/${route}`)
const requestedRoute = process.env.LAYOUT_ROUTE
const requiredMode = process.argv.includes('--required') || ['1', 'true'].includes(String(process.env.DEVTOOLS_LAYOUT_REQUIRED).toLowerCase())
const cliCandidates = [
  '/Applications/wechatwebdevtools.app/Contents/MacOS/cli',
  '/Applications/WeChatWebDevTools.app/Contents/MacOS/cli',
  '/Applications/微信开发者工具.app/Contents/MacOS/cli',
]
let miniProgram

class ServicePortDisabledCLIError extends Error {}

const rect = async element => {
  assert.ok(element, '目标元素不存在')
  const [offset, size] = await Promise.all([element.offset(), element.size()])
  return {
    left: Number(offset.left),
    top: Number(offset.top),
    width: Number(size.width),
    height: Number(size.height),
  }
}

const screenshotPath = route => path.join(os.tmpdir(), `mingzhang-layout-${route.replace(/^\//, '').replaceAll('/', '-')}.png`)
const wait = milliseconds => new Promise(resolve => setTimeout(resolve, milliseconds))
const withTimeout = (promise, label, milliseconds = 10000) => Promise.race([
  promise,
  new Promise((_, reject) => setTimeout(() => reject(new Error(`${label} 在 ${milliseconds}ms 内没有响应`)), milliseconds)),
])
const describeOverflow = async (page, viewportWidth) => {
  const elements = []
  for (const selector of ['view', 'button', 'picker', 'image', 'amount-hero', 'ledger-list', 'state-panel', 'navigation-bar']) {
    const matches = await withTimeout(page.$$(selector), `查询 ${selector}`, 3000)
    elements.push(...matches)
  }
  const overflows = []
  for (const element of elements) {
    try {
      const elementRect = await withTimeout(rect(element), '读取溢出元素尺寸', 1000)
      if (elementRect.left < 0 || elementRect.left + elementRect.width > viewportWidth) {
        const markup = await withTimeout(element.outerWxml(), '读取溢出元素结构', 1000)
        overflows.push(`${JSON.stringify(elementRect)} ${markup.slice(0, 180)}`)
      }
    } catch (_error) {
      // A detached conditional element can disappear while the page settles.
    }
  }
  return overflows
}
const navigateWithVerification = async (operation, route, label) => {
  try {
    return await withTimeout(operation, label)
  } catch (error) {
    const currentPage = await withTimeout(miniProgram.currentPage(), `${label} 后核对当前路由`, 3000)
    if (`/${currentPage.path}` === route) return currentPage
    throw error
  }
}

const emitOutcome = (outcome, details = []) => {
  for (const detail of details) if (detail) console.error(detail)
  console.log(`DEVTOOLS_LAYOUT_STATUS=${outcome.status}`)
  return outcome.exitCode
}

const runCliCommand = cliPath => {
  try {
    const output = execFileSync(cliPath, ['build-npm', '--project', projectPath], {
      encoding: 'utf8',
      stdio: ['inherit', 'pipe', 'pipe'],
    })
    if (output) process.stdout.write(output)
  } catch (error) {
    if (error?.stdout) process.stdout.write(String(error.stdout))
    if (error?.stderr) process.stderr.write(String(error.stderr))
    if (isOnlyServicePortDisabledCLIError(error)) throw new ServicePortDisabledCLIError(errorText(error))
    throw error
  }
}

const main = async () => {
  const routeValidationError = requestedRoute && !allRoutes.includes(requestedRoute)
    ? `LAYOUT_ROUTE is not a registered route: ${requestedRoute}`
    : null
  if (routeValidationError) {
    return emitOutcome(classifyDevToolsOutcome({
      required: requiredMode,
      routeValid: false,
      cliAvailable: false,
    }), [routeValidationError])
  }

  const cliPath = cliCandidates.find(candidate => fs.existsSync(candidate))
  if (!cliPath) {
    return emitOutcome(classifyDevToolsOutcome({
      required: requiredMode,
      routeValid: true,
      cliAvailable: false,
    }), ['WeChat DevTools CLI not found; deterministic navigation check already passed.'])
  }

  const routes = requiredMode || !requestedRoute ? allRoutes : [requestedRoute]
  const failures = []
  const runtimeExceptions = []
  const environmentDetails = []
  let servicePortDisabled = false
  let passedRoutes = 0
  let windowWidth = 0

  try {
    const automator = require('miniprogram-automator')
    runCliCommand(cliPath)

    console.log('Launching WeChat DevTools automation...')
    miniProgram = await automator.launch({ cliPath, projectPath })
    assert.ok(miniProgram, 'WeChat DevTools automation connection was not established')
    miniProgram.on('console', message => console.log(`[mini-program:${message.type ?? 'log'}] ${message.args?.join(' ') ?? message.text ?? ''}`))
    miniProgram.on('exception', exception => {
      const message = errorText(exception)
      runtimeExceptions.push(message)
      console.error(`[mini-program:exception] ${message}`)
    })
    console.log('WeChat DevTools automation connected.')
    await new Promise(resolve => setTimeout(resolve, 1000))
    console.log('Reading simulator metrics...')
    const systemInfo = await withTimeout(miniProgram.systemInfo(), '读取模拟器尺寸')
    console.log(`Simulator viewport: ${systemInfo.windowWidth}×${systemInfo.windowHeight}.`)
    const initialPage = await withTimeout(miniProgram.currentPage(), '读取初始页面')
    assert.ok(initialPage, '小程序启动后没有当前页面')
    console.log(`Initial route: /${initialPage.path}.`)
    windowWidth = Number(systemInfo.windowWidth)

    for (const route of routes) {
    try {
      console.log(`Checking ${route}...`)
      const currentPage = await withTimeout(miniProgram.currentPage(), `${route} 读取当前页面`)
      let page
      if (`/${currentPage.path}` === route) page = currentPage
      else if (appConfig.pages.includes(route.slice(1))) page = await navigateWithVerification(miniProgram.switchTab(route), route, `${route} switchTab`)
      else {
        page = currentPage.path.startsWith('flows/')
          ? await navigateWithVerification(miniProgram.redirectTo(route), route, `${route} redirectTo`)
          : await navigateWithVerification(miniProgram.navigateTo(route), route, `${route} navigateTo`)
      }
      await wait(800)
      const pageRoot = await withTimeout(page.$('.page'), `${route} 查询 .page`)
      assert.ok(pageRoot, `${route} 缺少 .page 根容器`)
      const pageSize = await withTimeout(page.size(), `${route} 读取页面尺寸`)
      if (Number(pageSize.width) > windowWidth) {
        const overflows = await describeOverflow(page, windowWidth)
        console.error(`${route} overflow elements:\n${overflows.join('\n')}`)
      }
      assert.ok(Number(pageSize.width) <= windowWidth, `${route} 页面宽度 ${pageSize.width}px 超过 ${windowWidth}px 视口`)
      const navigation = await page.$('navigation-bar')
      assert.ok(navigation, `${route} 缺少 navigation-bar`)
      const center = await navigation.$('.weui-navigation-bar__center')
      assert.ok(center, `${route} 导航缺少标题容器`)
      assertCentered(await rect(center), windowWidth, 2, `${route} 导航标题`)
      const back = await navigation.$('.weui-navigation-bar__back')
      if (back) assertMinTouchTarget(await rect(back), 44, `${route} 返回按钮`)

      if (route === '/pages/today/index') {
        const action = await navigation.$('.weui-navigation-bar__right-action') ?? await page.$('.nav-action')
        if (!action) console.error(`Navigation data: ${JSON.stringify(await navigation.data())}; markup: ${await navigation.outerWxml()}`)
        assert.ok(action, '首页导航缺少设置按钮')
        const actionRect = await rect(action)
        assertMinTouchTarget(actionRect, 44, '首页设置按钮')
        assert.ok(Math.abs(actionRect.width - 44) <= 1, `首页设置按钮宽度应为 44px，实际 ${actionRect.width}px`)
      }

      if (route === '/pages/transactions/index') {
        const addButton = await page.$('.add')
        const addRect = await rect(addButton)
        assertMinTouchTarget(addRect, 44, '流水新增按钮')
        assert.ok(Math.abs(addRect.width - 44) <= 1, `流水新增按钮宽度应为 44px，实际 ${addRect.width}px`)
        const chips = await page.$$('.chip')
        assertSameRow(await Promise.all(chips.map(rect)), 2, '流水视图切换')
      }

      if (route === '/flows/pages/capture/index') {
        const primaryActions = await page.$$('.capture-primary__action')
        const secondaryActions = await page.$$('.capture-secondary__action')
        assert.equal(primaryActions.length, 2, `采集主入口应有 2 个动作，实际 ${primaryActions.length} 个`)
        assert.equal(secondaryActions.length, 3, `采集次入口应有 3 个动作，实际 ${secondaryActions.length} 个`)
        assertSameRow(await Promise.all(primaryActions.map(rect)), 2, '采集主入口')
        const secondaryRects = await Promise.all(secondaryActions.map(rect))
        for (const secondaryRect of secondaryRects) assert.ok(secondaryRect.width >= windowWidth - 40, `采集次入口宽度 ${secondaryRect.width}px 未铺满内容区`)
        for (const [index, action] of [...primaryActions, ...secondaryActions].entries()) {
          const actionRect = await rect(action)
          assertInsideViewport(actionRect, windowWidth, `采集入口 ${index + 1}`)
          assertMinTouchTarget(actionRect, 44, `采集入口 ${index + 1}`)
        }
      }

      if (route === '/pages/assets/index') {
        const familyButton = await page.$('.family')
        const familyRect = await rect(familyButton)
        assertMinTouchTarget(familyRect, 44, '家底页家庭入口')
        assert.ok(Math.abs(familyRect.width - 44) <= 1, `家底页家庭入口宽度应为 44px，实际 ${familyRect.width}px`)
      }

      if (route === '/flows/pages/family/index') {
        const memberActions = await page.$$('.member-actions-trigger')
        const permissionRows = await page.$$('.permission-row')
        for (const [index, action] of memberActions.entries()) assertMinTouchTarget(await rect(action), 44, `成员操作 ${index + 1}`)
        for (const permissionRow of permissionRows) assert.ok((await rect(permissionRow)).width >= windowWidth - 40, '权限说明未铺满内容区')
        const danger = await page.$('.family-danger')
        const dangerAction = await page.$('.family-danger__action')
        if (danger && dangerAction) {
          const dangerRect = await rect(danger)
          const dangerActionRect = await rect(dangerAction)
          assertInsideViewport(dangerRect, windowWidth, '退出家庭账本危险区')
          assert.ok(dangerActionRect.width >= dangerRect.width * .9, '退出家庭账本操作未铺满危险区')
        }
      }

      if (route === '/flows/pages/settings/index') {
        const dangerZone = await page.$('.danger-zone')
        const deleteButton = await page.$('.danger-zone__action')
        if (dangerZone && deleteButton) {
          const zoneRect = await rect(dangerZone)
          const buttonRect = await rect(deleteButton)
          assertInsideViewport(zoneRect, windowWidth, '注销账户危险区')
          assertInsideViewport(buttonRect, windowWidth, '注销账户按钮')
          assertMinTouchTarget(buttonRect, 44, '注销账户按钮')
          assert.ok(buttonRect.left >= zoneRect.left && buttonRect.left + buttonRect.width <= zoneRect.left + zoneRect.width, '注销账户按钮未落在危险区内')
          assert.ok(buttonRect.width >= zoneRect.width * .9, '注销账户按钮未铺满危险区')
        }
      }

      if (route === '/pages/weekly/index') {
        assert.ok(!(await page.$('app-tab-bar')), '周刊仍渲染浮动 TabBar')
      }

      const lastContentSelectors = {
        '/pages/today/index': '.section',
        '/pages/transactions/index': '.surface',
        '/pages/weekly/index': '.report-links',
        '/pages/assets/index': '.section',
        '/flows/pages/family/index': '.family-danger',
        '/flows/pages/settings/index': '.danger-zone',
      }
      const lastSelector = lastContentSelectors[route]
      if (lastSelector) {
        await miniProgram.pageScrollTo(10000)
        await wait(200)
        const routeSystemInfo = await withTimeout(miniProgram.systemInfo(), `${route} 读取当前视口`)
        const candidates = await page.$$(lastSelector)
        if (candidates.length) {
          const lastContentRect = await rect(candidates[candidates.length - 1])
          const scrollTop = Number(await page.scrollTop())
          assertNoOverlap(
            { ...lastContentRect, top: lastContentRect.top - scrollTop },
            { left: 0, top: Number(routeSystemInfo.windowHeight), width: windowWidth, height: 0 },
            12,
            `${route} 最后内容块`,
          )
        }
      }

      if (process.env.LAYOUT_SCREENSHOT_DIR) {
        fs.mkdirSync(process.env.LAYOUT_SCREENSHOT_DIR, { recursive: true })
        const target = path.join(process.env.LAYOUT_SCREENSHOT_DIR, `${route.replace(/^\//, '').replaceAll('/', '-')}.png`)
        await withTimeout(miniProgram.screenshot({ path: target }), `${route} 验收截图`, 5000)
        console.log(`Captured ${target}.`)
      }
      passedRoutes += 1
    } catch (error) {
      const target = screenshotPath(route)
      let screenshotStatus = `截图 ${target}`
      try {
        await withTimeout(miniProgram.screenshot({ path: target }), `${route} 截图`, 3000)
      } catch (screenshotError) {
        screenshotStatus = `截图失败：${screenshotError instanceof Error ? screenshotError.message : String(screenshotError)}`
      }
      failures.push(`${route}: ${error instanceof Error ? error.message : String(error)}；${screenshotStatus}`)
    }
  }

  } catch (error) {
    if (error instanceof ServicePortDisabledCLIError && passedRoutes === 0) {
      servicePortDisabled = true
      environmentDetails.push(error.message)
    } else {
      failures.push(errorText(error))
    }
  } finally {
    if (miniProgram) {
      try {
        await withTimeout(miniProgram.close(), '关闭 WeChat DevTools 自动化', 5000)
      } catch (error) {
        failures.push(`关闭 WeChat DevTools 自动化失败: ${errorText(error)}`)
      }
    }
  }

  const outcome = classifyDevToolsOutcome({
    required: requiredMode,
    routeValid: true,
    cliAvailable: true,
    servicePortDisabled,
    totalRoutes: routes.length,
    passedRoutes,
    failures,
    runtimeExceptions,
  })
  if (outcome.status === DEVTOOLS_LAYOUT_STATUS.PASS) {
    console.log(`WeChat DevTools layout passed: ${routes.length} routes fit ${windowWidth}px viewport.`)
  }
  return emitOutcome(outcome, [...environmentDetails, ...failures])
}

main().then(exitCode => {
  process.exitCode = exitCode
}).catch(error => {
  console.error(errorText(error))
  console.log(`DEVTOOLS_LAYOUT_STATUS=${DEVTOOLS_LAYOUT_STATUS.FAIL}`)
  process.exitCode = 1
})
