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
