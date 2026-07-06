<template>
  <div class="coupon-claim" :class="layout">
    <div v-if="loading" class="coupon-loading">加载中...</div>
    <div v-else-if="coupons.length === 0" class="coupon-empty">暂无可用优惠券</div>
    <div v-else class="coupon-list">
      <div
        v-for="coupon in coupons"
        :key="coupon.id"
        class="coupon-card"
        :class="{ claimed: coupon.claimed }"
      >
        <div class="coupon-left">
          <span class="coupon-amount">
            <span v-if="coupon.type === 'discount'">{{ (coupon.discount_rate * 10).toFixed(1) }}折</span>
            <span v-else>¥{{ coupon.discount_amount }}</span>
          </span>
          <span class="coupon-condition">
            {{ coupon.min_consumption > 0 ? `满${coupon.min_consumption}可用` : '无门槛' }}
          </span>
        </div>
        <div class="coupon-right">
          <span class="coupon-name">{{ coupon.coupon_name }}</span>
          <button
            class="claim-btn"
            :disabled="coupon.claimed"
            @click="claimCoupon(coupon)"
          >
            {{ coupon.claimed ? '已领取' : '立即领取' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const props = defineProps({
  coupon_ids: { type: Array, default: () => [] },
  layout: { type: String, default: 'horizontal' } // horizontal | vertical
})

const emit = defineEmits(['claim'])
const loading = ref(false)
const coupons = ref([])

const loadCoupons = async () => {
  if (!props.coupon_ids.length) return
  loading.value = true
  try {
    const resp = await fetch(`/api/v1/marketing/public/coupons?ids=${props.coupon_ids.join(',')}`)
    const data = await resp.json()
    coupons.value = (data.data || []).map(c => ({ ...c, claimed: false }))
  } catch (e) {
    console.error('Failed to load coupons:', e)
  } finally {
    loading.value = false
  }
}

const claimCoupon = async (coupon) => {
  try {
    const resp = await fetch(`/api/v1/coupons/${coupon.id}/claim`, { method: 'POST' })
    if (resp.ok) {
      coupon.claimed = true
      emit('claim', coupon)
    }
  } catch (e) {
    console.error('Failed to claim coupon:', e)
  }
}

onMounted(loadCoupons)
</script>

<style scoped>
.coupon-claim {
  padding: 8px 0;
}
.coupon-list {
  display: flex;
  gap: 12px;
  overflow-x: auto;
  padding: 4px 0;
}
.vertical .coupon-list {
  flex-direction: column;
}
.coupon-card {
  display: flex;
  min-width: 240px;
  border: 1px solid #ff4d4f;
  border-radius: 8px;
  overflow: hidden;
  background: #fff;
}
.vertical .coupon-card {
  min-width: auto;
}
.coupon-left {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 12px 16px;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  color: #fff;
  min-width: 80px;
}
.coupon-amount {
  font-size: 24px;
  font-weight: 700;
}
.coupon-condition {
  font-size: 11px;
  opacity: 0.9;
}
.coupon-right {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 12px 16px;
  flex: 1;
}
.coupon-name {
  font-size: 14px;
  color: #333;
  margin-bottom: 8px;
}
.claim-btn {
  padding: 4px 16px;
  border: 1px solid #ff4d4f;
  border-radius: 4px;
  background: #fff;
  color: #ff4d4f;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}
.claim-btn:hover:not(:disabled) {
  background: #ff4d4f;
  color: #fff;
}
.claim-btn:disabled {
  border-color: #d9d9d9;
  color: #999;
  cursor: not-allowed;
}
.coupon-card.claimed {
  opacity: 0.6;
}
.coupon-loading, .coupon-empty {
  text-align: center;
  padding: 20px;
  color: #999;
}
</style>
