import { ledgerScope } from '../miniprogram/pages/transactions/ledger'
import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.resetModules()
  delete (globalThis as { getApp?: unknown }).getApp
  delete (globalThis as { Page?: unknown }).Page
  delete (globalThis as { wx?: unknown }).wx
})

describe('预算与储蓄目标页面', () => {
  it('handles zero-limit budgets without rendering an invalid progress value', async () => {
    let definition: Record<string, any> | undefined
    const report = { weekLabel: '8月第3周', status: 'ready', spentFen: 0, changePercent: 0, topCategory: '', insight: '', action: '', categorySummary: [] }
    const app = {
      globalData: {
        runtimeReady: Promise.resolve(),
        store: { ready: true, currentBookId: 'book', currentBook:{role:'owner'}, requiresLogin: false, requiresPrivacyConsent: false, requiresOnboarding: false },
        gateway: {
          weeklyReports: { current: vi.fn().mockResolvedValue({ ok: true, data: report, requestId: 'weekly' }) },
          budgets: { list: vi.fn().mockResolvedValue({ ok: true, data: [
            { id: 'zero-empty', categoryId: 'food', category: '餐饮', limitFen: 0, spentFen: 0, period: new Date(Date.now()+28800000).toISOString().slice(0,7) },
            { id: 'zero-spent', categoryId: 'travel', category: '交通', limitFen: 0, spentFen: 1, period: new Date(Date.now()+28800000).toISOString().slice(0,7) },
          ], requestId: 'budgets' }) },
          goals: { list: vi.fn().mockResolvedValue({ ok: true, data: [], requestId: 'goals' }) },
        },
      },
    }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value } })

    await import('../miniprogram/pages/weekly/index')
    const page = { ...definition!, data: structuredClone(definition!.data), setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) } }
    await page.load()

    expect(page.data.budgets.map((item: { progress: number }) => item.progress)).toEqual([0, 100])
  })

  it('saves an existing budget with a zero amount', async () => {
    let definition: Record<string, any> | undefined
    const save = vi.fn().mockResolvedValue({ ok: true, data: { id: 'budget-food', categoryId: 'food', category: '餐饮', limitFen: 0, spentFen: 500, period: '2026-08' }, requestId: 'save' })
    const app = { globalData: { store:{currentBookId:'book', currentBook:{role:'owner'}}, gateway: { budgets: { save }, categories: { create: vi.fn() } } } }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value }, wx: { showToast: vi.fn() } })

    await import('../miniprogram/flows/pages/report/index')
    const page = {
      ...definition!,
      scope:ledgerScope(),
      data: {
        ...structuredClone(definition!.data), bookId:'book', writable:true, loading:false,
        budgets: [{ id: 'budget-food', categoryId: 'food', category: '餐饮', limitFen: 10000, spentFen: 500, period: '2026-08' }],
        budgetCategories: [{ id: 'food', name: '餐饮', kind: 'expense' }],
        editingBudgetId: 'budget-food',
        budgetLimit: '0.00',
      },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
      load: vi.fn().mockResolvedValue(undefined),
    }
    await page.saveBudget()

    expect(save).toHaveBeenCalledWith({ id: 'budget-food', categoryId: 'food', category: '餐饮', limitFen: 0, period: '2026-08' })
  })

  it('omits the budget id when creating a budget', async () => {
    let definition: Record<string, any> | undefined
    const save = vi.fn().mockResolvedValue({ ok: true, data: { id: 'budget-food', categoryId: 'food', category: '餐饮', limitFen: 12345, spentFen: 0, period: '2026-08' }, requestId: 'save' })
    const app = { globalData: { store:{currentBookId:'book', currentBook:{role:'owner'}}, gateway: { budgets: { save }, categories: { create: vi.fn() } } } }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value }, wx: { showToast: vi.fn() } })

    await import('../miniprogram/flows/pages/report/index')
    const page = {
      ...definition!,
      scope:ledgerScope(),
      data: {
        ...structuredClone(definition!.data), bookId:'book', writable:true, loading:false,
        budgetCategories: [{ id: 'food', name: '餐饮', kind: 'expense' }],
        budgetCategoryIndex: 0,
        budgetLimit: '123.45',
      },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
      load: vi.fn().mockResolvedValue(undefined),
    }
    await page.saveBudget()

    expect(save).toHaveBeenCalledWith({ categoryId: 'food', category: '餐饮', limitFen: 12345, period: expect.stringMatching(/^\d{4}-\d{2}$/) })
  })

  it('preserves zero saved amount when updating a savings goal', async () => {
    let definition: Record<string, any> | undefined
    const save = vi.fn().mockResolvedValue({ ok: true, data: { id: 'goal-emergency', name: '应急金', targetFen: 3000000, savedFen: 0, dueAt: '2027-01-31T23:59:59+08:00' }, requestId: 'save' })
    const app = { globalData: { store:{currentBookId:'book', currentBook:{role:'owner'}}, gateway: { goals: { save } } } }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value }, wx: { showToast: vi.fn() } })

    await import('../miniprogram/flows/pages/report/index')
    const page = {
      ...definition!,
      scope:ledgerScope(),
      data: {
        ...structuredClone(definition!.data), bookId:'book', writable:true, loading:false,
        editingGoalId: 'goal-emergency',
        goalName: '应急金',
        goalTarget: '30000.00',
        goalSaved: '0.00',
        goalDueDate: '2027-01-31',
      },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
      load: vi.fn().mockResolvedValue(undefined),
    }
    await page.saveGoal()

    expect(save).toHaveBeenCalledWith({ id: 'goal-emergency', name: '应急金', targetFen: 3000000, savedFen: 0, dueAt: '2027-01-31T23:59:59+08:00' })
  })

  it('omits the goal id when creating a savings goal', async () => {
    let definition: Record<string, any> | undefined
    const save = vi.fn().mockResolvedValue({ ok: true, data: { id: 'goal-trip', name: '旅行', targetFen: 1000000, savedFen: 0, dueAt: '2027-08-17T23:59:59+08:00' }, requestId: 'save' })
    const app = { globalData: { store:{currentBookId:'book', currentBook:{role:'owner'}}, gateway: { goals: { save } } } }
    Object.assign(globalThis, { getApp: () => app, Page: (value: Record<string, any>) => { definition = value }, wx: { showToast: vi.fn() } })

    await import('../miniprogram/flows/pages/report/index')
    const page = {
      ...definition!,
      scope:ledgerScope(),
      data: {
        ...structuredClone(definition!.data), bookId:'book', writable:true, loading:false,
        goalName: '旅行',
        goalTarget: '10000.00',
        goalSaved: '0.00',
        goalDueDate: '2027-08-17',
      },
      setData(patch: Record<string, unknown>) { Object.assign(this.data, patch) },
      load: vi.fn().mockResolvedValue(undefined),
    }
    await page.saveGoal()

    expect(save).toHaveBeenCalledWith({ name: '旅行', targetFen: 1000000, savedFen: 0, dueAt: '2027-08-17T23:59:59+08:00' })
  })
})
