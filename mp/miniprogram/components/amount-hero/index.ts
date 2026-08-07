Component({
  properties: {
    label: { type: String, value: '本月可安排' },
    amount: { type: String, value: '¥0.00' },
    detail: { type: String, value: '' },
    status: { type: String, value: 'ready' },
  },
  methods: { explain() { this.triggerEvent('explain') } },
})
