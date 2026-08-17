import { describe, expect, it } from 'vitest'
import { ConcurrentTaskQueue, groupRecognitionJobs } from '../miniprogram/core/recognition-inbox'
import type { RecognitionJobSummary } from '../miniprogram/core/types'

function job(id: string, status: RecognitionJobSummary['status'], updatedAt: string): RecognitionJobSummary {
  return { id, status, progress: status === 'needs_review' ? 100 : 50, attempt: 1, message: status, updatedAt }
}

describe('recognition inbox', () => {
  it('groups review, running, and recent jobs in newest-first order', () => {
    const groups = groupRecognitionJobs([
      job('old-review', 'needs_review', '2026-08-17T01:00:00Z'),
      job('running', 'processing', '2026-08-17T03:00:00Z'),
      job('recent', 'failed', '2026-08-17T02:00:00Z'),
      job('new-review', 'needs_review', '2026-08-17T04:00:00Z'),
    ])
    expect(groups.review.map(item => item.id)).toEqual(['new-review', 'old-review'])
    expect(groups.running.map(item => item.id)).toEqual(['running'])
    expect(groups.recent.map(item => item.id)).toEqual(['recent'])
  })

  it('never runs more than two upload tasks at once', async () => {
    const queue = new ConcurrentTaskQueue(2)
    let active = 0
    let maximum = 0
    let completed = 0
    const releases: Array<() => void> = []
    const tasks = Array.from({ length: 5 }, () => queue.enqueue(async () => {
      active += 1
      maximum = Math.max(maximum, active)
      await new Promise<void>(resolve => { releases.push(resolve) })
      active -= 1
      completed += 1
    }))
    await new Promise(resolve => setTimeout(resolve, 0))
    expect(active).toBe(2)
    while (completed < 5) {
      releases.shift()?.()
      await new Promise(resolve => setTimeout(resolve, 0))
    }
    await Promise.all(tasks)
    expect(maximum).toBe(2)
  })
})
