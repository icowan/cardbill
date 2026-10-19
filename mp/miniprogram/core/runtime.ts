import type { RuntimeFinanceGateway } from './gateway'
import { HttpFinanceGateway } from './http-gateway'

export type MiniProgramEnvironment = 'develop' | 'trial' | 'release'
export const API_BASE_URL_STORAGE_KEY = 'mingzhang.api-base-url.v1'
export const DEFAULT_DEVELOPMENT_API_BASE_URL = 'https://cardbill.nsini.com'
export const DEFAULT_RELEASE_API_BASE_URL = 'https://cardbill.nsini.com'

export function getEnvironment(): MiniProgramEnvironment { return wx.getAccountInfoSync().miniProgram.envVersion }

export function normalizeApiBaseURL(value: unknown): string {
  const baseURL = String(value ?? '').trim().replace(/\/+$/, '')
  return /^https?:\/\/[^\s/]+(?:\/[^\s]*)?$/i.test(baseURL) ? baseURL : ''
}

function externalApiBaseURL(): string {
  if (typeof wx === 'undefined' || typeof wx.getExtConfigSync !== 'function') return ''
  const config = wx.getExtConfigSync() as { mingzhangApiBaseUrl?: unknown }
  return normalizeApiBaseURL(config.mingzhangApiBaseUrl)
}

function storedApiBaseURL(): string {
  if (typeof wx === 'undefined' || typeof wx.getStorageSync !== 'function') return ''
  return normalizeApiBaseURL(wx.getStorageSync(API_BASE_URL_STORAGE_KEY))
}

export function getConfiguredApiBaseURL(environment = getEnvironment(), override = ''): string {
  const explicit = normalizeApiBaseURL(override)
  if (explicit) return explicit
  const external = externalApiBaseURL()
  if (external) return external
  if (environment !== 'release') {
    const stored = storedApiBaseURL()
    if (stored) return stored
  }
  if (environment === 'develop') return DEFAULT_DEVELOPMENT_API_BASE_URL
  return DEFAULT_RELEASE_API_BASE_URL
}

export function saveApiBaseURL(value: string): string {
  const baseURL = normalizeApiBaseURL(value)
  if (!baseURL) throw new Error('服务地址必须是完整的 http:// 或 https:// URL')
  wx.setStorageSync(API_BASE_URL_STORAGE_KEY, baseURL)
  return baseURL
}

export function createFinanceGateway(environment = getEnvironment(), apiBaseURL = ''): RuntimeFinanceGateway {
  const configuredURL = getConfiguredApiBaseURL(environment, apiBaseURL)
  if (!configuredURL) throw new Error(`${environment} 环境未配置明账 API 地址，已停止启动`)
  return new HttpFinanceGateway(configuredURL)
}
