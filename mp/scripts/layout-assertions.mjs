import assert from 'node:assert/strict'

const right = rect => rect.left + rect.width
const bottom = rect => rect.top + rect.height

export function assertInsideViewport(rect, viewportWidth, label = 'element') {
  assert.ok(rect.left >= 0, `${label} 左边界 ${rect.left}px 超出视口`)
  assert.ok(right(rect) <= viewportWidth, `${label} 右边界 ${right(rect)}px 超出 ${viewportWidth}px 视口`)
}

export function assertCentered(rect, viewportWidth, tolerance = 2, label = 'element') {
  const center = rect.left + rect.width / 2
  assert.ok(Math.abs(center - viewportWidth / 2) <= tolerance, `${label} 中心 ${center}px 未与视口中心 ${viewportWidth / 2}px 对齐`)
}

export function assertSameRow(rects, tolerance = 2, label = 'elements') {
  assert.ok(rects.length >= 2, `${label} 至少需要两个元素`)
  const top = rects[0].top
  for (const rect of rects.slice(1)) assert.ok(Math.abs(rect.top - top) <= tolerance, `${label} 未处于同一水平行`)
}

export function assertNoOverlap(contentRect, navigationRect, gap = 12, label = 'content') {
  assert.ok(bottom(contentRect) + gap <= navigationRect.top, `${label} 与底部导航重叠或间距小于 ${gap}px`)
}

export function assertMinTouchTarget(rect, minimum = 44, label = 'control') {
  assert.ok(rect.width >= minimum && rect.height >= minimum, `${label} 触摸区域 ${rect.width}×${rect.height}px 小于 ${minimum}×${minimum}px`)
}
