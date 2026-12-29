import fs from 'node:fs'
import path from 'node:path'

const root = path.resolve('miniprogram')
const appConfig = JSON.parse(fs.readFileSync(path.join(root, 'app.json'), 'utf8'))
const rootPages = appConfig.pages
const subPages = appConfig.subpackages.flatMap(group => group.pages.map(page => `${group.root}/${page}`))
const allPages = [...rootPages, ...subPages]
const failures = []

if (rootPages.join('|') !== ['pages/today/index', 'pages/transactions/index', 'pages/weekly/index', 'pages/assets/index'].join('|')) failures.push('四个主入口的顺序或名称不正确')

const expectedTabs = [
  ['pages/today/index', '今天'],
  ['pages/transactions/index', '每一笔'],
  ['pages/weekly/index', '周刊'],
  ['pages/assets/index', '家底'],
]
if (!appConfig.tabBar) failures.push('缺少微信原生 TabBar 配置')
else {
  const tabs = appConfig.tabBar.list ?? []
  if (tabs.length !== expectedTabs.length) failures.push(`原生 TabBar 应有 4 项，实际 ${tabs.length} 项`)
  expectedTabs.forEach(([pagePath, text], index) => {
    const tab = tabs[index]
    if (!tab || tab.pagePath !== pagePath || tab.text !== text) failures.push(`原生 TabBar 第 ${index + 1} 项配置不正确`)
    for (const key of ['iconPath', 'selectedIconPath']) {
      if (!tab?.[key]) failures.push(`原生 TabBar 第 ${index + 1} 项缺少 ${key}`)
      else if (!fs.existsSync(path.join(root, tab[key]))) failures.push(`TabBar 图标不存在：${tab[key]}`)
    }
  })
}

for (const page of allPages) {
  for (const extension of ['ts', 'wxml', 'json', 'less']) {
    const file = path.join(root, `${page}.${extension}`)
    if (!fs.existsSync(file)) failures.push(`缺少页面文件：${file}`)
  }
}

const sourceFiles = []
const visit = directory => {
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const target = path.join(directory, entry.name)
    if (entry.isDirectory()) visit(target)
    else if (/\.(ts|wxml|json|less)$/.test(entry.name)) sourceFiles.push(target)
  }
}
visit(root)
for (const file of sourceFiles.filter(file => file.endsWith('.wxml'))) {
  const template = fs.readFileSync(file,'utf8')
  for (const [, name] of template.matchAll(/<mz-icon\b[^>]*?\bname="([a-z0-9-]+)"/g)) {
    if (!fs.existsSync(path.join(root,'assets/symbols',name + '.png'))) failures.push('缺少图标 '+name)
  }
}
const source = sourceFiles.map(file => fs.readFileSync(file, 'utf8')).join('\n')
const httpGatewayFile = path.join(root, 'core/http-gateway.ts')
const runtimeFile = path.join(root, 'core/runtime.ts')
const httpGatewaySource = fs.readFileSync(httpGatewayFile, 'utf8')
const runtimeSource = fs.readFileSync(runtimeFile, 'utf8')
const nonTransportSource = sourceFiles
  .filter(file => file !== httpGatewayFile)
  .map(file => fs.readFileSync(file, 'utf8'))
  .join('\n')
const wxRequest = /wx\s*\.\s*request\b/
if (wxRequest.test(nonTransportSource)) failures.push('页面或非 HTTP Gateway 模块中出现 wx.request')
if (!wxRequest.test(httpGatewaySource)) failures.push('真实 HTTP Gateway 未发起 wx.request')
if (httpGatewaySource.includes("'PATCH'")) failures.push('小程序更新接口不能依赖 PATCH')
if (/wx\s*\.\s*requestPayment\s*\(/.test(source)) failures.push('前端调用了真实支付 API')
if (/Math\.random\s*\(/.test(source)) failures.push('Mock 使用了随机结果')
if (/MockFinanceGateway|MockDatabase/.test(runtimeSource)) failures.push('运行时仍会实例化 Mock 数据源')
if (!runtimeSource.includes('new HttpFinanceGateway')) failures.push('运行时未使用真实 HTTP Gateway')
if (!/environment\s*(?:===|!==)\s*['"]release/.test(runtimeSource)) failures.push('缺少 release 失败关闭保护')
if (appConfig.usingComponents?.['app-tab-bar']) failures.push('仍注册了浮动 app-tab-bar 组件')
if (/<app-tab-bar\b/.test(source)) failures.push('根页面仍渲染浮动 app-tab-bar')
if (/wx\s*\.\s*reLaunch\s*\(\s*\{\s*url:\s*['"]\/pages\/(today|transactions|weekly|assets)\/index/.test(source)) failures.push('子页面返回主入口仍使用 wx.reLaunch')

const todayMarkup = fs.readFileSync(path.join(root, 'pages/today/index.wxml'), 'utf8')
if (!todayMarkup.includes('action-icon="settings"') || !todayMarkup.includes('bind:rightaction="openSettings"')) failures.push('缺少首页导航设置入口')
const transactionMarkup = fs.readFileSync(path.join(root, 'pages/transactions/index.wxml'), 'utf8')
if (!transactionMarkup.includes('class="tabs"') || !transactionMarkup.includes('bindtap="switchView"')) failures.push('缺少流水分段导航')
if (!transactionMarkup.includes('bindtap="openCapture"')) failures.push('缺少新增流水操作')
const captureMarkup = fs.readFileSync(path.join(root, 'flows/pages/capture/index.wxml'), 'utf8')
if (!/class=["']capture-primary/.test(captureMarkup) || !/class=["']capture-secondary/.test(captureMarkup)) failures.push('采集入口缺少主次分层')
const familyMarkup = fs.readFileSync(path.join(root, 'flows/pages/family/index.wxml'), 'utf8')
if (/member__actions/.test(familyMarkup) || !/member-actions-trigger/.test(familyMarkup)) failures.push('家庭成员操作仍使用错位的多按钮布局')
if (!/permission-list/.test(familyMarkup) || !/family-danger/.test(familyMarkup)) failures.push('家庭页缺少权限列表或危险操作区')
const settingsMarkup = fs.readFileSync(path.join(root, 'flows/pages/settings/index.wxml'), 'utf8')
if (!/danger-zone/.test(settingsMarkup)) failures.push('设置页注销操作未放入危险区')
const assetsMarkup = fs.readFileSync(path.join(root, 'pages/assets/index.wxml'), 'utf8')
if (!assetsMarkup.includes('action-icon="users"') || !assetsMarkup.includes('bind:rightaction="openFamily"')) failures.push('家底页缺少家庭成员入口')
const loginMarkup = fs.readFileSync(path.join(root, 'auth/pages/login/index.wxml'), 'utf8')
const loginStyles = fs.readFileSync(path.join(root, 'auth/pages/login/index.less'), 'utf8')
const loginSource = fs.readFileSync(path.join(root, 'auth/pages/login/index.ts'), 'utf8')
const primaryButtonStyle = loginStyles.match(/\.primary-button\s*\{[^}]*\}/s)?.[0] ?? ''
if ((loginMarkup.match(/disabled="\{\{loading \|\| !appConsent\}\}"/g) ?? []).length !== 2) failures.push('登录页协议未勾选时缺少一致的按钮禁用态')
if (!loginSource.includes('function requestWechatLoginCode()')) failures.push('微信登录未封装为可等待的 Promise')
if (!loginSource.includes('try {') || !loginSource.includes('finally {') || !loginSource.includes('if (!navigated) this.setData({ loading: false })')) failures.push('登录异常路径或导航后的 loading 收敛缺少保护')
if (!loginSource.includes("app.routeFromStore(this.data.returnTo || '/pages/today/index')")) failures.push('登录成功且没有 returnTo 时未回到今天页')
if (!loginSource.includes('app.globalData.authLoginInFlight = true') || !loginSource.includes('app.globalData.authLoginInFlight = false')) failures.push('登录期间缺少启动路由竞态保护')
if (!fs.readFileSync(path.join(root, '..', 'miniprogram', 'app.ts'), 'utf8').includes('authLoginInFlight')) failures.push('启动路由未尊重登录进行中的竞态保护')
if (!/\bwidth:\s*100%/.test(primaryButtonStyle)) failures.push('登录按钮未铺满表单内容区')
if (!/\bdisplay:\s*flex/.test(primaryButtonStyle) || !/\balign-items:\s*center/.test(primaryButtonStyle) || !/\bjustify-content:\s*center/.test(primaryButtonStyle)) failures.push('登录按钮文字缺少水平或垂直居中约束')
if (!/\.field-input\s*\{[^}]*\bwidth:\s*100%/s.test(loginStyles)) failures.push('登录名称输入框未铺满表单内容区')
if (!/\.consent-copy\s*\{[^}]*\bflex:\s*1[^}]*\bmin-width:\s*0/s.test(loginStyles)) failures.push('隐私协议文案缺少窄屏换行约束')
if (!loginMarkup.includes('back="{{true}}"')) failures.push('登录页未提供返回浏览入口')
if (!loginMarkup.includes('openPrivacy')) failures.push('登录页隐私政策文案缺少可点击跳转')
if (!fs.readFileSync(path.join(root, 'auth/pages/login/index.ts'), 'utf8').includes("openPrivacy() { wx.navigateTo({ url: '/flows/pages/privacy-policy/index' }) }")) failures.push('登录页未绑定隐私政策全文页跳转')

const privacyPolicyMarkup = fs.readFileSync(path.join(root, 'flows/pages/privacy-policy/index.wxml'), 'utf8')
const privacyPolicySource = fs.readFileSync(path.join(root, 'flows/pages/privacy-policy/index.ts'), 'utf8')
if (!/隐私政策/.test(privacyPolicyMarkup) || !/我们收集的信息/.test(privacyPolicySource)) failures.push('隐私政策全文页缺少政策内容')

if (!todayMarkup.includes('needsLogin')) failures.push('首页缺少游客态渲染')
for (const page of ['transactions', 'weekly', 'assets']) {
  const tabSource = fs.readFileSync(path.join(root, `pages/${page}/index.ts`), 'utf8')
  const tabMarkup = fs.readFileSync(path.join(root, `pages/${page}/index.wxml`), 'utf8')
  if (!tabSource.includes('requiresLogin') || !tabSource.includes('needsLogin')) failures.push(`${page} 页缺少游客态判定`)
  if (!tabMarkup.includes('needsLogin') || !tabMarkup.includes('gotoLogin')) failures.push(`${page} 页缺少游客态渲染`)
}

const registered = new Set(allPages.map(page => `/${page}`))
const routeMatches = [...source.matchAll(/['"](\/[^'"]+\/index)(?:\?[^'"]*)?['"]/g)].map(match => match[1])
for (const route of routeMatches) if (!registered.has(route) && !route.startsWith('/pages/') && !route.startsWith('/components/')) failures.push(`未注册路由：${route}`)

if (failures.length) {
  console.error(failures.join('\n'))
  process.exit(1)
}

console.log(`E2E static check passed: ${allPages.length} pages use the real HTTP Gateway; no page-level network or payment calls.`)
