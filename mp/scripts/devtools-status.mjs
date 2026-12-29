import { readFileSync } from 'node:fs'
const config = JSON.parse(readFileSync(new URL('../miniprogram/app.json', import.meta.url),'utf8'))

export const DEVTOOLS_LAYOUT_STATUS = Object.freeze({
  PASS: 'PASS',
  SKIP: 'SKIP',
  FAIL: 'FAIL',
})

export const DEVTOOLS_EXPECTED_ROUTE_COUNT = config.pages.length + config.subpackages.reduce((sum, group) => sum + group.pages.length, 0)

const valueText = value => {
  if (typeof value === 'string') return value
  if (value instanceof Error) return value.message
  if (value && typeof value.toString === 'function' && value.toString !== Object.prototype.toString) return value.toString()
  try {
    return JSON.stringify(value)
  } catch (_error) {
    return String(value)
  }
}

export function errorText(error) {
  const values = [valueText(error)]
  if (error && typeof error === 'object') {
    for (const field of ['stderr', 'stdout']) {
      if (error[field] !== undefined && error[field] !== null) values.push(valueText(error[field]))
    }
  }
  return [...new Set(values.filter(Boolean))].join('\n') || String(error)
}

export function isServicePortDisabledError(error) {
  const message = errorText(error)
  return [
    /\bIDE service port disabled\b/i,
    /\bservice port (?:is )?(?:disabled|closed|not enabled)\b/i,
    /工具的服务端口(?:已|被)?(?:关闭|禁用|未开启|未打开)/,
  ].some(pattern => pattern.test(message))
}

export function isOnlyServicePortDisabledCLIError(error) {
  if (!error || typeof error !== 'object') return false
  const stdoutLines = valueText(error.stdout ?? '').split('\n').map(line => line.trim()).filter(Boolean)
  const stderrLines = valueText(error.stderr ?? '').split('\n').map(line => line.trim()).filter(Boolean)
  if (!stdoutLines.some(isServicePortDisabledError)) return false

  const allowedStdout = line =>
    isServicePortDisabledError(line)
    || line.startsWith('For more details see:')
    || line.startsWith('详细信息:')
    || line === '[info] 退出'
  const allowedStderr = line =>
    line === '- initialize'
    || line === '✖ initialize'
    || /^\(node:\d+\) \[DEP0040\] DeprecationWarning:/.test(line)
    || line.startsWith('(Use `Electron --trace-deprecation')

  return stdoutLines.every(allowedStdout) && stderrLines.every(allowedStderr)
}

export function classifyDevToolsOutcome({
  required = false,
  routeValid = true,
  cliAvailable = false,
  servicePortDisabled = false,
  totalRoutes = 0,
  passedRoutes = 0,
  expectedRouteCount = DEVTOOLS_EXPECTED_ROUTE_COUNT,
  failures = [],
  runtimeExceptions = [],
}) {
  if (!routeValid) return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'invalid-route' }
  if (!cliAvailable) {
    return {
      status: DEVTOOLS_LAYOUT_STATUS.SKIP,
      exitCode: required ? 1 : 0,
      reason: 'cli-missing',
    }
  }
  if (runtimeExceptions.length) return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'runtime-exception' }
  if (failures.length) return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'route-failure' }
  if (servicePortDisabled) {
    if (passedRoutes > 0) return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'incomplete-routes' }
    return {
      status: DEVTOOLS_LAYOUT_STATUS.SKIP,
      exitCode: required ? 1 : 0,
      reason: 'service-port-disabled',
    }
  }
  if (totalRoutes <= 0 || passedRoutes !== totalRoutes) {
    return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'incomplete-routes' }
  }
  if (required && (totalRoutes !== expectedRouteCount || passedRoutes !== expectedRouteCount)) {
    return { status: DEVTOOLS_LAYOUT_STATUS.FAIL, exitCode: 1, reason: 'required-route-count' }
  }
  return { status: DEVTOOLS_LAYOUT_STATUS.PASS, exitCode: 0, reason: 'passed' }
}
