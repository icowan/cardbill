// The native menu button sets the usable header height, including on Android.
export function navigationLayout() {
  const info = wx.getSystemInfoSync()
  const menu = wx.getMenuButtonBoundingClientRect()
  const top = info.statusBarHeight || info.safeArea?.top || 0
  const height = Math.max(44, menu.height + 2 * Math.max(0, menu.top - top))
  const right = menu.left > 0 ? info.windowWidth - menu.left + 6 : 100
  return { top, height: top + height, right, dark: info.theme === 'dark' }
}
