import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { JSDOM } from 'jsdom'
import { describe, expect, it } from 'vitest'
import {
  assertCentered,
  assertInsideViewport,
  assertMinTouchTarget,
  assertNoOverlap,
  assertSameRow,
} from '../scripts/layout-assertions.mjs'

describe('mobile layout assertions', () => {
  it('accepts centered, in-bounds controls with adequate touch targets', () => {
    const centered = { left: 143.5, top: 48, width: 88, height: 44 }
    expect(() => assertInsideViewport(centered, 375, 'navigation title')).not.toThrow()
    expect(() => assertCentered(centered, 375, 2, 'navigation title')).not.toThrow()
    expect(() => assertMinTouchTarget(centered, 44, 'navigation action')).not.toThrow()
  })

  it('accepts same-row controls and content separated from navigation', () => {
    const chips = [
      { left: 16, top: 180, width: 60, height: 36 },
      { left: 84, top: 180, width: 60, height: 36 },
    ]
    expect(() => assertSameRow(chips, 2, 'transaction chips')).not.toThrow()
    expect(() => assertNoOverlap({ left: 16, top: 600, width: 343, height: 72 }, { left: 0, top: 700, width: 375, height: 68 }, 12, 'weekly footer')).not.toThrow()
  })

  it('rejects horizontal overflow and undersized touch targets', () => {
    expect(() => assertInsideViewport({ left: 210, top: 0, width: 184, height: 56 }, 375, 'capture action')).toThrow(/capture action/)
    expect(() => assertMinTouchTarget({ left: 0, top: 0, width: 32, height: 44 }, 44, 'add transaction')).toThrow(/add transaction/)
  })
})

describe('native components with miniprogram-simulate', () => {
  it('renders the real state-panel component and exposes its live status', async () => {
    const dom = new JSDOM('<!doctype html><html><body></body></html>')
    Object.assign(globalThis, { window: dom.window, document: dom.window.document })
    Object.defineProperty(globalThis, 'navigator', { value: dom.window.navigator, configurable: true })
    const simulate = await import('miniprogram-simulate')
    const sourceRoot = path.resolve('miniprogram/components/state-panel')
    const targetRoot = fs.mkdtempSync(path.join(os.tmpdir(), 'mingzhang-component-'))
    const source = fs.readFileSync(path.join(sourceRoot, 'index.ts'), 'utf8')
    fs.writeFileSync(path.join(targetRoot, 'index.js'), source)
    for (const extension of ['json', 'wxml', 'less']) fs.copyFileSync(path.join(sourceRoot, `index.${extension}`), path.join(targetRoot, `index.${extension}`))

    const id = simulate.load(path.join(targetRoot, 'index'), { less: true })
    const component = simulate.render(id, { state: 'error', title: '读取失败', message: '当前离线' })
    expect(component).toBeDefined()
    expect(component.toJSON().children[0].attrs).toEqual(expect.arrayContaining([expect.objectContaining({ name: 'ariaLive', value: 'polite' })]))
  })
})
