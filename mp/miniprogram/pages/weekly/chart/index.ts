import { ringGradient, type distribution } from '../charts'

type Segment = ReturnType<typeof distribution>[number]

Component({
  options: { styleIsolation: 'apply-shared' },
  properties: {
    segments: { type: Array, value: [] as Segment[] },
    compact: Boolean,
    hiddenAmount: Boolean,
  },
  data: { selected: 0, hasRefund: false, gradient: '' },
  observers: {
    segments(segments: Segment[]) {
      this.setData({
        selected: Math.max(0, segments.findIndex(s => s.share > 0)),
        hasRefund: segments.some(s => s.amountFen < 0),
        gradient: ringGradient(segments),
      })
    },
  },
  methods: {
    selectSlice(event: WechatMiniprogram.TouchEvent) {
      const point = event.changedTouches[0]
      if (!point) return
      this.createSelectorQuery().select('#ring').boundingClientRect(rect => {
        if (!rect?.width) return
        const x = (point.clientX - rect.left) / rect.width - .5
        const y = (point.clientY - rect.top) / rect.height - .5
        const radius = Math.hypot(x, y)
        if (radius < .36 || radius > .5) return
        const fraction = (Math.atan2(x, -y) / (2 * Math.PI) + 1) % 1
        let end = 0
        const selected = (this.data.segments as Segment[]).findIndex(s => {
          end += s.share
          return s.share > 0 && fraction < end
        })
        if (selected >= 0) this.setData({ selected })
      }).exec()
    },
    choose(event: WechatMiniprogram.BaseEvent) {
      this.setData({ selected: Number(event.currentTarget.dataset.index) })
    },
  },
})
