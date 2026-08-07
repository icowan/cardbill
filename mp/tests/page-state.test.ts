import fs from 'node:fs'
import path from 'node:path'
import { describe, expect, it } from 'vitest'

const pageRoot = path.resolve('miniprogram/flows/pages')
const readPage = (page: string, extension: string) => fs.readFileSync(path.join(pageRoot, page, `index.${extension}`), 'utf8')
const readRootPage = (page: string, extension: string) => fs.readFileSync(path.resolve('miniprogram/pages', page, `index.${extension}`), 'utf8')

describe('二期页面状态', () => {
  it('账户规则可持久化且贷款管理有真实空状态', () => {
    const markup = readPage('account', 'wxml')
    const source = readPage('account', 'ts')

    expect(markup).toContain('checked="{{account.includeInNetWorth}}"')
    expect(markup).toContain('bindchange="toggleNetWorth"')
    expect(markup).not.toContain('账单日提醒')
    expect(markup).toContain("view === 'loan-edit'")
    expect(markup).toContain('还没有贷款记录')
    expect(source).toContain('gateway.accounts.updateRules')
  })

  it('从设置页隐藏 Pro，并按能力开放规则、隐私和导出', () => {
    const markup = readPage('settings', 'wxml')
    const source = readPage('settings', 'ts')

    expect(markup).not.toContain('明账 Pro')
    expect(markup).not.toContain('data-route="/flows/pages/pro/index"')
    expect(markup).toContain('capabilities.rules')
    expect(markup).toContain('capabilities.recurring')
    expect(markup).toContain('capabilities.privacy')
    expect(markup).toContain('capabilities.dataExport')
    expect(markup).toContain('/flows/pages/privacy/index')
    expect(markup).toContain('/flows/pages/export/index')
    expect(source).not.toContain('orders')
    expect(source).not.toContain('refund')
  })

  it('周期规则编辑器正确闭合启用开关标签', () => {
    const markup = readPage('rules', 'wxml')

    expect(markup).toContain('bindchange="changeRecurringEnabled" color="#176b4d"></switch></label><view class="editor-hint">')
  })

  it('不渲染 Pro 套餐、支付或退款按钮', () => {
    const markup = readPage('pro', 'wxml')
    const source = readPage('pro', 'ts')

    expect(markup).toContain('明账 Pro 暂未开放')
    expect(markup).toContain('套餐、支付、订单和退款')
    expect(markup).not.toContain('<button')
    expect(markup).not.toContain('30 天')
    expect(markup).not.toContain('365 天')
    expect(source).not.toContain('orders')
    expect(source).not.toContain('refund')
  })

  it('识别入口按能力 gating，手动记账仍保留', () => {
    const markup = readPage('capture', 'wxml')
    const source = readPage('capture', 'ts')

    expect(markup).toContain('凭证识别暂不可用')
    expect(markup).toContain('wx:if="{{recognitionEnabled}}"')
    expect(markup).toContain('bindtap="chooseImage"')
    expect(markup).toContain('bindtap="chooseChatFile"')
    expect(markup).toContain('bindtap="paste"')
    expect(markup).toContain('bindtap="showManual"')
    expect(source).toContain('async paste()')
    expect(source).not.toContain("if (query.mode === 'review') void this.start('screenshot')")
  })

  it('预算和记账分类优先选择现有项，并允许新增分类', () => {
    const reportMarkup = readPage('report', 'wxml')
    const reportSource = readPage('report', 'ts')
    const captureMarkup = readPage('capture', 'wxml')
    const captureSource = readPage('capture', 'ts')
    const recordMarkup = readPage('record', 'wxml')

    expect(reportMarkup).toContain('bindchange="changeBudgetCategory"')
    expect(reportMarkup).toContain('wx:if="{{addingBudgetCategory}}"')
    expect(reportSource).toContain('gateway.categories.create')
    expect(captureMarkup).toContain('bindchange="changeManualCategory"')
    expect(captureMarkup).toContain('wx:if="{{addingManualCategory}}"')
    expect(captureSource).toContain('gateway.categories.create')
    expect(captureMarkup).toContain('账户或分类读取失败')
    expect(captureSource).toContain('loadingCapabilities')
    expect(recordMarkup).toContain('bindchange="changeCategory"')
    expect(recordMarkup).toContain('statusText')
    expect(recordMarkup).toContain('categoryRequired')
  })

  it('储蓄目标使用独立字段保存，预算操作区限制按钮宽度', () => {
    const reportMarkup = readPage('report', 'wxml')
    const reportSource = readPage('report', 'ts')
    const reportStyles = readPage('report', 'less')

    expect(reportMarkup).toContain('goalEditorOpen')
    expect(reportMarkup).toContain('bindinput="inputGoalName"')
    expect(reportMarkup).toContain('bindinput="inputGoalTarget"')
    expect(reportMarkup).toContain('bindtap="saveGoal"')
    expect(reportSource).toContain('gateway.goals.save')
    expect(reportSource).not.toContain('wx.showModal')
    expect(reportStyles).toContain('.budget-editor__actions > button,.goal-editor__actions > button')
  })

  it('流水刷新保留已有列表，时间线按日期组织事件', () => {
    const transactionSource = readRootPage('transactions', 'ts')
    const transactionMarkup = readRootPage('transactions', 'wxml')
    const timelineMarkup = readPage('account', 'wxml')
    const timelineSource = readPage('account', 'ts')

    expect(transactionSource).toContain("const showInitialLoading = active !== 'all' || !this.data.items.length")
    expect(transactionMarkup).toContain('transaction__main')
    expect(transactionMarkup).toContain('item.statusText')
    expect(transactionSource).toContain('gateway.transactions.list({ cursor })')
    expect(transactionMarkup).toContain('继续加载')
    expect(transactionMarkup).toContain('refreshError')
    expect(timelineSource).toContain('timelineGroups')
    expect(timelineMarkup).toContain('timeline-day')
    expect(timelineMarkup).toContain('item.timingText')
  })
})
