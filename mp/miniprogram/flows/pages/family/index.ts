import type { Invitation, Member } from '../../../core/types'

const app = getApp<IAppOption>()
const roleLabels: Record<Member['role'], string> = { owner: '所有者', editor: '编辑者', viewer: '查看者' }
const statusLabels: Record<Member['status'], string> = { active: '已加入', invited: '待加入', expired: '已失效' }

Page({
  data: {
    loading: true,
    error: '',
    members: [] as Array<Member & { initial: string; roleLabel: string; statusLabel: string }>,
    invitation: null as Invitation | null,
    status: '',
    canLeave: false,
    inviteToken: '',
    invitePreview: null as { bookId: string; bookName: string; role: Member['role']; expiresAt: string } | null,
    accepting: false,
  },
  onLoad(options: Record<string, string>) { this.setData({ inviteToken: options.token || options.invite || '' }); if (options.token || options.invite) void this.previewInvite(options.token || options.invite) },
  onShow() { if (!this.data.inviteToken) void this.load() },
  async previewInvite(token: string) {
    const gateway = app.globalData.gateway
    if (!gateway || !token) return
    const result = await gateway.invitations.preview(token)
    this.setData(result.ok ? { invitePreview: result.data } : { error: result.message })
  },
  async load() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const bookId = app.globalData.store?.currentBookId
    if (!bookId) { this.setData({ loading: false, error: '请先选择账本' }); return }
    const result = await gateway.members.list(bookId)
    const currentAccountId = app.globalData.store?.session?.accountId
    this.setData(result.ok ? {
      loading: false,
      members: result.data.map(item => ({ ...item, initial: item.name.slice(0, 1), roleLabel: roleLabels[item.role], statusLabel: statusLabels[item.status] })),
      canLeave: Boolean(currentAccountId && result.data.some(item => item.accountId === currentAccountId ? item.role !== 'owner' : false)),
    } : { loading: false, error: result.message })
  },
  async invite() {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const bookId = app.globalData.store?.currentBookId
    if (!bookId) { this.setData({ error: '请先选择账本' }); return }
    const result = await gateway.invitations.create(bookId)
    this.setData(result.ok ? { invitation: result.data, status: '邀请已生成，7 天内有效' } : { error: result.message })
  },
  copyInvite() {
    const token = this.data.invitation?.token || this.data.invitation?.code
    if (!token) return
    wx.setClipboardData({ data: token, success: () => wx.showToast({ title: '邀请令牌已复制', icon: 'success' }) })
  },
  async acceptInvite() {
    const gateway = app.globalData.gateway
    if (!gateway || !this.data.inviteToken || this.data.accepting) return
    this.setData({ accepting: true })
    const result = await gateway.invitations.accept(this.data.inviteToken)
    if (!result.ok) { this.setData({ accepting: false, error: result.message }); return }
    await app.globalData.store?.bootstrap()
    this.setData({ accepting: false })
    wx.switchTab({ url: '/pages/today/index' })
  },
  openMemberActions(event: WechatMiniprogram.BaseEvent) {
    const id = event.currentTarget.dataset.id as string
    wx.showActionSheet({
      itemList: ['改为查看者', '移除成员', '转移所有权'],
      success: result => { void this.runMemberAction(id, result.tapIndex) },
    })
  },
  async runMemberAction(id: string, action: number) {
    const gateway = app.globalData.gateway
    if (!gateway) return
    const result = action === 0
      ? await gateway.members.updateRole(id, 'viewer')
      : action === 1
        ? await gateway.members.remove(id)
        : await gateway.members.transferOwnership(id)
    const successMessage = action === 0 ? '权限已更新' : action === 1 ? '成员已移除' : '所有权已转移'
    wx.showToast({ title: result.ok ? successMessage : result.message, icon: result.ok ? 'success' : 'none' })
    await this.load()
  },
  leave() {
    const gateway = app.globalData.gateway
    const bookId = app.globalData.store?.currentBookId
    if (!gateway || !bookId) return
    if (!this.data.canLeave) { wx.showModal({ title: '暂不能退出', content: '所有者需要先转移所有权。', confirmText: '知道了', showCancel: false }); return }
    wx.showModal({ title: '退出家庭账本', content: '退出后将不能再查看这本账，个人账本数据不受影响。', confirmText: '退出', success: async result => { if (!result.confirm) return; const response = await gateway.members.leave(bookId); if (!response.ok) { wx.showToast({ title: response.message, icon: 'none' }); return }; await app.globalData.store?.bootstrap(); wx.switchTab({ url: '/pages/today/index' }) } })
  },
})
