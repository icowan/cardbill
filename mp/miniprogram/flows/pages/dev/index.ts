import { getConfiguredApiBaseURL, getEnvironment, saveApiBaseURL } from '../../../core/runtime'

const app = getApp<IAppOption>()

Page({
  data: { apiBaseURL: '', status: '', error: '', saving: false, environment: '' },
  onLoad() {
    const environment = getEnvironment()
    if (environment === 'release') {
      wx.showModal({ title: '不可访问', content: '正式环境的服务地址由发布配置管理。', showCancel: false, complete: () => wx.navigateBack() })
      return
    }
    this.setData({ environment, apiBaseURL: getConfiguredApiBaseURL(environment) })
  },
  inputApiBaseURL(event: WechatMiniprogram.Input) { this.setData({ apiBaseURL: event.detail.value, error: '', status: '' }) },
  async saveAndConnect() {
    if (this.data.saving || getEnvironment() === 'release') return
    this.setData({ saving: true, error: '', status: '' })
    try {
      const apiBaseURL = saveApiBaseURL(this.data.apiBaseURL)
      await app.initializeRuntime(apiBaseURL)
      const store = app.globalData.store
      this.setData({ saving: false, apiBaseURL, status: store?.requiresLogin ? '服务地址已保存。请继续微信登录。' : store?.error || '服务地址已连接。' })
    } catch (error) {
      this.setData({ saving: false, error: error instanceof Error ? error.message : '服务地址连接失败' })
    }
  },
  beginLogin() { wx.navigateTo({ url: '/auth/pages/login/index' }) },
  goHome() { wx.switchTab({ url: '/pages/today/index' }) },
})
