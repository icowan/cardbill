import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.resetModules()
  delete (globalThis as { getApp?: unknown }).getApp
  delete (globalThis as { Page?: unknown }).Page
})

describe('今天页加载状态', () => {
  it('store 已就绪时不等待旧的 runtimeReady Promise', async () => {
    let definition: Record<string, any> | undefined
    const books = [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
    const snapshot = {
      book: books[0],
      safeToSpend: { amountFen: 0, status: 'insufficient_data', incomeFen: 0, fixedCostsFen: 0, cardRepaymentsFen: 0, goalContributionFen: 0, daysRemaining: 1, explanation: '请补充收入' },
      tasks: [],
      recentTransactions: [],
      weeklySpentFen: 0,
    }
    const homeGet = vi.fn().mockResolvedValue({ ok: true, data: snapshot, requestId: 'home-request' })
    const app = {
      globalData: {
        runtimeReady: new Promise<void>(() => {}),
        store: { ready: true, requiresLogin: false, requiresPrivacyConsent: false, requiresOnboarding: false, session: { status: 'active' }, currentBookId: 'book-1', books },
        gateway: { books: { list: vi.fn().mockResolvedValue({ ok: true, data: books, requestId: 'books-request' }) }, homeSnapshot: { get: homeGet } },
      },
    }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value } })

    await import('../miniprogram/pages/today/index')
    expect(definition).toBeDefined()
    const page = {
      ...definition,
      data: structuredClone(definition!.data),
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }

    const completed = await Promise.race([
      page.load().then(() => true),
      new Promise<boolean>(resolve => setTimeout(() => resolve(false), 50)),
    ])

    expect(completed).toBe(true)
    expect(homeGet).toHaveBeenCalledWith('book-1')
    expect(page.data.loading).toBe(false)
    expect(page.data.error).toBe('')
  })

  it('未登录进入游客态，不发起业务请求', async () => {
    let definition: Record<string, any> | undefined
    const homeGet = vi.fn()
    const app = {
      globalData: {
        runtimeReady: Promise.resolve(),
        store: { ready: true, requiresLogin: true, requiresPrivacyConsent: false, requiresOnboarding: false, session: null, currentBookId: '', books: [] },
        gateway: { books: { list: vi.fn() }, homeSnapshot: { get: homeGet } },
      },
    }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value } })

    await import('../miniprogram/pages/today/index')
    const page = {
      ...definition!,
      data: structuredClone(definition!.data),
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
    }

    await page.load()

    expect(page.data.loading).toBe(false)
    expect(page.data.needsLogin).toBe(true)
    expect(page.data.error).toBe('')
    expect(homeGet).not.toHaveBeenCalled()
    expect(app.globalData.gateway.books.list).not.toHaveBeenCalled()
  })

  it('收件箱能力开启时追加服务端待确认提醒', async () => {
    let definition: Record<string, any> | undefined
    const books = [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
    const snapshot = { book: books[0], safeToSpend: { amountFen: 0, status: 'ready', incomeFen: 0, fixedCostsFen: 0, cardRepaymentsFen: 0, goalContributionFen: 0, daysRemaining: 1, explanation: '' }, tasks: [], recentTransactions: [], weeklySpentFen: 0 }
    const list = vi.fn().mockResolvedValue({ ok: true, data: [{ id: 'job-1', status: 'needs_review' }, { id: 'job-2', status: 'needs_review' }], requestId: 'jobs' })
    const app = {
      globalData: {
        runtimeReady: Promise.resolve(),
        store: { ready: true, requiresLogin: false, requiresPrivacyConsent: false, requiresOnboarding: false, session: { status: 'active' }, currentBookId: 'book-1', books, capabilities: { recognition: { jobInbox: true } } },
        gateway: { books: { list: vi.fn().mockResolvedValue({ ok: true, data: books, requestId: 'books' }) }, homeSnapshot: { get: vi.fn().mockResolvedValue({ ok: true, data: snapshot, requestId: 'home' }) }, recognitionJobs: { list } },
      },
    }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value } })

    await import('../miniprogram/pages/today/index')
    const page = { ...definition!, data: structuredClone(definition!.data), setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) } }
    await page.load()

    expect(list).toHaveBeenCalledWith({ statuses: ['needs_review'], limit: 50 })
    expect(page.data.tasks[0]).toMatchObject({ id: 'recognition-inbox', title: '确认 2 个识别结果', route: '/flows/pages/capture/index' })
  })

  it('待确认列表弱网失败时仍展示首页快照', async () => {
    let definition: Record<string, any> | undefined
    const books = [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
    const snapshot = { book: books[0], safeToSpend: { amountFen: 0, status: 'ready', incomeFen: 0, fixedCostsFen: 0, cardRepaymentsFen: 0, goalContributionFen: 0, daysRemaining: 1, explanation: '' }, tasks: [], recentTransactions: [], weeklySpentFen: 0 }
    const list = vi.fn().mockResolvedValue({ ok: false, code: 'network_error', message: '网络不可用', requestId: 'jobs' })
    const app = {
      globalData: {
        runtimeReady: Promise.resolve(),
        store: { ready: true, requiresLogin: false, requiresPrivacyConsent: false, requiresOnboarding: false, session: { status: 'active' }, currentBookId: 'book-1', books, capabilities: { recognition: { jobInbox: true } } },
        gateway: { books: { list: vi.fn().mockResolvedValue({ ok: true, data: books, requestId: 'books' }) }, homeSnapshot: { get: vi.fn().mockResolvedValue({ ok: true, data: snapshot, requestId: 'home' }) }, recognitionJobs: { list } },
      },
    }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value } })

    await import('../miniprogram/pages/today/index')
    const page = { ...definition!, data: structuredClone(definition!.data), setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) } }
    await page.load()

    expect(page.data.loading).toBe(false)
    expect(page.data.error).toBe('')
    expect(page.data.bookName).toBe('我的明账')
    expect(page.data.tasks).toEqual([])
  })
})
