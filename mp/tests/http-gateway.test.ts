import { afterEach, describe, expect, it } from 'vitest'
import { HttpFinanceGateway } from '../miniprogram/core/http-gateway'

afterEach(() => { delete (globalThis as { wx?: unknown }).wx })

describe('HttpFinanceGateway', () => {
  it('loads public capability flags without authentication', async () => {
    let requestURL = ''
    let authorization = ''
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; header: Record<string, string>; success(response: unknown): void }) => {
        requestURL = option.url
        authorization = option.header.Authorization || ''
        option.success({ statusCode: 200, header: {}, data: { success: true, data: { recognition: { enabled: false, maxUploadBytes: 10485760, schemaVersion: 2, supportedKinds: ['expense', 'income', 'transfer', 'repayment', 'refund'] }, import: { csv: false, xlsx: false, pdf: false }, rules: false, recurring: false, timeline: false, privacy: false, dataExport: false, pro: false } } })
      },
    } })

    const result = await new HttpFinanceGateway('https://api.example.test').capabilities.get()

    expect(result.ok && result.data.pro).toBe(false)
    expect(requestURL).toBe('https://api.example.test/api/v1/capabilities')
    expect(authorization).toBe('')
  })

  it('stores login tokens and injects bearer auth into production requests', async () => {
    const requests: Array<{ url: string; authorization?: string }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      setStorageSync: () => undefined,
      request: (option: { url: string; header: Record<string, string>; success(response: unknown): void }) => {
        requests.push({ url: option.url, authorization: option.header.Authorization })
        const login = option.url.endsWith('/session/wechat')
        option.success({ statusCode: 200, header: { 'X-Trace-Id': 'trace-1' }, data: { success: true, code: 200, message: '', traceId: 'trace-1', data: login ? { accountId: 'user-1', displayName: '小明', status: 'active', accessToken: 'access-1', refreshToken: 'refresh-1', refreshFamilyId: 'family-1' } : [] } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    expect((await gateway.session.loginWithWechatCode('wx-code')).ok).toBe(true)
    expect((await gateway.books.list()).ok).toBe(true)
    expect(requests[1].authorization).toBe('Bearer access-1')
    expect('dev' in gateway).toBe(false)
  })

  it('coalesces refresh rotation and retries an unauthorized request once', async () => {
    let bookCalls = 0
    let refreshCalls = 0
    Object.assign(globalThis, { wx: {
      getStorageSync: () => ({ accessToken: 'expired', refreshToken: 'refresh-old', refreshFamilyId: 'family-1' }),
      setStorageSync: () => undefined,
      removeStorageSync: () => undefined,
      request: (option: { url: string; success(response: unknown): void; complete?(): void }) => {
        if (option.url.endsWith('/session/refresh')) {
          refreshCalls += 1
          option.success({ statusCode: 200, header: {}, data: { success: true, data: { accountId: 'user-1', displayName: '小明', status: 'active', accessToken: 'fresh', refreshToken: 'refresh-new', refreshFamilyId: 'family-1' } } })
          option.complete?.()
          return
        }
        bookCalls += 1
        option.success(bookCalls === 1 ? { statusCode: 401, header: {}, data: { success: false, message: 'expired', errorCode: 'unauthorized' } } : { statusCode: 200, header: {}, data: { success: true, data: [] } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    const result = await gateway.books.list()
    expect(result.ok).toBe(true)
    expect(refreshCalls).toBe(1)
    expect(bookCalls).toBe(2)
  })

  it('does not reuse a one-time WeChat login code after a 401 response', async () => {
    const requests: string[] = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => ({ accessToken: 'expired', refreshToken: 'refresh-old', refreshFamilyId: 'family-1' }),
      request: (option: { url: string; success(response: unknown): void }) => {
        requests.push(option.url)
        option.success({ statusCode: 401, header: {}, data: { success: false, message: '微信凭证无效', errorCode: 'unauthorized' } })
      },
    } })

    const result = await new HttpFinanceGateway('https://api.example.test').session.loginWithWechatCode('one-time-code')

    expect(result.ok).toBe(false)
    expect(requests).toEqual(['https://api.example.test/api/v1/session/wechat'])
  })

  it('resolves the selected account and category before creating a manual expense', async () => {
    const requests: Array<{ url: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      setStorageSync: () => undefined,
      request: (option: { url: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/accounts')
            ? [{ id: 'account-1', name: '联调储蓄卡', type: 'debit', institution: '本地', balanceFen: 0 }]
            : option.url.endsWith('/categories')
              ? [{ id: 'category-1', name: '餐饮', kind: 'expense' }]
              : { id: 'tx-1', merchant: '午饭', category: '餐饮', amountFen: 1280, accountName: '联调储蓄卡', occurredAt: '2026-07-17T12:00:00Z', status: 'confirmed', version: 1 }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()
    const result = await gateway.transactions.save({ merchant: '午饭', category: '餐饮', amountFen: 1280, accountName: '联调储蓄卡', occurredAt: '2026-07-17T12:00:00Z', status: 'confirmed', kind: 'expense' })

    expect(result.ok).toBe(true)
    expect(requests[3].url).toBe('https://api.example.test/api/v1/books/book-1/transactions')
    expect(requests[3].data).toMatchObject({ sourceAccountId: 'account-1', categoryId: 'category-1', kind: 'expense', amountFen: 1280 })
  })

  it('uses the source account id when duplicate account names exist', async () => {
    const requests: Array<{ url: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/accounts')
            ? [{ id: 'account-1', name: '工资卡' }, { id: 'account-2', name: '工资卡' }]
            : option.url.endsWith('/categories')
              ? [{ id: 'category-1', name: '餐饮', kind: 'expense' }]
              : { id: 'tx-1', merchant: '午饭', category: '餐饮', categoryId: 'category-1', amountFen: 1280, accountName: '工资卡', sourceAccountId: 'account-2', occurredAt: '2026-08-05T12:00:00Z', status: 'confirmed', version: 2 }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.transactions.save({ id: 'tx-1', merchant: '午饭', category: '餐饮', categoryId: 'category-1', amountFen: 1280, accountName: '工资卡', sourceAccountId: 'account-2', occurredAt: '2026-08-05T12:00:00Z', status: 'confirmed', kind: 'expense', version: 1 })

    expect(result.ok).toBe(true)
    expect(requests[3].data).toMatchObject({ sourceAccountId: 'account-2', categoryId: 'category-1' })
  })

  it('preserves the transaction cursor for incremental loading', async () => {
    const urls: string[] = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; success(response: unknown): void }) => {
        urls.push(option.url)
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { items: [{ id: 'tx-51', merchant: '地铁', category: '交通', amountFen: 600, accountName: '工资卡', occurredAt: '2026-08-05T08:00:00Z', status: 'confirmed' }], nextCursor: 'cursor-2' }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.transactions.list({ cursor: 'cursor-1' })

    expect(result.ok && result.data.nextCursor).toBe('cursor-2')
    expect(urls[1]).toContain('cursor=cursor-1')
  })

  it('passes an empty category through for server-side merchant rule matching', async () => {
    const requests: Array<{ url: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/accounts')
            ? [{ id: 'account-1', name: '联调储蓄卡', type: 'debit', institution: '本地', balanceFen: 0 }]
            : option.url.endsWith('/categories')
              ? [{ id: 'category-1', name: '餐饮', kind: 'expense' }]
              : { id: 'tx-2', merchant: '咖啡店', category: '餐饮', amountFen: 2500, accountName: '联调储蓄卡', occurredAt: '2026-08-05T09:00:00Z', status: 'confirmed', version: 1 }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()
    const result = await gateway.transactions.save({ merchant: '咖啡店', category: '', amountFen: 2500, accountName: '联调储蓄卡', occurredAt: '2026-08-05T09:00:00Z', status: 'confirmed', kind: 'expense' })

    expect(result.ok).toBe(true)
    expect(requests[3].data).toMatchObject({ sourceAccountId: 'account-1', categoryId: '', kind: 'expense', amountFen: 2500 })
  })

  it('creates a category and saves a budget with its public id', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/categories')
            ? { id: 'category-fuel', name: '加油', kind: 'expense' }
            : { id: 'budget-fuel', categoryId: 'category-fuel', category: '加油', limitFen: 40000, spentFen: 0, period: '2026-08' }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const category = await gateway.categories.create({ name: '加油', kind: 'expense' })
    expect(category.ok).toBe(true)
    const result = await gateway.budgets.save({ categoryId: 'category-fuel', category: '加油', limitFen: 40000, period: '2026-08' })

    expect(result.ok).toBe(true)
    expect(requests[1]).toMatchObject({ url: 'https://api.example.test/api/v1/books/book-1/categories', method: 'POST', data: { name: '加油', kind: 'expense' } })
    expect(requests[2]).toEqual({ url: 'https://api.example.test/api/v1/books/book-1/budgets', method: 'PUT', data: { categoryId: 'category-fuel', category: '加油', limitFen: 40000, period: '2026-08' } })
  })

  it('keeps budget identity and accepts zero saved amount when editing plans', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/budgets')
            ? option.data
            : option.data
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    await gateway.budgets.save({ id: 'budget-food', categoryId: 'category-food', category: '餐饮', limitFen: 200000, period: '2026-08' })
    await gateway.goals.save({ id: 'goal-emergency', name: '应急金', targetFen: 3000000, savedFen: 0, dueAt: '2027-01-31T23:59:59+08:00' })

    expect(requests[1]).toEqual({ url: 'https://api.example.test/api/v1/books/book-1/budgets', method: 'PUT', data: { id: 'budget-food', categoryId: 'category-food', category: '餐饮', limitFen: 200000, period: '2026-08' } })
    expect(requests[2]).toEqual({ url: 'https://api.example.test/api/v1/books/book-1/goals', method: 'PUT', data: { id: 'goal-emergency', name: '应急金', targetFen: 3000000, savedFen: 0, dueAt: '2027-01-31T23:59:59+08:00' } })
  })

  it('persists account net-worth rules through the dedicated endpoint', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { id: 'account-1', name: '工资卡', type: 'debit', institution: '本地', balanceFen: 100, includeInNetWorth: false }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.accounts.updateRules('account-1', { includeInNetWorth: false })

    expect(result.ok && result.data.includeInNetWorth).toBe(false)
    expect(requests[1]).toMatchObject({
      url: 'https://api.example.test/api/v1/books/book-1/accounts/account-1/rules',
      method: 'PUT',
      data: { includeInNetWorth: false },
    })
  })

  it('sends clipboard recognition as JSON and normalizes the server status message', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { id: 'job-1', kind: 'recognition', status: 'needs_review', progress: 100, attempt: 1, drafts: [] }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.recognitionJobs.create({ clipboardText: '微信支付\n午饭 12.80' })

    expect(result.ok).toBe(true)
    expect(result.ok && result.data.message).toBe('识别完成，请确认候选流水')
    expect(requests[1]).toMatchObject({
      url: 'https://api.example.test/api/v1/books/book-1/recognition/jobs',
      method: 'POST',
      data: { clipboardText: '微信支付\n午饭 12.80', source: 'clipboard' },
    })
  })

  it('lists recognition jobs with status filters and timestamps', async () => {
    const requests: Array<{ url: string; method?: string }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : [{ id: 'job-1', kind: 'recognition', source: 'camera', status: 'needs_review', progress: 100, attempt: 1, createdAt: '2026-08-17T06:00:00Z', updatedAt: '2026-08-17T06:01:00Z' }]
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.recognitionJobs.list({ statuses: ['queued', 'processing', 'needs_review'], limit: 50 })

    expect(result.ok && result.data[0]).toMatchObject({ id: 'job-1', source: 'camera', status: 'needs_review', updatedAt: '2026-08-17T06:01:00Z', message: '识别完成，请确认候选流水' })
    expect(requests[1]).toEqual({ url: 'https://api.example.test/api/v1/books/book-1/recognition/jobs?statuses=queued%2Cprocessing%2Cneeds_review&limit=50', method: 'GET' })
  })

  it('reloads an existing recognition job through the durable job endpoint', async () => {
    const requests: Array<{ url: string; method?: string }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { id: 'recognition-1', kind: 'recognition', status: 'needs_review', progress: 100, attempt: 2, drafts: [] }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.recognitionJobs.get('recognition-1')

    expect(result.ok && result.data.status).toBe('needs_review')
    expect(requests[1]).toEqual({
      url: 'https://api.example.test/api/v1/books/book-1/recognition/jobs/recognition-1',
      method: 'GET',
    })
  })

  it('updates recognition drafts with mini program compatible PUT', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { id: 'draft-1', kind: 'expense', merchant: '午饭', amountFen: 1280, confidenceBps: 9000, confidence: 0.9, selected: true, version: 2 }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.transactionDrafts.update('job-1', 'draft-1', { version: 1, categoryPublicId: 'category-1' })

    expect(result.ok && result.data.version).toBe(2)
    expect(requests[1]).toEqual({
      url: 'https://api.example.test/api/v1/books/book-1/recognition/jobs/job-1/drafts/draft-1',
      method: 'PUT',
      data: { version: 1, categoryPublicId: 'category-1' },
    })
  })

  it('uses wx.uploadFile for recognition and import files', async () => {
    const uploads: Array<{ url: string; filePath: string; name: string; formData?: unknown; authorization?: string }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; success(response: unknown): void }) => option.success({ statusCode: 200, header: {}, data: { success: true, data: [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }] } }),
      uploadFile: (option: { url: string; filePath: string; name: string; formData?: unknown; header?: Record<string, string>; success(response: unknown): void }) => {
        uploads.push({ url: option.url, filePath: option.filePath, name: option.name, formData: option.formData, authorization: option.header?.Authorization })
        const data = option.url.includes('/recognition/')
          ? { id: 'recognition-1', kind: 'recognition', status: 'queued', progress: 0, attempt: 0, drafts: [] }
          : { id: 'import-1', kind: 'import', status: 'queued', progress: 0, attempt: 0, source: 'wechat', stats: { total: 0, imported: 0, skipped: 0, failed: 0 }, createdAt: '2026-08-05T00:00:00Z', updatedAt: '2026-08-05T00:00:00Z' }
        option.success({ statusCode: 200, data: JSON.stringify({ success: true, data }) })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()
    await gateway.recognitionJobs.create({ localPath: '/tmp/receipt.png', source: 'camera' })
    await gateway.imports.create({ localPath: '/tmp/wechat.csv', fileName: 'wechat.csv', source: 'wechat', sourceCurrency: 'CNY', mapping: { occurredAt: '时间', signedAmount: '金额', income: '', outcome: '', merchant: '对方', description: '', externalId: '', account: '', category: '', currency: '', sourceCurrency: 'CNY', amountUnit: 'yuan', delimiter: ',', direction: '' } })

    expect(uploads).toHaveLength(2)
    expect(uploads[0]).toMatchObject({ filePath: '/tmp/receipt.png', name: 'file', formData: { source: 'camera' } })
    expect(uploads[0].url).toContain('/books/book-1/recognition/jobs')
    expect(uploads[1]).toMatchObject({ filePath: '/tmp/wechat.csv', name: 'file' })
    expect(uploads[1].formData).toMatchObject({ source: 'wechat', sourceCurrency: 'CNY' })
    expect(JSON.parse(String((uploads[1].formData as { mapping: string }).mapping))).toMatchObject({ occurredAt: '时间', merchant: '对方' })
  })

  it('updates account recognition metadata and current balance with mini program compatible PUT', async () => {
    const requests: Array<{ url: string; method?: string; data?: unknown }> = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; method?: string; data?: unknown; success(response: unknown): void }) => {
        requests.push({ url: option.url, method: option.method, data: option.data })
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : { id: 'account-1', name: '工资卡', type: 'debit', institution: '招商银行', balanceFen: 123400, includeInNetWorth: true, lastFour: '6688', recognitionAliases: ['工资卡'], typeEditable: false }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.accounts.update('account-1', { balanceFen: 123400, lastFour: '6688', recognitionAliases: ['工资卡'], includeInNetWorth: true })

    expect(result.ok && result.data.lastFour).toBe('6688')
    expect(requests[1]).toEqual({ url: 'https://api.example.test/api/v1/books/book-1/accounts/account-1', method: 'PUT', data: { balanceFen: 123400, lastFour: '6688', recognitionAliases: ['工资卡'], includeInNetWorth: true } })
  })

  it('reloads the durable import job after cancellation', async () => {
    const requests: string[] = []
    Object.assign(globalThis, { wx: {
      getStorageSync: () => undefined,
      request: (option: { url: string; success(response: unknown): void }) => {
        requests.push(option.url)
        const data = option.url.endsWith('/books')
          ? [{ id: 'book-1', name: '我的明账', kind: 'personal', role: 'owner' }]
          : option.url.endsWith('/cancel')
            ? {}
            : { id: 'import-1', kind: 'import', status: 'cancelled', progress: 0, source: 'wechat', stats: { total: 0, imported: 0, skipped: 0, failed: 0 }, createdAt: '2026-08-05T00:00:00Z', updatedAt: '2026-08-05T00:00:01Z' }
        option.success({ statusCode: 200, header: {}, data: { success: true, data } })
      },
    } })
    const gateway = new HttpFinanceGateway('https://api.example.test')
    await gateway.books.list()

    const result = await gateway.imports.cancel('import-1')

    expect(result.ok && result.data.status).toBe('cancelled')
    expect(requests.slice(1)).toEqual([
      'https://api.example.test/api/v1/books/book-1/imports/import-1/cancel',
      'https://api.example.test/api/v1/books/book-1/imports/import-1',
    ])
  })

  it('downloads the final export archive through the gateway with bearer auth', async () => {
    let downloadURL = ''
    let authorization = ''
    Object.assign(globalThis, { wx: {
      getStorageSync: () => ({ accessToken: 'access-1', refreshToken: '', refreshFamilyId: '' }),
      downloadFile: (option: { url: string; header?: Record<string, string>; success(response: unknown): void }) => { downloadURL = option.url; authorization = option.header?.Authorization || ''; option.success({ statusCode: 200, tempFilePath: '/tmp/mingzhang-export.zip' }) },
    } })
    const result = await new HttpFinanceGateway('https://api.example.test').dataExport.download('export-1', 'one-time-token')

    expect(result.ok && result.data.tempFilePath).toBe('/tmp/mingzhang-export.zip')
    expect(downloadURL).toBe('https://api.example.test/api/v1/profile/data-exports/export-1/download?token=one-time-token')
    expect(authorization).toBe('Bearer access-1')
  })
})
