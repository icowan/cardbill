import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.resetModules()
  vi.unstubAllGlobals()
})

const tap = (dataset: Record<string, unknown>) => ({ currentTarget: { dataset } })
const ok = (data: unknown) => ({ ok: true, data })

async function loadPage(name: string, gateway: object, store = {}) {
  let definition: Record<string, any> = {}
  vi.stubGlobal('getApp', () => ({ globalData: { gateway, store } }))
  vi.stubGlobal('Page', (value: Record<string, any>) => { definition = value })
  vi.stubGlobal('wx', {
    navigateBack: vi.fn(), switchTab: vi.fn(), showToast: vi.fn(),
    showModal: vi.fn().mockResolvedValue({ confirm: false }),
    getStorageSync: vi.fn(), setStorageSync: vi.fn(), removeStorageSync: vi.fn(),
  })
  await import(`../miniprogram/flows/pages/${name}/index.ts`)
  return {
    ...definition,
    data: structuredClone(definition.data),
    setData(patch: Record<string, unknown>) {
      for (const [key, value] of Object.entries(patch)) {
        const parts = key.split('.')
        const leaf = parts.pop()!
        const target = parts.reduce((data, part) => data[part], this.data)
        target[leaf] = value
      }
    },
  }
}

describe('独立账本操作', () => {
  it('老用户编辑基线，不重复完成引导，拒绝舍入不合法的金额', async () => {
    const baseline = { monthlyIncomeFen: 600000, monthlyFixedCostsFen: 300000, monthlyGoalFen: 100000 }
    const save = vi.fn().mockResolvedValue(ok(baseline))
    const complete = vi.fn()
    const page = await loadPage('onboarding', { baselines: { get: async () => ok(baseline), save }, onboarding: { complete } }, { session: { status: 'active' } })
    page.onLoad({ step: '2' })
    await Promise.resolve()
    expect(page.data).toMatchObject({ mode: 'baseline', incomeYuan: '6000', remainder: '¥2,000.00' })
    page.onAmountInput({ ...tap({ field: 'goalYuan' }), detail: { value: '123.456' } })
    await page.next()
    expect(save).not.toHaveBeenCalled()
    page.onAmountInput({ ...tap({ field: 'goalYuan' }), detail: { value: '123.45' } })
    await page.next()
    expect(save).toHaveBeenCalledWith({ ...baseline, monthlyGoalFen: 12345 })
    expect(complete).not.toHaveBeenCalled()
  })

  it('账本已创建但切换失败时，只重试切换', async () => {
    const create = vi.fn().mockResolvedValue(ok({ id: 'new' }))
    const store = { currentBookId: 'old', bootstrap: vi.fn(), switchBook: vi.fn(), error: '' }
    const page = await loadPage('onboarding', { books: { create } }, store)
    page.onLoad({ mode: 'book' })
    page.selectOption(tap({ value: 'family' }))
    await page.next()
    expect(page.data.error).toContain('切换失败')
    store.switchBook.mockImplementation((id: string) => { store.currentBookId = id })
    await page.next()
    expect(create).toHaveBeenCalledTimes(1)
    expect(create).toHaveBeenCalledWith({ name: '我们的小家', kind: 'family' })
    expect(wx.switchTab).toHaveBeenCalledWith({ url: '/pages/today/index' })
  })

  it('所有者取消移除和转移时不提交，查看者不能打开管理面板', async () => {
    const store = { currentBookId: 'book', currentBook: { id: 'book', kind: 'family', role: 'owner' }, books: [], session: { accountId: 'me' } }
    const rows = [{ id: '1', accountId: 'me', name: '我', status: 'active', role: 'owner' }, { id: '2', accountId: 'other', name: '家人', status: 'active', role: 'editor' }]
    const members = { list: async () => ok(rows), remove: vi.fn(), transferOwnership: vi.fn() }
    const page = await loadPage('family', { members }, store)
    await page.load()
    page.openMemberActions(tap({ id: '2' }))
    await page.runMemberAction(tap({ action: 'remove' }))
    await page.runMemberAction(tap({ action: 'transfer' }))
    expect(wx.showModal).toHaveBeenCalledTimes(2)
    expect(members.remove).not.toHaveBeenCalled()
    expect(members.transferOwnership).not.toHaveBeenCalled()
    page.closeMember()
    rows[0].role = 'viewer'
    await page.load()
    page.openMemberActions(tap({ id: '2' }))
    expect(page.data.selected).toBeNull()
  })

  it('查看者不能导出完整账本，切换为个人资料后可提交', async () => {
    const create = vi.fn().mockResolvedValue(ok({ exportId: 'e', status: 'ready' }))
    const page = await loadPage('export', { dataExport: { create } }, { capabilities: { dataExport: true }, currentBook: { id: 'b', role: 'viewer' } })
    await page.load()
    page.chooseScope(tap({ scope: 'book' }))
    await page.createExport()
    expect(create).not.toHaveBeenCalled()
    expect(page.data.canSwitchToProfile).toBe(true)
    page.switchToProfile()
    await page.createExport()
    expect(create).toHaveBeenCalledWith({ scope: 'profile' })
    expect(page.data.task.scope).toBe('profile')
  })
})

describe('账单与凭证核对', () => {
  it('按用户和账本恢复导入，重复行保持跳过，只提交勾选的草稿', async () => {
    const job = { id: 'j1', status: 'needs_review' }
    const drafts = [{ id: 'd1', selected: true }, { id: 'd2', selected: true }, { id: 'd3', selected: false, duplicateOf: 'd1' }]
    const imports = {
      get: vi.fn().mockResolvedValue(ok(job)),
      preview: vi.fn().mockResolvedValue(ok({ job, drafts: drafts.map(d => ({ ...d, amountFen: 300 })), rowErrors: [], stats: { total: 3 } })),
      confirm: vi.fn().mockResolvedValue(ok({ imported: 1, skipped: 2, failed: 0, rowErrors: [] })),
    }
    const store = { currentBookId: 'book', session: { accountId: 'me' }, capabilities: { import: { csv: true } } }
    const page = await loadPage('import', { imports, accounts: { list: async () => ok([]) }, categories: { list: async () => ok([]) } }, store)
    vi.mocked(wx.getStorageSync).mockReturnValue('j1')
    page.onShow()
    await page.load()
    expect(wx.getStorageSync).toHaveBeenCalledWith('import:me:book')
    expect(page.data.phase).toBe('review')
    page.toggleDraft(tap({ id: 'd2' }))
    page.toggleDraft(tap({ id: 'd3' }))
    expect(page.data.selectedCount).toBe(1)
    await page.confirm()
    expect(imports.confirm).toHaveBeenCalledWith('j1', ['d1'])
    expect(wx.removeStorageSync).toHaveBeenCalledWith('import:me:book')
  })

  it('疑似重复凭证必须再次确认才能勾选，不覆盖本地编辑', async () => {
    const update = vi.fn().mockResolvedValue(ok({ version: 2, selected: true, merchant: '原始识别文字' }))
    const page = await loadPage('capture', { transactionDrafts: { update } })
    page.setData({ jobId: 'j', drafts: [{ id: 'd', duplicateOf: 'tx', merchant: '午餐', selected: false, version: 1, amountText: '¥25.60' }] })
    await page.toggleDraft(tap({ id: 'd' }))
    expect(update).not.toHaveBeenCalled()
    vi.mocked(wx.showModal).mockResolvedValueOnce({ confirm: true } as any)
    await page.toggleDraft(tap({ id: 'd' }))
    expect(page.data.drafts[0]).toMatchObject({ selected: true, version: 2, merchant: '午餐' })
  })
})

describe('权限、一次性凭证和失败恢复', () => {
  it('只读账本不请求手动录入和文件导入所需的账户列表', async () => {
    const list = vi.fn()
    const store = { currentBook: { role: 'viewer' } }
    const capture = await loadPage('capture', { accounts: { list } }, store)
    capture.onLoad({ mode: 'manual' })
    await capture.preparePage()
    const file = await loadPage('import', { accounts: { list } }, store)
    await file.load()
    expect(capture.data.readOnly && file.data.readOnly).toBe(true)
    expect(list).not.toHaveBeenCalled()
  })

  it('失效的邀请不再请求接受接口', async () => {
    const invitations = { preview: async () => ({ ok: false, code: 'conflict', message: '邀请已失效' }), accept: vi.fn() }
    const page = await loadPage('family', { invitations })
    page.onLoad({ token: 'expired' })
    await page.load()
    expect(page.data).toMatchObject({ expired: true, loading: false })
    await page.acceptInvite()
    expect(invitations.accept).not.toHaveBeenCalled()
  })

  it.each([ok({ status: 'cancelled' }), { ok: false, code: 'not_found' }])('重新解析必须明确确认，旧任务取消或已不存在才重新上传 %j', async (cancelResult) => {
    const imports = {
      cancel: vi.fn().mockResolvedValue(cancelResult),
      create: vi.fn().mockResolvedValue(ok({ id: 'new', status: 'needs_review', progress: 100 })),
      preview: vi.fn().mockResolvedValue(ok({ drafts: [], rowErrors: [], stats: { total: 0 } })),
    }
    const page = await loadPage('import', { imports })
    page.setData({ active: true, jobId: 'old', fileName: 'file.csv', filePath: 'tmp', phase: 'review', mappingOpen: true })
    page.inputMapping({ ...tap({ field: 'merchant' }), detail: { value: '交易名称' } })
    await page.reapplyMapping()
    expect(imports.cancel).not.toHaveBeenCalled()
    vi.mocked(wx.showModal).mockResolvedValueOnce({ confirm: true } as any)
    await page.reapplyMapping()
    expect(imports.cancel).toHaveBeenCalledWith('old')
    expect(imports.create.mock.calls[0][0].mapping.merchant).toBe('交易名称')
    expect(page.data).toMatchObject({ jobId: 'new', phase: 'review', mappingOpen: false })
  })

  it('一次性下载令牌只使用一次，保存后不重复申请', async () => {
    const requestDownloadToken = vi.fn().mockResolvedValue(ok({ token: 'once' }))
    const download = vi.fn().mockResolvedValue(ok({ tempFilePath: 'tmp' }))
    const page = await loadPage('export', { dataExport: { requestDownloadToken, download } })
    page.setData({ task: { exportId: 'file', status: 'ready' } })
    wx.saveFile = vi.fn((option) => option.success({ savedFilePath: 'saved' }))
    await Promise.all([page.download(), page.download()])
    await page.download()
    expect(requestDownloadToken).toHaveBeenCalledTimes(1)
    expect(download).toHaveBeenCalledWith('file', 'once')
    expect(page.data).toMatchObject({ savedPath: 'saved', downloadState: 'saved' })
  })
})
