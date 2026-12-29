import type { Capabilities, PrivacyPreferences } from '../../../core/types'

const app = getApp<IAppOption>()

Page({
  data: {
    loading: true,
    unavailable: false,
    error: '',
    capabilities: null as Capabilities | null,
    preferences: null as PrivacyPreferences | null,
    retentionOptions: ['识别完成后删除原图', '保留 30 天'],
    retentionValues: ['delete_after_processing', 'keep_30_days'] as PrivacyPreferences['originalImageRetention'][],
    retentionIndex: 0,
    saving: false,
  },
  onLoad() { void this.load() },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const capabilities = app.globalData.store?.capabilities
    const capabilityResult = capabilities ? { ok: true as const, data: capabilities } : await gateway.capabilities.get()
    if (!capabilityResult.ok) { this.setData({ loading: false, error: capabilityResult.message }); return }
    if (!capabilityResult.data.privacy) { this.setData({ loading: false, unavailable: true }); return }
    const result = await gateway.privacyPreferences.get()
    if (!result.ok) { this.setData({ loading: false, capabilities: capabilityResult.data, error: result.message }); return }
    this.setData({ loading: false, capabilities: capabilityResult.data, preferences: result.data, retentionIndex: result.data.originalImageRetention === 'keep_30_days' ? 1 : 0 })
  },
  async changeRetention(event: WechatMiniprogram.PickerChange) {
    const value = this.data.retentionValues[Number(event.detail.value)]
    await this.save({ originalImageRetention: value }, Number(event.detail.value))
  },
  async toggleAnalytics(event: WechatMiniprogram.SwitchChange) { await this.save({ analyticsConsent: event.detail.value }, this.data.retentionIndex) },
  async save(patch: Partial<PrivacyPreferences>, retentionIndex: number) {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.preferences || this.data.saving) return
    this.setData({ saving: true, error: '' })
    const result = await gateway.privacyPreferences.update(patch)
    this.setData({ saving: false })
    if (!result.ok) { this.setData({ error: result.message, preferences: this.data.preferences }); return }
    this.setData({ preferences: result.data, retentionIndex })
  },
  retry() { this.setData({ loading: true, error: '' }); void this.load() },
})
