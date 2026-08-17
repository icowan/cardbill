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
