<template>
  <div class="price-calculator">
    <h3>费用明细</h3>
    <div class="price-breakdown">
      <div v-for="guest in result.guests" :key="guest.ordinal" class="guest-price">
        <span class="guest-label">第{{ guest.ordinal }}位{{ guest.age_range_label ? `(${guest.age_range_label})` : '' }}</span>
        <span class="guest-amount">{{ formatCents(guest.price_cents + guest.tax_cents + guest.service_fee_cents) }}</span>
      </div>
      <div v-if="addonsTotal > 0" class="addons-price">
        <span>附加服务</span>
        <span>{{ formatCents(addonsTotal) }}</span>
      </div>
      <div class="price-divider" />
      <div class="total-price">
        <span>总计</span>
        <span class="total-amount">{{ result.total_display }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface GuestPriceResult {
  ordinal: number
  price_cents: number
  tax_cents: number
  service_fee_cents: number
  age_range_label?: string | null
}

interface PriceResult {
  cabin_category_id: number
  guests: GuestPriceResult[]
  total_cents: number
  total_display: string
}

const props = defineProps<{ result: PriceResult; addonsTotal?: number }>()

const formatCents = (cents: number) => {
  return `¥${(cents / 100).toFixed(2)}`
}
</script>

<style scoped>
.price-calculator { background: #fff; border-radius: 12px; padding: 1.5rem; margin-top: 1rem; }
.price-calculator h3 { font-size: 1.1rem; color: #1a1a2e; margin-bottom: 1rem; }
.price-breakdown { display: flex; flex-direction: column; gap: 0.75rem; }
.guest-price, .addons-price { display: flex; justify-content: space-between; font-size: 0.95rem; }
.guest-label { color: #666; }
.guest-amount { color: #333; font-weight: 500; }
.price-divider { height: 1px; background: #eef0f5; margin: 0.5rem 0; }
.total-price { display: flex; justify-content: space-between; font-size: 1.1rem; font-weight: 600; }
.total-amount { color: #ff6b35; font-size: 1.3rem; }
</style>
