import { createFinanceGateway } from './core/runtime'
import { AppStore } from './stores/app'

App<IAppOption>({
  globalData: {},
  onLaunch(options: WechatMiniprogram.App.LaunchShowOption) {
    const token = String(options?.query?.token || options?.query?.invite || '').trim()
    if (token) this.globalData.pendingInviteToken = token
    this.globalData.runtimeReady = this.initializeRuntime()
  },
  async initializeRuntime(apiBaseURL = '') {
    try {
      const gateway = createFinanceGateway(undefined, apiBaseURL)
      const store = new AppStore(gateway)
      this.globalData.gateway = gateway
      this.globalData.store = store
      gateway.setAuthExpiredHandler(() => { this.redirectToLogin() })
      this.globalData.bootstrapError = undefined
      await store.bootstrap()
      this.routeFromStore()
    } catch (error) {
      const message = error instanceof Error ? error.message : '前端运行时初始化失败'
      this.globalData.bootstrapError = message
      throw error
    }
  },
  routeFromStore(returnTo = '/pages/today/index') {
    const store = this.globalData.store
    if (!store?.ready) return
    if (this.globalData.authLoginInFlight) return
    const inviteToken = this.globalData.pendingInviteToken
    if (inviteToken) {
      if (store.requiresLogin || store.requiresPrivacyConsent) { this.redirectToLogin(); return }
      this.globalData.pendingInviteToken = undefined
      wx.reLaunch({ url: `/flows/pages/family/index?token=${encodeURIComponent(inviteToken)}` })
      return
    }
    if (store.requiresPrivacyConsent) {
      this.redirectToLogin()
      return
    }
    if (store.requiresOnboarding) {
      wx.reLaunch({ url: '/flows/pages/onboarding/index' })
      return
    }
    if (returnTo) wx.reLaunch({ url: returnTo })
  },
  redirectToLogin() {
    if (this.globalData.authRedirecting) return
    this.globalData.authRedirecting = true
    const inviteToken = this.globalData.pendingInviteToken
    const returnTo = inviteToken ? `/flows/pages/family/index?token=${encodeURIComponent(inviteToken)}` : ''
    wx.reLaunch({ url: returnTo ? `/auth/pages/login/index?returnTo=${encodeURIComponent(returnTo)}` : '/auth/pages/login/index', complete: () => { this.globalData.authRedirecting = false } })
  },
})
