interface Point { time: number; y: number }
interface Motion { offset: number; speed: number; height: number; grab: number; history: Point[]; timer?: ReturnType<typeof setTimeout> }
const motions = new WeakMap<object, Motion>()
function motion(target: object) {
  let state = motions.get(target)
  if (!state) {
    state = { offset: 0, speed: 0, height: 0, grab: 0, history: [] }
    motions.set(target, state)
  }
  return state
}

Component({
  properties: {
    title: String,
    show: { type: Boolean, value: false, observer(show: boolean) {
      const m = motion(this)
      if (m.timer) clearTimeout(m.timer)
      if (!show) { this.setData({ visible: false }); return }
      this.setData({ visible: true, opacity: 0, offset: wx.getSystemInfoSync().windowHeight }, () => {
        this.createSelectorQuery().select('.sheet').boundingClientRect(rect => {
          if (!rect || !this.data.show) return
          m.height = rect.height
          m.offset = m.height
          m.speed = 0
          this.spring(false)
        }).exec()
      })
    } },
  },
  data: { visible: false, opacity: 0, offset: 0 },
  lifetimes: { detached() {
    const m = motion(this)
    if (m.timer) clearTimeout(m.timer)
    motions.delete(this)
  } },
  methods: {
    noop() {},
    dismiss() { this.spring(true) },
    grab(e: WechatMiniprogram.TouchEvent) {
      const m = motion(this)
      if (m.timer) clearTimeout(m.timer)
      m.grab = e.touches[0].clientY - m.offset
      m.history = [{ time: e.timeStamp, y: m.offset }]
    },
    drag(e: WechatMiniprogram.TouchEvent) {
      const m = motion(this)
      if (!m.height) return
      const y = e.touches[0].clientY - m.grab
      m.offset = y < 0 ? y * .55 / (1 - y * .55 / m.height) : y
      m.history = m.history.filter(p => e.timeStamp - p.time < 95)
      m.history.push({ time: e.timeStamp, y: m.offset })
      this.renderOffset()
    },
    release(e: WechatMiniprogram.TouchEvent) {
      const m = motion(this)
      const start = m.history[0]
      m.speed = start ? (m.offset - start.y) * 1000 / Math.max(12, e.timeStamp - start.time) : 0
      this.spring(m.offset + m.speed * .499 > m.height * .48)
    },
    cancel() { motion(this).speed = 0; this.spring(false) },
    renderOffset() {
      const m = motion(this)
      this.setData({ offset: Math.round(m.offset * 10) / 10, opacity: Math.max(0, Math.min(1, 1 - m.offset / (m.height || 1))) })
    },
    spring(close: boolean) {
      const m = motion(this)
      if (m.timer) clearTimeout(m.timer)
      const target = close ? m.height : 0
      const damping = Math.abs(m.speed) > 80 ? .85 : 1
      let last = Date.now()
      const frame = () => {
        if (!this.data.visible) return
        const now = Date.now()
        const dt = Math.min(.032, (now - last) / 1000) / 4
        last = now
        for (let i = 0; i < 4; i++) {
          m.speed += ((target - m.offset) * 484 - 44 * damping * m.speed) * dt
          m.offset += m.speed * dt
        }
        if (Math.abs(target - m.offset) < .5 && Math.abs(m.speed) < 10) {
          m.offset = target
          m.speed = 0
          this.renderOffset()
          if (close) this.triggerEvent('close')
        } else {
          this.renderOffset()
          m.timer = setTimeout(frame, 16)
        }
      }
      frame()
    },
  },
})
