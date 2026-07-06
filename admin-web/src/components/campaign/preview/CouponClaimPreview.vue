<template>
  <div class="coupon-preview">
    <div class="coupon-cards">
      <div v-for="i in Math.min(coupon_ids.length || 1, 3)" :key="i" class="mini-coupon">
        <span>¥100</span>
      </div>
    </div>
    <span class="coupon-count">{{ coupon_ids.length || 0 }} 张优惠券</span>
  </div>
</template>

<script setup>
defineProps({
  coupon_ids: { type: Array, default: () => [] },
  layout: { type: String, default: 'horizontal' }
})
</script>

<style scoped>
.coupon-preview { display: flex; align-items: center; gap: 8px; }
.coupon-cards { display: flex; gap: 4px; }
.mini-coupon {
  padding: 4px 8px;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  color: #fff;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 600;
}
.coupon-count { font-size: 12px; color: #666; }
</style>
