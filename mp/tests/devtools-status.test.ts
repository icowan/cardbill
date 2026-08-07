import { describe, expect, it } from 'vitest'
import {
  classifyDevToolsOutcome,
  isOnlyServicePortDisabledCLIError,
  isServicePortDisabledError,
} from '../scripts/devtools-status.mjs'

const passedRoutes = (count = 18) => ({
  cliAvailable: true,
  totalRoutes: count,
  passedRoutes: count,
})

describe('DevTools layout status classifier', () => {
  it('passes only after every required route succeeds', () => {
    expect(classifyDevToolsOutcome({ required: true, ...passedRoutes() })).toEqual({
      status: 'PASS',
      exitCode: 0,
      reason: 'passed',
    })
    expect(classifyDevToolsOutcome({ required: true, ...passedRoutes(17) }).status).toBe('FAIL')
  })

  it('allows a normal targeted route run to pass', () => {
    expect(classifyDevToolsOutcome({ ...passedRoutes(1) })).toEqual({
      status: 'PASS',
      exitCode: 0,
      reason: 'passed',
    })
  })

  it('skips missing CLI only in normal mode', () => {
    expect(classifyDevToolsOutcome({ cliAvailable: false })).toEqual({
      status: 'SKIP',
      exitCode: 0,
      reason: 'cli-missing',
    })
    expect(classifyDevToolsOutcome({ required: true, cliAvailable: false }).exitCode).toBe(1)
  })

  it('skips a recognized disabled Service Port but makes required mode fail', () => {
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      servicePortDisabled: true,
    })).toEqual({
      status: 'SKIP',
      exitCode: 0,
      reason: 'service-port-disabled',
    })
    expect(classifyDevToolsOutcome({ required: true, cliAvailable: true, servicePortDisabled: true }).exitCode).toBe(1)
  })

  it('does not hide unrelated failures behind a disabled Service Port', () => {
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      servicePortDisabled: true,
      failures: ['IDE service port disabled', 'project failed to compile'],
    })).toEqual({
      status: 'FAIL',
      exitCode: 1,
      reason: 'route-failure',
    })
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      servicePortDisabled: true,
      failures: ['IDE service port disabled\nproject failed to compile'],
    })).toEqual({
      status: 'FAIL',
      exitCode: 1,
      reason: 'route-failure',
    })
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      servicePortDisabled: true,
      totalRoutes: 18,
      passedRoutes: 5,
    })).toEqual({
      status: 'FAIL',
      exitCode: 1,
      reason: 'incomplete-routes',
    })
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      servicePortDisabled: true,
      runtimeExceptions: ['page crashed'],
    }).reason).toBe('runtime-exception')
  })

  it('fails invalid routes before environment skips', () => {
    expect(classifyDevToolsOutcome({ routeValid: false, cliAvailable: false })).toEqual({
      status: 'FAIL',
      exitCode: 1,
      reason: 'invalid-route',
    })
  })

  it('fails runtime exceptions and unrecognized errors', () => {
    expect(classifyDevToolsOutcome({
      ...passedRoutes(),
      runtimeExceptions: ['page crashed'],
    }).status).toBe('FAIL')
    expect(classifyDevToolsOutcome({
      cliAvailable: true,
      failures: ['automation failed'],
    }).status).toBe('FAIL')
  })
})

describe('Service Port error recognition', () => {
  it('recognizes the documented CLI error text', () => {
    expect(isServicePortDisabledError(new Error('IDE service port disabled'))).toBe(true)
    expect(isServicePortDisabledError(new Error('工具的服务端口已关闭'))).toBe(true)
  })

  it('does not classify unrelated CLI errors as an environment skip', () => {
    expect(isServicePortDisabledError(new Error('project failed to compile'))).toBe(false)
  })

  it('accepts only the documented Service Port CLI output', () => {
    const servicePortError = {
      stdout: '[error] IDE service port disabled.\nFor more details see: https://example.invalid\n[error] 工具的服务端口已关闭。\n详细信息: https://example.invalid\n[info] 退出\n',
      stderr: '- initialize\n(node:123) [DEP0040] DeprecationWarning: deprecated\n(Use `Electron --trace-deprecation ...`)\n✖ initialize\n',
    }
    expect(isOnlyServicePortDisabledCLIError(servicePortError)).toBe(true)
    expect(isOnlyServicePortDisabledCLIError({
      ...servicePortError,
      stdout: `${servicePortError.stdout}[error] project failed to compile\n`,
    })).toBe(false)
  })
})
