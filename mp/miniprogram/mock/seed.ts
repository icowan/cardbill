import type { MockDatabaseState } from '../core/types'

export const MOCK_SCHEMA_VERSION = 2

export function createSeedState(): MockDatabaseState {
  return {
    schemaVersion: MOCK_SCHEMA_VERSION,
    scenarioId: 'personal',
    session: { accountId: 'acct-001', displayName: '杜杜', status: 'active', privacyConsentRequired: false, privacyPolicyVersion: '2026-08-04' },
    books: [
      { id: 'book-personal', name: '我的明账', kind: 'personal', role: 'owner' },
      { id: 'book-family', name: '我们的小家', kind: 'family', role: 'owner' },
    ],
    currentBookId: 'book-personal',
    entitlements: { plan: 'free', recognitionUsed: 6, recognitionLimit: 20, importUsed: 0, importLimit: 1 },
    transactions: [
      { id: 'tx-001', merchant: '盒马鲜生', category: '餐饮', amountFen: 12860, accountName: '招商银行信用卡', occurredAt: '2026-07-11T19:20:00+08:00', status: 'confirmed', version: 1 },
      { id: 'tx-002', merchant: '滴滴出行', category: '交通', amountFen: 2860, accountName: '微信零钱', occurredAt: '2026-07-11T08:45:00+08:00', status: 'pending', version: 1 },
      { id: 'tx-003', merchant: '房租', category: '居住', amountFen: 420000, accountName: '招商银行储蓄卡', occurredAt: '2026-07-08T09:00:00+08:00', status: 'confirmed', version: 1 },
      { id: 'tx-004', merchant: '瑞幸咖啡', category: '餐饮', amountFen: 1890, accountName: '支付宝', occurredAt: '2026-07-07T10:30:00+08:00', status: 'duplicate', version: 1 },
    ],
    categories: [
      { id: 'category-food', name: '餐饮', kind: 'expense' },
      { id: 'category-transport', name: '交通', kind: 'expense' },
      { id: 'category-home', name: '居住', kind: 'expense' },
      { id: 'category-fun', name: '娱乐', kind: 'expense' },
      { id: 'category-income', name: '工资', kind: 'income' },
    ],
    categoryRules: [
      { id: 'category-rule-001', bookId: 'book-personal', merchant: '盒马', categoryId: 'category-food', priority: 10, enabled: true, createdAt: '2026-07-01T09:00:00+08:00', updatedAt: '2026-07-01T09:00:00+08:00' },
    ],
    recurringRules: [
      { id: 'recurring-rule-001', bookId: 'book-personal', kind: 'expense', frequency: 'monthly', interval: 1, localTime: '09:00', monthday: 1, timezone: 'Asia/Shanghai', merchant: '房租', amountFen: 420000, accountId: 'account-debit', categoryId: 'category-home', startDate: '2026-01-01', enabled: true, nextOccurrenceAt: '2026-08-01T01:00:00Z', createdAt: '2026-01-01T01:00:00Z', updatedAt: '2026-01-01T01:00:00Z' },
    ],
    recurringOccurrences: [
      { id: 'occurrence-001', bookId: 'book-personal', ruleId: 'recurring-rule-001', kind: 'expense', merchant: '房租', amountFen: 420000, accountId: 'account-debit', categoryId: 'category-home', scheduledAt: '2026-08-01T01:00:00Z', idempotencyKey: 'recurring-rule-001:2026-08-01T01:00:00.000Z', status: 'pending', version: 1 },
    ],
    tasks: [
      { id: 'task-review', title: '确认 2 笔待处理', detail: '识别结果需要你看一眼', tone: 'warning', route: '/flows/pages/capture/index?mode=review' },
      { id: 'task-card', title: '信用卡 3 天后还款', detail: '本期仍需还 ¥2,486.20', tone: 'danger', route: '/flows/pages/account/index?view=statement' },
    ],
    recognitionJobs: [],
    budgets: [
      { id: 'budget-food', categoryId: 'category-food', category: '餐饮', limitFen: 180000, spentFen: 109620, period: '2026-07' },
      { id: 'budget-fun', categoryId: 'category-fun', category: '娱乐', limitFen: 60000, spentFen: 42800, period: '2026-07' },
    ],
    goals: [{ id: 'goal-emergency', name: '应急金', targetFen: 3000000, savedFen: 1240000, dueAt: '2027-01-31T23:59:59+08:00' }],
    accounts: [
      { id: 'account-debit', name: '招商银行储蓄卡', type: 'debit', balanceFen: 1864200, institution: '招商银行', includeInNetWorth: true, lastFour: '6688', recognitionAliases: ['招行工资卡'], typeEditable: false },
      { id: 'account-credit', name: '招商银行信用卡', type: 'credit', balanceFen: -428620, institution: '招商银行', includeInNetWorth: true, lastFour: '8899', recognitionAliases: ['招行信用卡'], typeEditable: false },
      { id: 'account-wechat', name: '微信零钱', type: 'cash', balanceFen: 82460, institution: '微信支付', includeInNetWorth: true, lastFour: '', recognitionAliases: ['零钱'], typeEditable: true },
    ],
    statements: [
      { id: 'statement-current', cardId: 'account-credit', period: '2026-06', dueAt: '2026-07-14T23:59:59+08:00', totalFen: 428620, paidFen: 180000, status: 'partial' },
      { id: 'statement-overdue', cardId: 'account-credit', period: '2026-05', dueAt: '2026-06-14T23:59:59+08:00', totalFen: 96000, paidFen: 0, status: 'overdue' },
    ],
    liabilities: [{ id: 'loan-001', name: '助学贷款', balanceFen: 2860000, monthlyPaymentFen: 128000, nextDueAt: '2026-07-20T23:59:59+08:00' }],
    members: [
      { id: 'member-owner', name: '杜杜', role: 'owner', status: 'active' },
      { id: 'member-editor', name: '小林', role: 'editor', status: 'active' },
      { id: 'member-invited', name: '待加入成员', role: 'viewer', status: 'invited' },
    ],
    invitations: [{ id: 'invite-001', bookId: 'book-family', code: 'MZ-FAMILY-26', status: 'active', expiresAt: '2026-07-18T23:59:59+08:00' }],
    orders: [],
    refunds: [],
    preferences: { weeklyReportReminder: true, cardDueReminder: true, originalImageRetention: 'delete_after_processing', analyticsConsent: false },
  }
}
