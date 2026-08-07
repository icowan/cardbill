Component({
  properties: {
    state: { type: String, value: 'loading' },
    title: { type: String, value: '' },
    message: { type: String, value: '' },
    actionLabel: { type: String, value: '' },
  },
  methods: { act() { this.triggerEvent('action') } },
})
