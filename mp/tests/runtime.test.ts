import { afterEach, describe, expect, it } from 'vitest'
import { HttpFinanceGateway } from '../miniprogram/core/http-gateway'
import {
  createFinanceGateway,
  DEFAULT_DEVELOPMENT_API_BASE_URL,
  DEFAULT_RELEASE_API_BASE_URL,
  getConfiguredApiBaseURL,
} from '../miniprogram/core/runtime'

afterEach(() => { delete (globalThis as { wx?: unknown }).wx })

describe('runtime gateway selection', () => {
  it('uses the HTTP gateway in every environment', () => {
    Object.assign(globalThis, { wx: { getStorageSync: () => undefined } })
    expect(createFinanceGateway('develop')).toBeInstanceOf(HttpFinanceGateway)
    expect(createFinanceGateway('trial', 'https://trial.example.test')).toBeInstanceOf(HttpFinanceGateway)
    expect(createFinanceGateway('release', 'https://api.example.test')).toBeInstanceOf(HttpFinanceGateway)
    expect(createFinanceGateway('release')).toBeInstanceOf(HttpFinanceGateway)
  })

  it('provides default service URLs for development, trial, and release', () => {
    Object.assign(globalThis, { wx: { getStorageSync: () => undefined } })
    expect(getConfiguredApiBaseURL('develop')).toBe(DEFAULT_DEVELOPMENT_API_BASE_URL)
    expect(getConfiguredApiBaseURL('trial')).toBe(DEFAULT_RELEASE_API_BASE_URL)
    expect(getConfiguredApiBaseURL('release')).toBe(DEFAULT_RELEASE_API_BASE_URL)
  })

  it('prioritizes explicit override and extConfig over defaults', () => {
    Object.assign(globalThis, {
      wx: {
        getExtConfigSync: () => ({ mingzhangApiBaseUrl: 'https://ext.example.com' }),
        getStorageSync: () => undefined,
      },
    })
    expect(getConfiguredApiBaseURL('release')).toBe('https://ext.example.com')
    expect(getConfiguredApiBaseURL('release', 'https://override.example.com')).toBe('https://override.example.com')
  })
})
