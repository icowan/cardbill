Component({
  properties: { hiddenAmount: Boolean, items: { type: Array, value: [] } },
  methods: { select(event: WechatMiniprogram.BaseEvent) { this.triggerEvent('select', { id: event.currentTarget.dataset.id as string }) } },
})
