import type { MockDatabaseState } from '../core/types'
import { getScenario } from './scenarios'
import { createSeedState, MOCK_SCHEMA_VERSION } from './seed'

export interface StorageAdapter { get(key: string): unknown; set(key: string, value: unknown): void; remove(key: string): void }
const STORAGE_KEY = 'mingzhang.mock.database.v1'

export class MockDatabase {
  private state: MockDatabaseState

  constructor(private readonly storage: StorageAdapter) { this.state = this.load() }
  snapshot(): MockDatabaseState { return JSON.parse(JSON.stringify(this.state)) as MockDatabaseState }
  replace(next: MockDatabaseState): MockDatabaseState { this.state = JSON.parse(JSON.stringify(next)) as MockDatabaseState; this.persist(); return this.snapshot() }
  update(mutator: (state: MockDatabaseState) => void): MockDatabaseState { const next = this.snapshot(); mutator(next); return this.replace(next) }
  activateScenario(id: string): MockDatabaseState { const state = getScenario(id).apply(createSeedState()); state.scenarioId = id; return this.replace(state) }
  reset(): MockDatabaseState { return this.activateScenario(this.state.scenarioId) }
  clear(): void { this.storage.remove(STORAGE_KEY); this.state = createSeedState() }

  private load(): MockDatabaseState {
    const stored = this.storage.get(STORAGE_KEY)
    if (!stored || typeof stored !== 'object') return createSeedState()
    const candidate = stored as Partial<MockDatabaseState>
    return candidate.schemaVersion === MOCK_SCHEMA_VERSION ? candidate as MockDatabaseState : createSeedState()
  }

  private persist(): void { this.storage.set(STORAGE_KEY, this.state) }
}

export const wxStorageAdapter: StorageAdapter = {
  get: key => wx.getStorageSync(key) as unknown,
  set: (key, value) => wx.setStorageSync(key, value),
  remove: key => wx.removeStorageSync(key),
}
