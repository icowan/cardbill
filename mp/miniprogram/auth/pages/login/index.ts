import { navigationLayout } from '../../../utils/navigation'

const app = getApp<IAppOption>()

const DEFAULT_POLICY_VERSION = '2026-08-04'

function requestWechatLoginCode(): Promise<string> {
  return new Promise((resolve, reject) => {
    wx.login({
      success: result => {
        if (result.code) {
          resolve(result.code)
          return
        }
        reject(new Error('微信没有返回登录 code'))
      },
      fail: error => reject(new Error(error.errMsg || '微信登录未完成')),
    })
  })
}

Page({
  data: { navHeight: 92, renewConsent: false, loading: false, error: '', displayName: '', policyVersion: DEFAULT_POLICY_VERSION, privacyNeedsAuthorization: true, privacyAgreed: false, appConsent: false, returnTo: '' },
  onLoad(options: Record<string, string | undefined>) {
    this.setData({ navHeight: navigationLayout().height })
    const session = app.globalData.store?.session
    this.setData({ renewConsent: Boolean(session?.privacyConsentRequired), returnTo: options.returnTo || '', policyVersion: session?.privacyPolicyVersion || DEFAULT_POLICY_VERSION, privacyNeedsAuthorization: session?.privacyConsentRequired ?? true })
    if (typeof wx.getPrivacySetting === 'function') wx.getPrivacySetting({ success: result => { this.setData({ privacyNeedsAuthorization: result.needAuthorization }) } })
  },
  browse() { wx.switchTab({ url: '/pages/today/index' }) },
  onPrivacyAuthorized() { this.setData({ privacyAgreed: true }); if (this.data.appConsent) void this.startLogin() },
  onConsentChange(event: WechatMiniprogram.CheckboxGroupChange) { this.setData({ appConsent: event.detail.value.includes('agree') }) },
  onDisplayNameInput(event: WechatMiniprogram.Input) { this.setData({ displayName: event.detail.value }) },
  openPrivacy() { wx.navigateTo({ url: '/flows/pages/privacy-policy/index' }) },
  login() {
    if (this.data.privacyNeedsAuthorization && !this.data.privacyAgreed) { wx.showToast({ title: '请先完成微信隐私授权', icon: 'none' }); return }
    if (!this.data.appConsent) { wx.showToast({ title: '请先同意明账隐私政策', icon: 'none' }); return }
    void this.startLogin()
  },
  async startLogin() {
    if (this.data.loading) return
    this.setData({ loading: true, error: '' })
    app.globalData.authLoginInFlight = true
    let navigated = false
    try {
      const gateway = app.globalData.gateway
      const store = app.globalData.store
      if (!gateway || !store) { this.setData({ error: '运行时尚未就绪' }); return }
      if (store.session && store.requiresPrivacyConsent && !store.requiresLogin) {
        const consent = await gateway.profile.updatePrivacyConsent({ accepted: true, policyVersion: this.data.policyVersion })
        if (!consent.ok) { this.setData({ error: consent.message }); return }
        await store.bootstrap()
        app.globalData.authLoginInFlight = false
        app.routeFromStore(this.data.returnTo || '/pages/today/index')
        navigated = true
        return
      }
      const code = await requestWechatLoginCode()
      const login = await gateway.session.loginWithWechatCode(code, this.data.displayName.trim() || '明账用户', { accepted: true, policyVersion: this.data.policyVersion })
      if (!login.ok) { this.setData({ error: login.message }); return }
      await store.bootstrap()
      app.globalData.authLoginInFlight = false
      app.routeFromStore(this.data.returnTo || '/pages/today/index')
      navigated = true
    } catch (error) {
      this.setData({ error: error instanceof Error ? error.message : '微信登录未完成，请重试' })
    } finally {
      app.globalData.authLoginInFlight = false
      if (!navigated) this.setData({ loading: false })
    }
  },
})
