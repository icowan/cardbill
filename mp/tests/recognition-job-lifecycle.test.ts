import { describe, expect, it } from 'vitest'
import { activeRecognitionJobStorageKey, recognitionCategoryFromRule, recognitionJobDisposition, RECOGNITION_FAST_POLL_DURATION_MS, RECOGNITION_FAST_POLL_INTERVAL_MS, RECOGNITION_POLL_DURATION_MS, recognitionPollInterval, RECOGNITION_SLOW_POLL_INTERVAL_MS, selectRecognitionOptionID, shouldClearActiveRecognitionJob, shouldPauseRecognitionPolling, supportsRecognitionSchema } from '../miniprogram/core/recognition-job-lifecycle'
import type { RecognitionStatus } from '../miniprogram/core/types'

describe('recognition job lifecycle', () => {
  it('isolates the active job by account and book', () => {
    expect(activeRecognitionJobStorageKey('account-1', 'book-1')).toBe('mingzhang.recognition.active-job.v1:account-1:book-1')
    expect(activeRecognitionJobStorageKey('account-1', 'book-2')).not.toBe(activeRecognitionJobStorageKey('account-1', 'book-1'))
    expect(activeRecognitionJobStorageKey('', 'book-1')).toBe('')
    expect(activeRecognitionJobStorageKey('account-1', '')).toBe('')
  })

  it.each<[RecognitionStatus, ReturnType<typeof recognitionJobDisposition>]>([
    ['queued', 'running'],
    ['uploading', 'running'],
    ['processing', 'running'],
    ['needs_review', 'review'],
    ['completed', 'success'],
    ['succeeded', 'success'],
    ['failed', 'failed'],
    ['cancelled', 'canceled'],
    ['canceled', 'canceled'],
  ])('maps %s to %s', (status, disposition) => {
    expect(recognitionJobDisposition(status)).toBe(disposition)
  })

  it('clears only terminal jobs and keeps recoverable work', () => {
    expect(shouldClearActiveRecognitionJob('queued')).toBe(false)
    expect(shouldClearActiveRecognitionJob('processing')).toBe(false)
    expect(shouldClearActiveRecognitionJob('needs_review')).toBe(false)
    expect(shouldClearActiveRecognitionJob('completed')).toBe(true)
    expect(shouldClearActiveRecognitionJob('failed')).toBe(true)
    expect(shouldClearActiveRecognitionJob('cancelled')).toBe(true)
  })

  it('covers the backend retry window with the foreground poll budget', () => {
    expect(RECOGNITION_FAST_POLL_INTERVAL_MS).toBe(2000)
    expect(RECOGNITION_SLOW_POLL_INTERVAL_MS).toBe(5000)
    expect(RECOGNITION_FAST_POLL_DURATION_MS).toBe(60000)
    expect(RECOGNITION_POLL_DURATION_MS).toBe(360000)
    expect(recognitionPollInterval(59999)).toBe(2000)
    expect(recognitionPollInterval(60000)).toBe(5000)
  })

  it('keeps polling while the image chooser temporarily hides the page', () => {
    expect(shouldPauseRecognitionPolling(true)).toBe(false)
    expect(shouldPauseRecognitionPolling(false)).toBe(true)
  })

  it('rejects old or incomplete recognition schemas', () => {
    expect(supportsRecognitionSchema({ schemaVersion: 2, supportedKinds: ['expense', 'income', 'transfer', 'repayment', 'refund'] })).toBe(true)
    expect(supportsRecognitionSchema({ schemaVersion: 1, supportedKinds: ['expense'] })).toBe(false)
    expect(supportsRecognitionSchema({ schemaVersion: 2, supportedKinds: ['expense', 'income'] })).toBe(false)
    expect(supportsRecognitionSchema({})).toBe(false)
  })

  it('auto-selects only a single option and preserves an explicit selection', () => {
    expect(selectRecognitionOptionID([{ id: 'account-1' }], undefined, true)).toBe('account-1')
    expect(selectRecognitionOptionID([{ id: 'account-1' }, { id: 'account-2' }], undefined, true)).toBe('')
    expect(selectRecognitionOptionID([{ id: 'account-1' }, { id: 'account-2' }], 'account-1', true)).toBe('account-1')
  })

  it('fills a category only from an enabled matching merchant rule', () => {
    const categories = [{ id: 'food', name: '餐饮', kind: 'expense' }, { id: 'travel', name: '交通', kind: 'expense' }]
    const rules = [
      { id: 'later', bookId: 'book-1', merchant: '滴滴', categoryId: 'travel', priority: 10, enabled: true, createdAt: '2026-08-02T00:00:00Z', updatedAt: '2026-08-02T00:00:00Z' },
      { id: 'first', bookId: 'book-1', merchant: '滴滴出行', categoryId: 'food', priority: 1, enabled: true, createdAt: '2026-08-01T00:00:00Z', updatedAt: '2026-08-01T00:00:00Z' },
    ]
    expect(recognitionCategoryFromRule('滴滴出行付款', '', categories, rules)).toBe('food')
    expect(recognitionCategoryFromRule('没有规则的商户', '', categories, rules)).toBe('')
    expect(recognitionCategoryFromRule('没有规则的商户', 'travel', categories, rules)).toBe('travel')
    expect(recognitionCategoryFromRule('滴滴出行付款', 'travel', categories, rules)).toBe('food')
  })
})
