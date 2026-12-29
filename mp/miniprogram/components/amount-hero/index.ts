import { navigationLayout } from '../../utils/navigation'

Component({
  properties: {
    label: { type: String, value: '本月可安排' },
    amount: String, detail: String, hiddenAmount: Boolean,
    scenic: { type: String, value: 'dawn' },
    status: { type: String, value: 'ready' },
  },
  data: { top: 90, integer: '', decimal: '', symbol: '' },
  observers: {
    amount(value: string) {
      const [integer, decimal] = value.replace(/^-?¥/, '').split('.')
      this.setData({ integer, decimal: decimal ? '.'+decimal : '', symbol: value.includes('¥') ? (value.startsWith('-') ? '−¥' : '¥') : '' })
    },
  },
  lifetimes: { attached() { this.measure() } },
  pageLifetimes: { resize() { this.measure() } },
  methods: {
    measure() { this.setData({ top: navigationLayout().height }) },
    explain() { if (this.data.scenic === 'dawn' || this.data.detail) this.triggerEvent('explain') },
    privacy() { this.triggerEvent('privacy') },
  },
})
