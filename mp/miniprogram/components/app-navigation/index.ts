import { navigationLayout } from '../../utils/navigation'

Component({
  options: { multipleSlots: true },
  properties: {
    title: String, extClass: String, background: String, color: String,
    back: { type: Boolean, value: true },
    delta: { type: Number, value: 1 },
    scenic: String, transparent: Boolean, bookName: String,
    actionIcon: String, rightIcon: String, actionLabel: String,
  },
  data: { top: 0, height: 0, right: 100, dark: false, scrolled: false },
  lifetimes: {
    attached() {
      this.layout()
      wx.onThemeChange?.(this.layout)
    },
    detached() { wx.offThemeChange?.(this.layout) },
  },
  pageLifetimes: { show() { this.layout() }, resize() { this.layout() } },
  methods: {
    layout() {
      this.setData(navigationLayout())
      this.statusBar()
    },
    setScrolled(scrolled: boolean) {
      if (this.data.scrolled !== scrolled) { this.setData({ scrolled }); this.statusBar() }
    },
    statusBar() {
      const lightText = this.data.dark || (this.data.scenic === 'dusk' && !this.data.scrolled)
      wx.setNavigationBarColor({ frontColor: lightText ? '#ffffff' : '#000000', backgroundColor: lightText ? '#141417' : '#f6f6f8' })
    },
    back() {
      if (getCurrentPages().length > 1) wx.navigateBack({ delta: this.data.delta })
      else wx.switchTab({ url: '/pages/today/index' })
      this.triggerEvent('back')
    },
    rightAction() { this.triggerEvent('rightaction') },
    selectBook() { this.triggerEvent('book') },
  },
})
