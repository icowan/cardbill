import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.resetModules()
  delete (globalThis as { getApp?: unknown }).getApp
  delete (globalThis as { Page?: unknown }).Page
  delete (globalThis as { wx?: unknown }).wx
})

describe('连续识别采集页', () => {
  it('keeps the inbox available after cancelling an album selection', async () => {
    let definition: Record<string, any> | undefined
    Object.assign(globalThis, {
      getApp: () => ({ globalData: {} }),
      Page: (value: Record<string, any>) => { definition = value },
      wx: { chooseImage: (option: { fail(error: { errMsg: string }): void }) => option.fail({ errMsg: 'chooseImage:fail cancel' }) },
    })

    await import('../miniprogram/flows/pages/capture/index')
    const page = {
      ...definition!,
      data: { ...structuredClone(definition!.data), jobInboxEnabled: true, phase: 'choose' },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }
    page.chooseImage({ currentTarget: { dataset: { source: 'screenshot' } } })

    expect(page.data.phase).toBe('choose')
  })

  it('loads review, running, and recent jobs separately and only clears a covered active job', async () => {
    let definition: Record<string, any> | undefined
    const list = vi.fn(async (input: { statuses: string[] }) => ({
      ok: true as const,
      data: input.statuses.includes('needs_review')
        ? [{ id: 'active-job', status: 'needs_review', progress: 100, attempt: 1, message: '待确认', updatedAt: '2026-08-17T01:00:00Z' }]
        : input.statuses.includes('queued')
          ? [{ id: 'running-job', status: 'processing', progress: 50, attempt: 1, message: '处理中', updatedAt: '2026-08-17T02:00:00Z' }]
          : [{ id: 'recent-job', status: 'completed', progress: 100, attempt: 1, message: '已完成', updatedAt: '2026-08-17T03:00:00Z' }],
      requestId: 'jobs',
    }))
    const removeStorageSync = vi.fn()
    Object.assign(globalThis, {
      getApp: () => ({ globalData: { gateway: { recognitionJobs: { list } }, store: { session: { accountId: 'account-1' }, currentBookId: 'book-1' } } }),
      Page: (value: Record<string, any>) => { definition = value },
      wx: { getStorageSync: () => 'active-job', removeStorageSync },
    })

    await import('../miniprogram/flows/pages/capture/index')
    const page = {
      ...definition!,
      data: { ...structuredClone(definition!.data), jobInboxEnabled: true },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }
    page.onLoad({})
    await page.refreshInbox()

    expect(list.mock.calls.map(([input]) => input)).toEqual([
      { statuses: ['needs_review'], limit: 50 },
      { statuses: ['queued', 'processing'], limit: 50 },
      { statuses: ['failed', 'completed', 'cancelled'], limit: 10 },
    ])
    expect(page.data.reviewJobs.map((item: { id: string }) => item.id)).toEqual(['active-job'])
    expect(page.data.runningJobs.map((item: { id: string }) => item.id)).toEqual(['running-job'])
    expect(page.data.recentJobs.map((item: { id: string }) => item.id)).toEqual(['recent-job'])
    expect(removeStorageSync).toHaveBeenCalledTimes(1)
  })

  it('keeps an active job marker when the limited inbox results do not contain it', async () => {
    let definition: Record<string, any> | undefined
    const list = vi.fn(async () => ({ ok: true as const, data: [], requestId: 'jobs' }))
    const removeStorageSync = vi.fn()
    Object.assign(globalThis, {
      getApp: () => ({ globalData: { gateway: { recognitionJobs: { list } }, store: { session: { accountId: 'account-1' }, currentBookId: 'book-1' } } }),
      Page: (value: Record<string, any>) => { definition = value },
      wx: { getStorageSync: () => 'missing-active-job', removeStorageSync },
    })

    await import('../miniprogram/flows/pages/capture/index')
    const page = {
      ...definition!,
      data: { ...structuredClone(definition!.data), jobInboxEnabled: true },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }
    page.onLoad({})
    await page.refreshInbox()

    expect(list).toHaveBeenCalledTimes(3)
    expect(removeStorageSync).not.toHaveBeenCalled()
  })
})

describe('手动记账', () => {
  async function manualPage() {
    let definition: Record<string, any> | undefined
    const store = { session: { accountId: 'account-1' }, currentBookId: 'book-1' }
    const save = vi.fn().mockResolvedValue({ ok: false, message: '连接中断' })
    const accounts = [{ id: 'cash1', name: '零钱' }, { id: 'cash2', name: '零钱' }]
    const categories = [{ id: 'food', name: '餐饮', kind: 'expense' }, { id: 'salary', name: '工资', kind: 'income' }]
    const create = vi.fn().mockResolvedValue({ ok: true, data: { id: 'fruit', name: '水果', kind: 'expense' } })
    const gateway = {
      transactions: { save },
      accounts: { list: async () => ({ ok: true, data: accounts.slice() }) },
      categories: { list: async () => ({ ok: true, data: categories }), create },
    }
    Object.assign(globalThis, {
      getApp: () => ({ globalData: { gateway, store } }),
      Page: (value: Record<string, any>) => { definition = value },
      wx: { navigateTo: vi.fn() },
    })
    await import('../miniprogram/flows/pages/capture/index')
    const page = {
      ...definition!,
      data: structuredClone(definition!.data),
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }
    page.onLoad({ mode: 'manual' })
    await page.loadManualAccounts()
    const enter = (...keys: string[]) => keys.forEach(key => page.pressDigit({ currentTarget: { dataset: { key } } }))
    return { page, save, accounts, create, enter, store }
  }

  it('换账本或换用户后，旧页面不能继续保存午餐草稿', async () => {
    const { page, save, store, enter } = await manualPage()
    enter('2', '5', '.', '6')
    page.inputMerchant({ detail: { value: '午餐' } })
    store.currentBookId = 'book-2'
    await page.saveManual()
    store.currentBookId = 'book-1'
    store.session.accountId = 'account-2'
    await page.saveManual()
    expect(save).not.toHaveBeenCalled()
    expect(page.data.manualAmount).toBe('')
  })

  it('保留同名账户的 ID，失败不清空，原样重试复用时间和幂等键，修改后更换键', async () => {
    const { page, save, accounts, enter } = await manualPage()
    enter('0', '2', '8', '.', '.', '5', '0', '9', 'back', '8')
    expect(page.data.manualAmount).toBe('28.58')
    await page.saveManual()
    expect(page.data.manualError).toContain('用途')
    expect(save).not.toHaveBeenCalled()
    page.inputMerchant({ detail: { value: '午餐' } })
    page.changeManualAccount({ detail: { value: 1 } })
    accounts.reverse()
    await page.loadManualAccounts()
    await Promise.all([page.saveManual(), page.saveManual()])
    expect(save).toHaveBeenCalledTimes(1)
    expect(page.data).toMatchObject({ phase: 'manual', manualError: '连接中断', manualMerchant: '午餐' })
    expect(save.mock.calls[0][0]).toMatchObject({ amountFen: 2858, sourceAccountId: 'cash2', categoryId: 'food' })
    expect(save.mock.calls[0][1]).toBeTruthy()
    await page.saveManual()
    expect(save.mock.calls[1]).toEqual(save.mock.calls[0])
    enter('back', '0')
    save.mockResolvedValueOnce({ ok: true, data: { id: 'tx1', amountFen: 2850 } })
    await page.saveManual()
    expect(save.mock.calls[2][1]).not.toBe(save.mock.calls[0][1])
    expect(page.data).toMatchObject({ phase: 'success', savedId: 'tx1' })
    page.finish()
    expect(wx.navigateTo).toHaveBeenCalledWith({ url: '/flows/pages/record/index?id=tx1' })
    page.another()
    expect(page.data).toMatchObject({ phase: 'manual', manualAmount: '', manualMerchant: '', manualRetry: null })
  })

  it('新增分类后保存失败，重试只写入流水', async () => {
    const { page, save, create, enter } = await manualPage()
    enter('00', 'clear', '.', '5')
    expect(page.data.manualAmount).toBe('0.5')
    page.inputMerchant({ detail: { value: '桃子' } })
    page.changeManualCategory({ currentTarget: { dataset: { index: 1 } } })
    page.inputManualCategory({ detail: { value: '水果' } })
    await page.saveManual()
    await page.saveManual()
    expect(create).toHaveBeenCalledTimes(1)
    expect(save.mock.calls[1][0]).toMatchObject({ categoryId: 'fruit', amountFen: 50 })
  })
})
