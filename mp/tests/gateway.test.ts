import { describe, expect, it } from 'vitest'
import { MockDatabase } from '../miniprogram/mock/database'
import { MockFinanceGateway } from '../miniprogram/mock/gateway'
import { MemoryStorage } from './helpers'

function gatewayFor(scenario = 'personal'): MockFinanceGateway {
  const database = new MockDatabase(new MemoryStorage())
  database.activateScenario(scenario)
  return new MockFinanceGateway(database, 0)
}

describe('MockFinanceGateway', () => {
  it('advances recognition through deterministic states and confirms drafts', async () => {
    const gateway = gatewayFor('duplicate_batch')
    const created = await gateway.recognitionJobs.create({ source: 'screenshot', localPath: '/tmp/example.png' })
    expect(created.ok).toBe(true)
    if (!created.ok) return

    const states: string[] = [created.data.status]
    let job = created.data
    for (let index = 0; index < 3; index += 1) {
      const result = await gateway.recognitionJobs.get(job.id)
      expect(result.ok).toBe(true)
      if (!result.ok) return
      job = result.data
      states.push(job.status)
    }
    expect(states).toEqual(['queued', 'uploading', 'processing', 'needs_review'])
    expect(job.drafts[1].duplicateOf).toBe('tx-002')

    const confirmed = await gateway.transactionDrafts.confirm(job.id, [job.drafts[0].id])
    expect(confirmed.ok && confirmed.data.transactions).toHaveLength(1)
    expect(confirmed.ok && confirmed.data.job.status).toBe('succeeded')
  })

  it('returns explicit quota and partial-import outcomes', async () => {
    const quotaGateway = gatewayFor('quota_expired')
    const quota = await quotaGateway.recognitionJobs.create({ source: 'camera' })
    expect(quota.ok ? '' : quota.code).toBe('quota_exhausted')

    const importGateway = gatewayFor('import_partial')
    const imported = await importGateway.imports.create({ localPath: '/tmp/wechat.csv', fileName: 'wechat.csv', source: 'wechat' })
    expect(imported.ok && imported.data.status).toBe('needs_review')
    expect(imported.ok && imported.data.stats.failed).toBe(3)
    if (imported.ok) {
      const preview = await importGateway.imports.preview(imported.data.id)
      expect(preview.ok && preview.data.rowErrors).toHaveLength(1)
      const confirmed = await importGateway.imports.confirm(imported.data.id, preview.ok ? preview.data.drafts.map(item => item.id) : [])
      expect(confirmed.ok && confirmed.data.failed).toBe(3)
    }
  })

  it('simulates payment unknown, success and refund state without real payment APIs', async () => {
    const gateway = gatewayFor('payment_refund')
    const created = await gateway.orders.create('pro_365d')
    expect(created.ok).toBe(true)
    if (!created.ok) return
    const unknown = await gateway.resolveMockOrder(created.data.id, 'unknown')
    expect(unknown.ok && unknown.data.status).toBe('unknown')
    const paid = await gateway.resolveMockOrder(created.data.id, 'paid')
    expect(paid.ok && paid.data.status).toBe('paid')
    const refund = await gateway.refundRequests.create(created.data.id, '误购申请')
    expect(refund.ok && refund.data.status).toBe('submitted')
  })

  it('injects recoverable errors only through the explicit recovery scenario', async () => {
    const gateway = gatewayFor('recovery_errors')
    const home = await gateway.homeSnapshot.get('book-personal')
    const recognition = await gateway.recognitionJobs.create({ source: 'screenshot' })
    expect(home.ok ? '' : home.code).toBe('offline')
    expect(recognition.ok ? '' : recognition.code).toBe('timeout')
  })
})
