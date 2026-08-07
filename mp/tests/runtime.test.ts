import { afterEach, describe, expect, it } from 'vitest'
import { HttpFinanceGateway } from '../miniprogram/core/http-gateway'
import { createFinanceGateway, DEFAULT_DEVELOPMENT_API_BASE_URL, getConfiguredApiBaseURL } from '../miniprogram/core/runtime'

afterEach(() => { delete (globalThis as { wx?: unknown }).wx })

describe('runtime gateway selection', () => {
  it('fails closed in release without a real gateway', () => {
    expect(() => createFinanceGateway('release', '')).toThrow(/停止启动/)
  })

  it('uses the HTTP gateway in every environment', () => {
    Object.assign(globalThis, { wx: { getStorageSync: () => undefined } })
    expect(createFinanceGateway('develop')).toBeInstanceOf(HttpFinanceGateway)
    expect(createFinanceGateway('trial', 'https://trial.example.test')).toBeInstanceOf(HttpFinanceGateway)
    expect(createFinanceGateway('release', 'https://api.example.test')).toBeInstanceOf(HttpFinanceGateway)
  })

  it('uses the local Mingzhang service as the development default only', () => {
    Object.assign(globalThis, { wx: { getStorageSync: () => undefined } })
    expect(getConfiguredApiBaseURL('develop')).toBe(DEFAULT_DEVELOPMENT_API_BASE_URL)
    expect(getConfiguredApiBaseURL('trial')).toBe('')
  })
})
