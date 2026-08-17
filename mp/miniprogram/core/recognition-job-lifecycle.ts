import type { Category, CategoryRule, RecognitionStatus } from './types'

export const RECOGNITION_FAST_POLL_INTERVAL_MS = 2000
export const RECOGNITION_SLOW_POLL_INTERVAL_MS = 5000
export const RECOGNITION_FAST_POLL_DURATION_MS = 60000
export const RECOGNITION_POLL_DURATION_MS = 360000
export const RECOGNITION_SCHEMA_VERSION = 2
export const RECOGNITION_SUPPORTED_KINDS = ['expense', 'income', 'transfer', 'repayment', 'refund'] as const

export function recognitionPollInterval(elapsedMilliseconds: number): number {
  return elapsedMilliseconds < RECOGNITION_FAST_POLL_DURATION_MS ? RECOGNITION_FAST_POLL_INTERVAL_MS : RECOGNITION_SLOW_POLL_INTERVAL_MS
}

export function supportsRecognitionSchema(recognition: { schemaVersion?: number; supportedKinds?: string[] }): boolean {
  return recognition.schemaVersion === RECOGNITION_SCHEMA_VERSION && RECOGNITION_SUPPORTED_KINDS.every(kind => recognition.supportedKinds?.includes(kind))
}

export function selectRecognitionOptionID(items: Array<{ id: string }>, current: string | undefined, autoSelectOne: boolean): string {
  if (current && items.some(item => item.id === current)) return current
  return autoSelectOne && items.length === 1 ? items[0].id : ''
}

export function recognitionCategoryFromRule(merchantValue: string, currentCategoryID: string | undefined, categories: Category[], rules: CategoryRule[]): string {
  const normalize = (value: string): string => value.trim().toLowerCase().replace(/[^\w\u3400-\u9fff]+/g, ' ').trim()
  const merchant = normalize(merchantValue)
  const match = merchant ? [...rules]
    .filter(rule => rule.enabled)
    .sort((left, right) => left.priority - right.priority || left.createdAt.localeCompare(right.createdAt) || left.id.localeCompare(right.id))
    .find(rule => {
      const keyword = normalize(rule.merchant)
      return keyword !== '' && merchant.includes(keyword) && categories.some(category => category.id === rule.categoryId)
    })
    : undefined
  if (match?.categoryId) return match.categoryId
  return currentCategoryID && categories.some(category => category.id === currentCategoryID) ? currentCategoryID : ''
}

export type RecognitionJobDisposition = 'running' | 'review' | 'success' | 'failed' | 'canceled'

export function activeRecognitionJobStorageKey(accountId: string, bookId: string): string {
  const account = accountId.trim()
  const book = bookId.trim()
  return account && book ? `mingzhang.recognition.active-job.v1:${account}:${book}` : ''
}

export function recognitionJobDisposition(status: RecognitionStatus): RecognitionJobDisposition {
  switch (status) {
    case 'queued':
    case 'processing':
    case 'uploading':
      return 'running'
    case 'needs_review':
      return 'review'
    case 'completed':
    case 'succeeded':
      return 'success'
    case 'failed':
      return 'failed'
    case 'cancelled':
    case 'canceled':
      return 'canceled'
  }
}

export function shouldClearActiveRecognitionJob(status: RecognitionStatus): boolean {
  return ['completed', 'succeeded', 'failed', 'cancelled', 'canceled'].includes(status)
}

export function shouldPauseRecognitionPolling(imageChooserOpen: boolean): boolean {
  return !imageChooserOpen
}
