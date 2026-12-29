export function formatMoney(amountFen: number, withSymbol = true): string {
  const sign = amountFen < 0 ? '-' : ''
  const absolute = Math.abs(amountFen)
  const value = `${Math.floor(absolute / 100).toLocaleString('zh-CN')}.${String(absolute % 100).padStart(2, '0')}`
  return `${sign}${withSymbol ? '¥' : ''}${value}`
}

export function formatShortDate(iso: string): string {
  const date = new Date(iso)
  return `${date.getMonth() + 1}月${date.getDate()}日`
}

export function percent(value: number): string { return `${Math.round(value)}%` }

// 先拆开元和角分，避免把过长的小数舍入成另一笔金额。
export function parseAmountFen(value: string): number | null {
  const matched = /^(\d+)(?:\.(\d{1,2}))?$/.exec(value.trim())
  if (!matched) return null
  const result = Number(matched[1]) * 100 + Number((matched[2] || '').padEnd(2, '0'))
  return Number.isSafeInteger(result) ? result : null
}

let submissionSequence = 0
export function newSubmission(prefix: string) {
  const now = new Date()
  return { key: `${prefix}-${now.getTime()}-${++submissionSequence}`, occurredAt: now.toISOString() }
}

const categoryIcons: Array<[RegExp, string, string]> = [
  [/咖啡|茶饮|饮料|coffee/i, 'coffee', 'yellow'],
  [/生鲜|买菜|超市|菜市|盒马/, 'shopping-basket', 'green'],
  [/餐|饭|吃|美食|食品|外卖|午膳/, 'utensils', 'orange'],
  [/交通|地铁|出行|公交|打车|加油/, 'train-front', 'blue'],
  [/购|服饰|衣物/, 'shopping-bag', 'violet'],
  [/房|居住|水电/, 'house', 'aqua'],
  [/娱乐|音乐|订阅/, 'music-2', 'violet'],
  [/工资|收入|奖金/, 'briefcase-business', 'green'],
  [/还款|信用卡/, 'credit-card', 'blue'],
  [/退款/, 'corner-up-left', 'green'],
  [/转账/, 'arrow-left-right', 'blue'],
  [/日用/, 'package', 'blue'],
]
export function categoryIcon(category: string) {
  const match = categoryIcons.find(([pattern]) => pattern.test(category))
  return match ? { name: match[1], tone: match[2] } : { name: 'ellipsis', tone: 'muted' }
}
