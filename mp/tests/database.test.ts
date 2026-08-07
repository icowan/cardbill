import { describe, expect, it } from 'vitest'
import { MockDatabase } from '../miniprogram/mock/database'
import { MOCK_SCHEMA_VERSION } from '../miniprogram/mock/seed'
import { MemoryStorage } from './helpers'

describe('MockDatabase', () => {
  it('persists a selected scenario and resets it deterministically', () => {
    const storage = new MemoryStorage()
    const database = new MockDatabase(storage)
    database.activateScenario('quota_expired')
    expect(database.snapshot().entitlements.recognitionUsed).toBe(20)

    const reloaded = new MockDatabase(storage)
    expect(reloaded.snapshot().scenarioId).toBe('quota_expired')
    expect(reloaded.reset()).toEqual(database.snapshot())
  })

  it('rejects incompatible schema data', () => {
    const storage = new MemoryStorage()
    storage.set('mingzhang.mock.database.v1', { schemaVersion: MOCK_SCHEMA_VERSION + 1 })
    expect(new MockDatabase(storage).snapshot().scenarioId).toBe('personal')
  })
})
