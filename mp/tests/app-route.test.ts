import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.resetModules()
  delete (globalThis as { App?: unknown }).App
  delete (globalThis as { wx?: unknown }).wx
})

type RouteApp = Record<string, any>

async function captureRouteApp(): Promise<{ definition: RouteApp; reLaunch: ReturnType<typeof vi.fn> }> {
  let definition: RouteApp | undefined
  const reLaunch = vi.fn()
  Object.assign(globalThis, { App: (value: RouteApp) => { definition = value }, wx: { reLaunch } })
  await import('../miniprogram/app')
  return { definition: definition!, reLaunch }
}

function makeApp(overrides: Record<string, any> = {}): RouteApp {
  return {
    globalData: { authLoginInFlight: false, authRedirecting: false, pendingInviteToken: undefined },
    redirectToLogin: vi.fn(),
    ...overrides,
  }
}

describe('启动路由协调', () => {
  it('游客不再强制跳登录，落到首页', async () => {
    const { definition, reLaunch } = await captureRouteApp()
    const app = makeApp({ globalData: { store: { ready: true, requiresLogin: true, requiresPrivacyConsent: false, requiresOnboarding: false }, authLoginInFlight: false } })
    definition.routeFromStore.call(app, '/pages/today/index')
    expect(app.redirectToLogin).not.toHaveBeenCalled()
    expect(reLaunch).toHaveBeenCalledWith({ url: '/pages/today/index' })
  })

  it('隐私重签仍强制跳登录', async () => {
    const { definition, reLaunch } = await captureRouteApp()
    const app = makeApp({ globalData: { store: { ready: true, requiresLogin: false, requiresPrivacyConsent: true, requiresOnboarding: false }, authLoginInFlight: false } })
    definition.routeFromStore.call(app, '/pages/today/index')
    expect(app.redirectToLogin).toHaveBeenCalledTimes(1)
    expect(reLaunch).not.toHaveBeenCalledWith({ url: '/pages/today/index' })
  })

  it('携带邀请 token 且未登录时先登录', async () => {
    const { definition, reLaunch } = await captureRouteApp()
    const app = makeApp({ globalData: { store: { ready: true, requiresLogin: true, requiresPrivacyConsent: false, requiresOnboarding: false }, authLoginInFlight: false, pendingInviteToken: 'tok' } })
    definition.routeFromStore.call(app, '/pages/today/index')
    expect(app.redirectToLogin).toHaveBeenCalledTimes(1)
    expect(reLaunch).not.toHaveBeenCalled()
  })
})
