Component({
  options: {
    multipleSlots: true,
  },
  properties: {
    extClass: { type: String, value: '' },
    title: { type: String, value: '' },
    background: { type: String, value: '' },
    color: { type: String, value: '' },
    back: { type: Boolean, value: true },
    loading: { type: Boolean, value: false },
    homeButton: { type: Boolean, value: false },
    animated: { type: Boolean, value: true },
    show: { type: Boolean, value: true, observer: '_showChange' },
    delta: { type: Number, value: 1 },
    rightIcon: { type: String, value: '' },
  },
  data: {
    displayStyle: '',
    barStyle: '',
    sideStyle: '',
    actionStyle: '',
  },
  lifetimes: {
    attached() {
      const system = wx.getSystemInfoSync()
      const capsule = wx.getMenuButtonBoundingClientRect()
      const statusBarHeight = system.statusBarHeight ?? system.safeArea?.top ?? 0
      const navigationHeight = Math.max(44, capsule.height + Math.max(0, capsule.top - statusBarHeight) * 2)
      const sideWidth = Math.max(44, system.windowWidth - capsule.left)
      this.setData({
        barStyle: `height: ${statusBarHeight + navigationHeight}px; padding-top: ${statusBarHeight}px`,
        sideStyle: `width: ${sideWidth}px`,
        actionStyle: `right: ${sideWidth + 8}px; top: ${statusBarHeight + (navigationHeight - 44) / 2}px`,
      })
    },
  },
  methods: {
    _showChange(show: boolean) {
      const displayStyle = this.data.animated
        ? `opacity: ${show ? '1' : '0'}; transition: opacity 0.5s;`
        : `display: ${show ? '' : 'none'}`
      this.setData({ displayStyle })
    },
    back() {
      if (this.data.delta) wx.navigateBack({ delta: this.data.delta })
      this.triggerEvent('back', { delta: this.data.delta }, {})
    },
    rightAction() {
      this.triggerEvent('rightaction', {}, {})
    },
  },
})
