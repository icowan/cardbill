import type { RecognitionJobSummary } from './types'

export const RECOGNITION_INBOX_POLL_INTERVAL_MS = 5000
export const RECOGNITION_UPLOAD_CONCURRENCY = 2

export interface RecognitionInboxGroups {
  review: RecognitionJobSummary[]
  running: RecognitionJobSummary[]
  recent: RecognitionJobSummary[]
}

export function groupRecognitionJobs(jobs: RecognitionJobSummary[]): RecognitionInboxGroups {
  const newestFirst = [...jobs].sort((left, right) => String(right.updatedAt || right.createdAt || '').localeCompare(String(left.updatedAt || left.createdAt || '')))
  return {
    review: newestFirst.filter(job => job.status === 'needs_review'),
    running: newestFirst.filter(job => job.status === 'queued' || job.status === 'processing' || job.status === 'uploading'),
    recent: newestFirst.filter(job => ['failed', 'completed', 'succeeded', 'cancelled', 'canceled'].includes(job.status)).slice(0, 10),
  }
}

export class ConcurrentTaskQueue {
  private active = 0
  private readonly pending: Array<() => void> = []

  constructor(private readonly concurrency: number) {
    if (!Number.isInteger(concurrency) || concurrency < 1) throw new Error('concurrency must be a positive integer')
  }

  enqueue(task: () => Promise<void>): Promise<void> {
    return new Promise((resolve, reject) => {
      this.pending.push(() => {
        this.active += 1
        void task().then(resolve, reject).finally(() => {
          this.active -= 1
          this.drain()
        })
      })
      this.drain()
    })
  }

  private drain(): void {
    while (this.active < this.concurrency && this.pending.length) this.pending.shift()?.()
  }
}
