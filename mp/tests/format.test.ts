import { describe, expect, it } from 'vitest'
import { formatMoney, formatShortDate, percent } from '../miniprogram/utils/format'

describe('format helpers', () => {
  it('formats integer fen without losing cents', () => {
    expect(formatMoney(326840)).toBe('¥3,268.40')
    expect(formatMoney(-2860)).toBe('-¥28.60')
  })

  it('formats dates and percentages for compact mobile labels', () => {
    expect(formatShortDate('2026-07-11T19:20:00+08:00')).toBe('7月11日')
    expect(percent(41.6)).toBe('42%')
  })
})
