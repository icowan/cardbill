import type { Capabilities, NotificationPreferences, NotificationTemplateState } from '../../../core/types'
import { getEnvironment } from '../../../core/runtime'

const app = getApp<IAppOption>()

Page({
  data: {
    bookName: '',
    readOnly: false,
    updating: false,
    capabilityError: '',
    notificationLoading: true,
    notificationError: '',
    notificationPreferences: null as NotificationPreferences | null,
    oneTimeTemplates: [] as NotificationTemplateState[],
    longTermTemplates: [] as NotificationTemplateState[],
    capabilities: null as Capabilities | null,
    canOpenDev: false,
    authorizing: false,
  },
  onLoad() { this.setData({ canOpenDev: getEnvironment() !== 'release' }); void this.load() },
  onShow() { this.setData({ bookName: app.globalData.store?.currentBook?.name || '', readOnly: app.globalData.store?.currentBook?.role === 'viewer' }) },
  setNotificationPreferences(preferences: NotificationPreferences) {
    const templates = Object.values(preferences.templates)
    this.setData({ notificationPreferences: preferences, oneTimeTemplates: templates.filter(template => template.mode === 'one_time'), longTermTemplates: templates.filter(template => template.mode === 'long_term') })
  },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) {
      this.setData({ notificationLoading: false, notificationError: app.globalData.bootstrapError || '服务未就绪' })
      return
    }
    this.setData({ notificationLoading: true, capabilityError: '' })
    const [notification, capabilitiesResult] = await Promise.all([gateway.notificationPreferences.get(), gateway.capabilities.get()])
    this.setData({ capabilities: capabilitiesResult.ok ? capabilitiesResult.data : null, capabilityError: capabilitiesResult.ok ? '' : capabilitiesResult.message })
    this.setData({ notificationLoading: false, notificationError: notification.ok ? '' : notification.message })
    if (notification.ok) this.setNotificationPreferences(notification.data)
  },
  async retryNotifications() {
    const gateway = app.globalData.gateway
    if (!gateway) {
      this.setData({ notificationLoading: false, notificationError: app.globalData.bootstrapError || '服务未就绪' })
      return
    }
    this.setData({ notificationLoading: true, notificationError: '' })
    const result = await gateway.notificationPreferences.get()
    this.setData(result.ok ? { notificationLoading: false, notificationError: '' } : { notificationLoading: false, notificationError: result.message })
    if (result.ok) this.setNotificationPreferences(result.data)
  },
  async toggle(event: WechatMiniprogram.SwitchChange) {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.notificationPreferences || this.data.updating || this.data.authorizing) return
    const key = event.currentTarget.dataset.key as 'weeklyReportReminder' | 'cardDueReminder'
    this.setData({ updating: true })
    const result = await gateway.notificationPreferences.update({ [key]: event.detail.value })
    this.setData({ updating: false })
    this.setNotificationPreferences(result.ok ? result.data : this.data.notificationPreferences)
    if (!result.ok) wx.showToast({ title: result.message, icon: 'none' })
  },
  async authorizeNotifications(event: WechatMiniprogram.BaseEvent) {
    const gateway = app.globalData.gateway
    const preferences = this.data.notificationPreferences
    if (!gateway || !preferences || this.data.authorizing) return
    const mode = String(event.currentTarget.dataset.mode || 'one_time') as 'one_time' | 'long_term'
    const templates = Object.values(preferences.templates).filter(template => template.mode === mode)
    const templateIds = templates.map(template => template.templateId).filter(Boolean)
    if (!templateIds.length) { wx.showToast({ title: '提醒模板尚未配置', icon: 'none' }); return }
    this.setData({ authorizing: true })
    wx.requestSubscribeMessage({
      tmplIds: templateIds,
      success: async result => {
        const decisions: Record<string, string> = {}
        const response = result as unknown as Record<string, string>
        templates.forEach(template => { if (response[template.templateId]) decisions[template.templateId] = response[template.templateId] })
        const byCode: Record<string, string> = {}
        Object.entries(preferences.templates).forEach(([code, template]) => { if (template.mode === mode && decisions[template.templateId]) byCode[code] = decisions[template.templateId] })
        const saved = await gateway.notificationPreferences.authorize(byCode)
        this.setData(saved.ok ? { authorizing: false, notificationError: '' } : { authorizing: false, notificationError: saved.message })
        if (saved.ok) this.setNotificationPreferences(saved.data)
        if (!saved.ok) wx.showToast({ title: saved.message, icon: 'none' })
      },
      fail: error => { this.setData({ authorizing: false, notificationError: error.errMsg || '微信提醒授权未完成' }) },
    })
  },
  open(event: WechatMiniprogram.BaseEvent) { const route = event.currentTarget.dataset.route as string; if (route) wx.navigateTo({ url: route }) },
  deleteAccount() { wx.showModal({ title: '注销账户', content: '当前服务端尚未开放账户注销接口，因此不会删除任何数据。', confirmText: '我已了解', confirmColor: '#c33d36' }) },
})
