import type { MockDatabaseState } from '../core/types'

export interface MockScenario { id: string; name: string; description: string; apply(state: MockDatabaseState): MockDatabaseState }

const merge = (state: MockDatabaseState, changes: Partial<MockDatabaseState>): MockDatabaseState => ({ ...state, ...changes })

export const MOCK_SCENARIOS: MockScenario[] = [
  { id: 'fresh', name: '新用户空状态', description: '无流水、无账户，展示引导与空状态。', apply: state => merge(state, { transactions: [], accounts: [], tasks: [] }) },
  { id: 'personal', name: '完整个人账本', description: '默认可体验全部个人记账流程。', apply: state => state },
  { id: 'family', name: '活跃家庭账本', description: '多人协作、邀请与权限管理。', apply: state => merge(state, { currentBookId: 'book-family' }) },
  { id: 'incomplete', name: '可安排金额数据不足', description: '缺少收入和固定支出基线。', apply: state => merge(state, { tasks: [{ id: 'task-baseline', title: '补全收支基线', detail: '还差收入和每月固定支出', tone: 'warning', route: '/flows/pages/onboarding/index?step=2' }] }) },
  { id: 'recognition_review', name: '识别字段低置信', description: '候选金额与分类需要人工确认。', apply: state => state },
  { id: 'duplicate_batch', name: '多笔截图与重复交易', description: '批量候选中包含疑似重复流水。', apply: state => state },
  { id: 'import_partial', name: '导入部分失败', description: '账单文件包含成功、跳过和失败记录。', apply: state => state },
  { id: 'card_risk', name: '信用卡风险', description: '同时展示临期、逾期和部分还款。', apply: state => state },
  { id: 'report_states', name: '周报双状态', description: '可切换数据不足与完整周报。', apply: state => state },
  { id: 'quota_expired', name: '配额用尽与 Pro 到期', description: 'Free 配额耗尽，历史数据保留。', apply: state => merge(state, { entitlements: { plan: 'free', recognitionUsed: 20, recognitionLimit: 20, importUsed: 1, importLimit: 1, expiresAt: '2026-07-01T00:00:00+08:00' } }) },
  { id: 'payment_refund', name: '支付与退款', description: '支付成功、失败、未知及退款状态机。', apply: state => state },
  { id: 'recovery_errors', name: '恢复类错误', description: '离线、鉴权过期、权限拒绝、邀请失效与冲突。', apply: state => state },
]

export function getScenario(id: string): MockScenario { return MOCK_SCENARIOS.find(item => item.id === id) ?? MOCK_SCENARIOS[1] }
