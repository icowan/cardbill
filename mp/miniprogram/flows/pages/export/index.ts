import type { Book, DataExportScope, DataExportTask } from '../../../core/types'

const app = getApp<IAppOption>()

function statusText(status: DataExportTask['status']): string {
  return status === 'preparing' ? '准备中' : status === 'ready' ? '可以下载' : status === 'failed' ? '生成失败' : '已过期'
}

Page({
  data: {
    loading: true,
    unavailable: false,
    error: '',
    canSwitchToProfile: false,
    scope: 'profile' as DataExportScope,
    currentBook: null as Book | null,
    isBookOwner: false,
    task: null as DataExportTask | null,
    statusText: '',
    creating: false,
    polling: false,
    downloadState: 'idle' as 'idle' | 'token' | 'downloading' | 'saved',
  },
  onLoad() { void this.load() },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    const capabilities = app.globalData.store?.capabilities
    const capabilityResult = capabilities ? { ok: true as const, data: capabilities } : await gateway.capabilities.get()
    if (!capabilityResult.ok || !capabilityResult.data.dataExport) { this.setData({ loading: false, unavailable: true }); return }
    const currentBook = app.globalData.store?.currentBook ?? null
    this.setData({ loading: false, currentBook, isBookOwner: currentBook?.role === 'owner' })
  },
  chooseScope(event: WechatMiniprogram.BaseEvent) {
    const scope = String(event.currentTarget.dataset.scope || 'profile') as DataExportScope
    if (scope === 'book' && !this.data.isBookOwner) { this.setData({ error: '完整账本导出仅账本所有者可用，请切换为个人资料导出。', canSwitchToProfile: true }); return }
    this.setData({ scope, error: '', canSwitchToProfile: false })
  },
  switchToProfile() { this.setData({ scope: 'profile', error: '', canSwitchToProfile: false }) },
  async createExport() {
    const gateway = app.globalData.gateway
    if (!gateway || this.data.creating || this.data.polling) return
    if (this.data.scope === 'book' && (!this.data.currentBook || !this.data.isBookOwner)) { this.setData({ error: '完整账本导出仅账本所有者可用，请切换为个人资料导出。', canSwitchToProfile: true }); return }
    this.setData({ creating: true, error: '', canSwitchToProfile: false, task: null, downloadState: 'idle' })
    const result = await gateway.dataExport.create({ scope: this.data.scope, ...(this.data.scope === 'book' && this.data.currentBook ? { bookId: this.data.currentBook.id } : {}) })
    this.setData({ creating: false })
    if (!result.ok) { this.setData({ error: result.message, canSwitchToProfile: result.code === 'forbidden' && this.data.scope === 'book' }); return }
    const task: DataExportTask = { exportId: result.data.exportId, scope: this.data.scope, status: result.data.status, expiresAt: result.data.expiresAt }
    this.setData({ task, statusText: statusText(task.status), polling: task.status === 'preparing' })
    if (task.status === 'preparing') void this.poll(task.exportId)
  },
  async poll(exportId: string) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const result = await gateway.dataExport.get(exportId)
    if (!result.ok) { this.setData({ polling: false, error: result.message }); return }
    this.setData({ task: result.data, statusText: statusText(result.data.status) })
    if (result.data.status === 'preparing') { setTimeout(() => { if (this.data.polling) void this.poll(exportId) }, 1500); return }
    this.setData({ polling: false })
    if (result.data.status === 'failed') this.setData({ error: result.data.failureMessage || '导出生成失败，请稍后重试' })
    if (result.data.status === 'expired') this.setData({ error: '导出已过期，请重新创建导出任务' })
  },
  async download() {
    const gateway = app.globalData.gateway
    const task = this.data.task
    if (!gateway || !task || task.status !== 'ready' || this.data.downloadState === 'token' || this.data.downloadState === 'downloading') return
    this.setData({ downloadState: 'token', error: '' })
    const tokenResult = await gateway.dataExport.requestDownloadToken(task.exportId)
    if (!tokenResult.ok) { this.setData({ downloadState: 'idle', error: tokenResult.code === 'forbidden' && task.scope === 'book' ? '完整账本导出仅账本所有者可下载，请切换为个人资料导出。' : tokenResult.message, canSwitchToProfile: tokenResult.code === 'forbidden' && task.scope === 'book' }); return }
    this.setData({ downloadState: 'downloading' })
    const result = await gateway.dataExport.download(task.exportId, tokenResult.data.token)
    if (!result.ok) { this.setData({ downloadState: 'idle', error: result.code === 'forbidden' && task.scope === 'book' ? '完整账本导出仅账本所有者可下载，请切换为个人资料导出。' : result.message, canSwitchToProfile: result.code === 'forbidden' && task.scope === 'book' }); return }
    wx.saveFile({ tempFilePath: result.data.tempFilePath, success: saved => { this.setData({ downloadState: 'saved' }); wx.showModal({ title: '导出已保存', content: `文件已保存到微信本地文件：${saved.savedFilePath}`, showCancel: false, confirmText: '知道了' }) }, fail: error => { this.setData({ downloadState: 'idle', error: error.errMsg || '文件保存失败，请重新下载' }) } })
  },
  retry() { this.setData({ error: '' }); void this.createExport() },
})
