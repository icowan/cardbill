import type { Book, Invitation, Member } from '../../../core/types'

const app = getApp<IAppOption>()
const roleLabels = { owner: '所有者', editor: '编辑者', viewer: '查看者' }
const statusLabels = { active: '已加入', invited: '待加入', expired: '已失效' }
type MemberRow = Member & { initial: string; roleLabel: string; statusLabel: string; self: boolean }

Page({
  data: {
    loading: true,
    busy: false,
    error: '',
    expired: false,
    view: 'members',
    books: [] as Book[],
    book: null as Book | null,
    members: [] as MemberRow[],
    selected: null as MemberRow | null,
    canManage: false,
    canLeave: false,
    invitation: null as Invitation | null,
    inviteToken: '',
    invitePreview: null as { bookId: string; bookName: string; role: Member['role']; expiresAt: string } | null,
    joinedBookId: '',
  },
  onLoad(options: Record<string, string>) {
    const inviteToken = options.token || options.invite || ''
    this.setData({ inviteToken, view: inviteToken ? 'accept' : options.view === 'books' ? 'books' : 'members' })
  },
  onShow() { if (!this.data.busy && !this.data.joinedBookId) void this.load() },
  home() { wx.switchTab({ url: '/pages/today/index' }) },
  async load() {
    this.setData({ loading: true, error: '', expired: false })
    const { gateway, store } = app.globalData
    if (!gateway || !store) { this.setData({ loading: false, error: '运行时尚未就绪' }); return }
    if (this.data.inviteToken) {
      const result = await gateway.invitations.preview(this.data.inviteToken)
      this.setData(result.ok ? { loading: false, invitePreview: result.data } : { loading: false, expired: result.code === 'not_found' || result.code === 'conflict', error: result.message })
      return
    }
    const book = store.currentBook
    this.setData({ book, books: store.books.map(item => ({ ...item })) })
    if (this.data.view === 'books' || book?.kind === 'personal') { this.setData({ loading: false }); return }
    if (!book) { this.setData({ loading: false, error: '请先选择账本' }); return }
    const result = await gateway.members.list(book.id)
    if (!result.ok) { this.setData({ loading: false, error: result.message }); return }
    const members = result.data.map(item => ({
      ...item, initial: Array.from(item.name)[0] || '家', roleLabel: roleLabels[item.role],
      statusLabel: statusLabels[item.status], self: !!item.accountId && item.accountId === store.session?.accountId,
    }))
    const self = members.find(item => item.self && item.status === 'active')
    const role = self?.role || book.role
    this.setData({ loading: false, members, canManage: role === 'owner', canLeave: role !== 'owner' })
  },
  showBooks() { this.setData({ view: 'books', error: '' }) },
  newBook() { wx.navigateTo({ url: '/flows/pages/onboarding/index?mode=book' }) },
  async switchBook(event: WechatMiniprogram.BaseEvent) {
    if (this.data.busy) return
    this.setData({ busy: true })
    await this.activateBook(String(event.currentTarget.dataset.id))
  },
  async activateBook(id: string) {
    const store = app.globalData.store
    if (store) await store.switchBook(id)
    this.setData({ busy: false })
    if (store?.currentBookId !== id) { wx.showToast({ title: store?.error || '切换失败，请重试', icon: 'none' }); return }
    wx.switchTab({ url: '/pages/today/index' })
  },
  async invite() {
    const { gateway, store } = app.globalData
    if (!gateway || !store || !this.data.canManage || this.data.busy || this.data.book?.id !== store.currentBookId) return
    this.setData({ busy: true })
    const result = await gateway.invitations.create(store.currentBookId)
    this.setData({ busy: false })
    if (result.ok) this.setData({ invitation: result.data })
    else wx.showToast({ title: result.message, icon: 'none' })
  },
  closeInvite() { this.setData({ invitation: null }) },
  copyInvite() {
    const token = this.data.invitation?.token || this.data.invitation?.code
    if (token) wx.setClipboardData({ data: token, success: () => wx.showToast({ title: '邀请码已复制', icon: 'success' }) })
  },
  async acceptInvite() {
    const { gateway, store } = app.globalData
    if (!gateway || !store || !this.data.invitePreview || this.data.busy) return
    this.setData({ busy: true })
    if (!this.data.joinedBookId) {
      const result = await gateway.invitations.accept(this.data.inviteToken)
      if (!result.ok) {
        this.setData({ busy: false, expired: result.code === 'not_found' || result.code === 'conflict', error: result.message })
        return
      }
      this.setData({ joinedBookId: result.data.id })
    }
    await store.bootstrap()
    await this.activateBook(this.data.joinedBookId)
  },
  openMemberActions(event: WechatMiniprogram.BaseEvent) {
    if (!this.data.canManage || this.data.busy) return
    const selected = this.data.members.find(item => item.id === event.currentTarget.dataset.id)
    if (!selected || selected.self || selected.role === 'owner' || selected.status !== 'active') return
    this.setData({ selected })
  },
  closeMember() { this.setData({ selected: null }) },
  async runMemberAction(event: WechatMiniprogram.BaseEvent) {
    const { gateway, store } = app.globalData
    const member = this.data.selected
    if (!gateway || !store || !member || !this.data.canManage || this.data.busy || store.currentBookId !== this.data.book?.id) return
    const action = event.currentTarget.dataset.action
    this.setData({ busy: true })
    if (action === 'remove' || action === 'transfer') {
      const remove = action === 'remove'
      const answer = await wx.showModal({
        title: remove ? '移除成员' : '转移所有权',
        content: remove ? member.name + ' 将无法再访问这本账。已记录的流水会保留。' : '确认把账本交给 ' + member.name + '？转移后你将失去所有者权限。',
        confirmText: remove ? '确认移除' : '确认转移', confirmColor: '#d83d32',
      })
      if (!answer.confirm) { this.setData({ busy: false }); return }
    }
    const result = action === 'remove' ? await gateway.members.remove(member.id)
      : action === 'transfer' ? await gateway.members.transferOwnership(member.id)
        : await gateway.members.updateRole(member.id, member.role === 'viewer' ? 'editor' : 'viewer')
    if (result.ok && action === 'transfer') await store.bootstrap()
    this.setData({ busy: false, selected: null })
    wx.showToast({ title: result.ok ? '成员已更新' : result.message, icon: result.ok ? 'success' : 'none' })
    await this.load()
  },
  async leave() {
    const { gateway, store } = app.globalData
    if (!gateway || !store || this.data.busy || store.currentBookId !== this.data.book?.id) return
    if (!this.data.canLeave) { wx.showModal({ title: '暂不能退出', content: '所有者需要先转移所有权。', showCancel: false }); return }
    const answer = await wx.showModal({ title: '退出家庭账本', content: '退出后将不能再查看这本账，个人账本数据不受影响。', confirmText: '退出' })
    if (!answer.confirm) return
    this.setData({ busy: true })
    const response = await gateway.members.leave(store.currentBookId)
    if (!response.ok) { this.setData({ busy: false }); wx.showToast({ title: response.message, icon: 'none' }); return }
    await store.bootstrap()
    wx.switchTab({ url: '/pages/today/index' })
  },
})
