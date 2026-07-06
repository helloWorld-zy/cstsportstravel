<template>
  <view class="booking-page">
    <!-- Step Indicator -->
    <view class="steps">
      <view
        v-for="(step, i) in steps"
        :key="i"
        class="step"
        :class="{ active: currentStep === i, done: currentStep > i }"
      >
        <view class="step-num">
          <text>{{ currentStep > i ? '✓' : i + 1 }}</text>
        </view>
        <text class="step-label">{{ step }}</text>
      </view>
    </view>

    <!-- Step 1: Cabin Selection -->
    <view v-if="currentStep === 0" class="step-content">
      <text class="step-title">选择舱房类型</text>
      <view v-for="cat in cabinCategories" :key="cat.code" class="cabin-group">
        <text class="group-title">{{ cat.name_cn }}</text>
        <view
          v-for="st in cat.sub_types"
          :key="st.sub_type_code"
          class="cabin-card"
          :class="{ selected: selectedCabin?.id === st.id }"
          @tap="onCabinSelect(st)"
        >
          <view class="cabin-header">
            <text class="cabin-name">{{ st.sub_type_name_cn }}</text>
            <text class="cabin-code">{{ st.sub_type_code }}</text>
          </view>
          <view class="cabin-specs">
            <text class="spec">{{ st.area_sqm }}m²</text>
            <text class="spec">{{ viewTypeLabel(st.view_type) }}</text>
            <text class="spec">{{ st.max_occupancy }}人</text>
          </view>
          <view class="cabin-price">
            <text class="price-from">起 {{ st.price_from_display }}/人</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Step 2: Guest Information -->
    <view v-if="currentStep === 1" class="step-content">
      <text class="step-title">出游人信息</text>
      <view
        v-for="(guest, i) in form.guests"
        :key="i"
        class="guest-form"
      >
        <text class="guest-heading">
          {{ i === 0 ? '主要预订人' : `第${i + 1}位出游人` }}
        </text>
        <view class="form-item">
          <text class="form-label">中文姓名 *</text>
          <input
            class="form-input"
            v-model="guest.name_cn"
            placeholder="请输入中文姓名"
          />
        </view>
        <view class="form-item">
          <text class="form-label">拼音 *</text>
          <input
            class="form-input"
            v-model="guest.name_pinyin"
            placeholder="护照拼音"
          />
        </view>
        <view class="form-item">
          <text class="form-label">护照号码 *</text>
          <input
            class="form-input"
            v-model="guest.passport_number"
            placeholder="护照号码"
          />
        </view>
        <view class="form-item">
          <text class="form-label">出生日期 *</text>
          <picker mode="date" @change="(e: any) => guest.birth_date = e.detail.value">
            <view class="form-input picker-display">
              <text :class="{ placeholder: !guest.birth_date }">
                {{ guest.birth_date || '选择日期' }}
              </text>
            </view>
          </picker>
        </view>
        <view class="form-item">
          <text class="form-label">护照有效期 *</text>
          <picker mode="date" @change="(e: any) => guest.passport_expiry = e.detail.value">
            <view class="form-input picker-display">
              <text :class="{ placeholder: !guest.passport_expiry }">
                {{ guest.passport_expiry || '选择日期' }}
              </text>
            </view>
          </picker>
        </view>
        <view class="form-item">
          <text class="form-label">国籍</text>
          <input
            class="form-input"
            v-model="guest.nationality"
            placeholder="国籍（选填）"
          />
        </view>
      </view>

      <!-- Emergency Contact -->
      <view class="emergency-section">
        <text class="guest-heading">紧急联系人</text>
        <text class="hint">紧急联系人不能是同行出游人</text>
        <view class="form-item">
          <text class="form-label">姓名 *</text>
          <input
            class="form-input"
            v-model="form.emergency_contact"
            placeholder="紧急联系人姓名"
          />
        </view>
        <view class="form-item">
          <text class="form-label">电话 *</text>
          <input
            class="form-input"
            v-model="form.emergency_phone"
            placeholder="紧急联系人电话"
            type="number"
          />
        </view>
      </view>
    </view>

    <!-- Step 3: Add-on Services -->
    <view v-if="currentStep === 2" class="step-content">
      <text class="step-title">附加服务</text>
      <view v-if="addons.length === 0" class="empty-inline">
        <text>暂无可用附加服务</text>
      </view>
      <view v-else class="addon-list">
        <view
          v-for="addon in addons"
          :key="addon.id"
          class="addon-item"
          :class="{ selected: form.addon_ids.includes(addon.id) }"
          @tap="toggleAddon(addon.id)"
        >
          <view class="addon-check">
            <text>{{ form.addon_ids.includes(addon.id) ? '✓' : '' }}</text>
          </view>
          <view class="addon-info">
            <text class="addon-name">{{ addon.name_cn }}</text>
            <text v-if="addon.description" class="addon-desc">{{ addon.description }}</text>
          </view>
          <text class="addon-price">{{ formatCents(addon.price_cents) }}</text>
        </view>
      </view>
    </view>

    <!-- Step 4: Confirm Order -->
    <view v-if="currentStep === 3" class="step-content">
      <text class="step-title">确认订单</text>

      <!-- Order Summary -->
      <view class="summary-card">
        <text class="summary-heading">航次信息</text>
        <text class="summary-text">
          {{ sailing?.route_name }} | {{ sailing?.departure_date }}出发
        </text>
      </view>

      <view class="summary-card">
        <text class="summary-heading">舱房类型</text>
        <text class="summary-text">
          {{ selectedCabin?.sub_type_name_cn || '未选择' }}
        </text>
      </view>

      <view class="summary-card">
        <text class="summary-heading">出游人</text>
        <view v-for="(g, i) in form.guests" :key="i" class="guest-summary">
          <text>{{ g.name_cn }} {{ g.passport_number ? `(${g.passport_number})` : '' }}</text>
        </view>
      </view>

      <view class="summary-card">
        <text class="summary-heading">紧急联系人</text>
        <text class="summary-text">
          {{ form.emergency_contact }} {{ form.emergency_phone }}
        </text>
      </view>

      <!-- Price Breakdown -->
      <view v-if="priceResult" class="price-card">
        <text class="summary-heading">费用明细</text>
        <view v-for="g in priceResult.guests" :key="g.ordinal" class="price-row">
          <text class="price-label">
            第{{ g.ordinal }}位{{ g.age_range_label ? `(${g.age_range_label})` : '' }}
          </text>
          <text class="price-amount">
            {{ formatCents(g.price_cents + g.tax_cents + g.service_fee_cents) }}
          </text>
        </view>
        <view v-if="addonsTotal > 0" class="price-row">
          <text class="price-label">附加服务</text>
          <text class="price-amount">{{ formatCents(addonsTotal) }}</text>
        </view>
        <view class="price-divider" />
        <view class="price-total-row">
          <text class="total-label">应付总额</text>
          <text class="total-amount">{{ formatCents(totalCents) }}</text>
        </view>
      </view>

      <!-- Policy Agreement -->
      <view class="policy-row" @tap="form.agree_to_policy = !form.agree_to_policy">
        <view class="policy-check">
          <text>{{ form.agree_to_policy ? '✓' : '' }}</text>
        </view>
        <text class="policy-text">我已阅读并同意《退改政策》</text>
      </view>
    </view>

    <!-- Navigation Buttons -->
    <view class="nav-bar">
      <view v-if="currentStep > 0" class="btn-prev" @tap="prevStep">
        <text>上一步</text>
      </view>
      <view
        v-if="currentStep < 3"
        class="btn-next"
        @tap="nextStep"
      >
        <text>下一步</text>
      </view>
      <view
        v-if="currentStep === 3"
        class="btn-submit"
        :class="{ disabled: !form.agree_to_policy }"
        @tap="submitOrder"
      >
        <text>确认支付</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import {
  getSailingDetail,
  getCabinComparison,
  calculatePrice,
  getAddons,
  createCruiseOrder,
} from '../../api/cruise'
import type {
  SailingDetail,
  CabinCategory,
  CabinSubType,
  PriceCalculationResponse,
  AddonService,
  GuestInfo,
} from '../../shared/types/cruise'

// ----------------------------------------------------------------
// Constants
// ----------------------------------------------------------------
const steps = ['选择舱房', '出游人信息', '附加服务', '确认订单']

// ----------------------------------------------------------------
// State
// ----------------------------------------------------------------
const currentStep = ref(0)
const sailingId = ref(0)
const cabinId = ref(0)
const guestCountParam = ref(2)

const sailing = ref<SailingDetail | null>(null)
const cabinCategories = ref<CabinCategory[]>([])
const selectedCabin = ref<CabinSubType | null>(null)
const addons = ref<AddonService[]>([])
const priceResult = ref<PriceCalculationResponse | null>(null)

const form = reactive({
  guests: [] as GuestInfo[],
  addon_ids: [] as number[],
  emergency_contact: '',
  emergency_phone: '',
  agree_to_policy: false,
})

// ----------------------------------------------------------------
// Page params
// ----------------------------------------------------------------
const pages = getCurrentPages()
const page = pages[pages.length - 1] as any
const pageOptions = page?.$page?.options || page?.options || {}

// ----------------------------------------------------------------
// Computed
// ----------------------------------------------------------------
const addonsTotal = computed(() => {
  return addons.value
    .filter((a) => form.addon_ids.includes(a.id))
    .reduce((sum, a) => sum + a.price_cents, 0)
})

const totalCents = computed(() => {
  return (priceResult.value?.total_cents || 0) + addonsTotal.value
})

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------
const viewTypeLabel = (vt: string) => {
  const map: Record<string, string> = {
    none: '无窗',
    window: '海景窗',
    balcony: '阳台',
    panoramic: '全景',
  }
  return map[vt] || vt
}

const formatCents = (cents: number) => `¥${(cents / 100).toFixed(2)}`

// ----------------------------------------------------------------
// Data fetching
// ----------------------------------------------------------------
const fetchSailing = async () => {
  try {
    sailing.value = await getSailingDetail(sailingId.value)
  } catch (e) {
    console.error('[booking] fetch sailing error', e)
  }
}

const fetchCabins = async () => {
  try {
    const res = await getCabinComparison(sailingId.value)
    cabinCategories.value = res?.categories || []

    // Pre-select cabin if passed from previous page
    if (cabinId.value) {
      for (const cat of cabinCategories.value) {
        const found = cat.sub_types.find((st) => st.id === cabinId.value)
        if (found) {
          selectedCabin.value = found
          break
        }
      }
    }
  } catch (e) {
    console.error('[booking] fetch cabins error', e)
  }
}

const fetchAddons = async () => {
  try {
    addons.value = await getAddons(sailingId.value)
  } catch {
    addons.value = []
  }
}

const recalculatePrice = async () => {
  if (!selectedCabin.value) return
  try {
    const guests = form.guests.map((_, i) => ({ ordinal: i + 1 }))
    priceResult.value = await calculatePrice(sailingId.value, {
      cabin_category_id: selectedCabin.value.id,
      guests,
    })
  } catch (e) {
    console.error('[booking] price calc error', e)
  }
}

// ----------------------------------------------------------------
// Interactions
// ----------------------------------------------------------------
const onCabinSelect = (st: CabinSubType) => {
  selectedCabin.value = st
}

const toggleAddon = (id: number) => {
  const idx = form.addon_ids.indexOf(id)
  if (idx >= 0) {
    form.addon_ids.splice(idx, 1)
  } else {
    form.addon_ids.push(id)
  }
}

// ----------------------------------------------------------------
// Step navigation
// ----------------------------------------------------------------
const nextStep = async () => {
  if (currentStep.value === 0) {
    if (!selectedCabin.value) {
      uni.showToast({ title: '请先选择舱房类型', icon: 'none' })
      return
    }
    // Initialize guests based on guest count
    const count = guestCountParam.value
    form.guests = Array.from({ length: count }, () => ({
      name_cn: '',
      name_pinyin: '',
      passport_number: '',
      birth_date: '',
      passport_expiry: '',
      nationality: '',
      is_primary_booker: false,
    }))
    if (form.guests.length > 0) {
      form.guests[0].is_primary_booker = true
    }
    await recalculatePrice()
  }

  if (currentStep.value === 1) {
    // Validate primary booker
    const primary = form.guests[0]
    if (!primary?.name_cn || !primary?.passport_number) {
      uni.showToast({ title: '请填写主要预订人信息', icon: 'none' })
      return
    }
    if (!form.emergency_contact || !form.emergency_phone) {
      uni.showToast({ title: '请填写紧急联系人', icon: 'none' })
      return
    }
  }

  currentStep.value++
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

// ----------------------------------------------------------------
// Submit order
// ----------------------------------------------------------------
const submitOrder = async () => {
  if (!form.agree_to_policy) {
    uni.showToast({ title: '请先同意退改政策', icon: 'none' })
    return
  }

  uni.showLoading({ title: '提交中...' })
  try {
    const result = await createCruiseOrder({
      sailing_id: sailingId.value,
      cabin_category_id: selectedCabin.value?.id || 0,
      guests: form.guests,
      addon_ids: form.addon_ids,
      emergency_contact: form.emergency_contact,
      emergency_phone: form.emergency_phone,
      agree_to_policy: form.agree_to_policy,
    })

    uni.hideLoading()
    uni.showModal({
      title: '订单创建成功',
      content: `订单号: ${result.order_id}`,
      showCancel: false,
      success: () => {
        uni.navigateTo({
          url: `/pages/orders/detail?order_id=${result.order_id}`,
        })
      },
    })
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({
      title: e?.message || '订单创建失败',
      icon: 'none',
    })
  }
}

// ----------------------------------------------------------------
// Init
// ----------------------------------------------------------------
onMounted(async () => {
  sailingId.value = Number(pageOptions.sailing_id) || 0
  cabinId.value = Number(pageOptions.cabin_id) || 0
  guestCountParam.value = Number(pageOptions.guests) || 2

  if (!sailingId.value) {
    uni.showToast({ title: '参数错误', icon: 'none' })
    return
  }

  await Promise.all([fetchSailing(), fetchCabins(), fetchAddons()])
})
</script>

<style scoped>
.booking-page {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: 140rpx;
}

/* Steps indicator */
.steps {
  display: flex;
  justify-content: center;
  gap: 24rpx;
  background: #fff;
  padding: 30rpx 20rpx;
  border-bottom: 1rpx solid #eee;
}
.step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  opacity: 0.4;
}
.step.active, .step.done {
  opacity: 1;
}
.step-num {
  width: 48rpx;
  height: 48rpx;
  border-radius: 50%;
  border: 2rpx solid #ddd;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24rpx;
  color: #999;
}
.step.active .step-num {
  background: #0e7490;
  border-color: #0e7490;
  color: #fff;
}
.step.done .step-num {
  background: #22c55e;
  border-color: #22c55e;
  color: #fff;
}
.step-label {
  font-size: 22rpx;
  color: #999;
}
.step.active .step-label {
  color: #0e7490;
  font-weight: 600;
}
.step.done .step-label {
  color: #22c55e;
}

/* Step content */
.step-content {
  padding: 24rpx;
}
.step-title {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 24rpx;
}

/* Cabin cards */
.cabin-group {
  margin-bottom: 24rpx;
}
.group-title {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 16rpx;
  padding-bottom: 8rpx;
  border-bottom: 2rpx solid #0e7490;
}
.cabin-card {
  background: #fff;
  border: 2rpx solid #eef0f5;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}
.cabin-card.selected {
  border-color: #0e7490;
  background: #e6f7f9;
}
.cabin-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.cabin-name {
  font-size: 30rpx;
  font-weight: 500;
  color: #333;
}
.cabin-code {
  font-size: 22rpx;
  color: #999;
  background: #f0f2f5;
  padding: 4rpx 12rpx;
  border-radius: 6rpx;
}
.cabin-specs {
  display: flex;
  gap: 24rpx;
  margin-top: 12rpx;
}
.spec {
  font-size: 24rpx;
  color: #666;
}
.cabin-price {
  margin-top: 12rpx;
}
.price-from {
  font-size: 28rpx;
  color: #dc2626;
  font-weight: 600;
}

/* Guest form */
.guest-form {
  background: #fff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 20rpx;
}
.guest-heading {
  display: block;
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 20rpx;
}
.form-item {
  margin-bottom: 20rpx;
}
.form-label {
  display: block;
  font-size: 24rpx;
  color: #666;
  margin-bottom: 8rpx;
}
.form-input {
  width: 100%;
  padding: 16rpx 20rpx;
  border: 1rpx solid #ddd;
  border-radius: 8rpx;
  font-size: 28rpx;
  color: #333;
  box-sizing: border-box;
}
.picker-display {
  display: flex;
  align-items: center;
  min-height: 40rpx;
}
.placeholder {
  color: #999;
}

/* Emergency section */
.emergency-section {
  background: #fff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-top: 20rpx;
}
.hint {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-bottom: 16rpx;
}

/* Add-on services */
.addon-list {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}
.addon-item {
  display: flex;
  align-items: center;
  gap: 16rpx;
  padding: 24rpx;
  background: #fff;
  border: 2rpx solid #eef0f5;
  border-radius: 12rpx;
}
.addon-item.selected {
  border-color: #0e7490;
  background: #e6f7f9;
}
.addon-check {
  width: 40rpx;
  height: 40rpx;
  border: 2rpx solid #ddd;
  border-radius: 8rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.addon-item.selected .addon-check {
  background: #0e7490;
  border-color: #0e7490;
}
.addon-check text {
  font-size: 24rpx;
  color: #fff;
}
.addon-info {
  flex: 1;
}
.addon-name {
  display: block;
  font-size: 28rpx;
  font-weight: 500;
  color: #333;
}
.addon-desc {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}
.addon-price {
  font-size: 28rpx;
  font-weight: 600;
  color: #dc2626;
  flex-shrink: 0;
}

/* Summary cards */
.summary-card {
  background: #fff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}
.summary-heading {
  display: block;
  font-size: 26rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 12rpx;
}
.summary-text {
  font-size: 28rpx;
  color: #666;
}
.guest-summary {
  padding: 4rpx 0;
}
.guest-summary text {
  font-size: 26rpx;
  color: #666;
}

/* Price card */
.price-card {
  background: #fff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}
.price-row {
  display: flex;
  justify-content: space-between;
  padding: 8rpx 0;
}
.price-label {
  font-size: 26rpx;
  color: #666;
}
.price-amount {
  font-size: 26rpx;
  color: #333;
  font-weight: 500;
}
.price-divider {
  height: 1rpx;
  background: #eef0f5;
  margin: 12rpx 0;
}
.price-total-row {
  display: flex;
  justify-content: space-between;
}
.total-label {
  font-size: 30rpx;
  font-weight: 600;
  color: #1a1a2e;
}
.total-amount {
  font-size: 36rpx;
  font-weight: 700;
  color: #dc2626;
}

/* Policy agreement */
.policy-row {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 24rpx 0;
}
.policy-check {
  width: 36rpx;
  height: 36rpx;
  border: 2rpx solid #ddd;
  border-radius: 6rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}
.form.agree_to_policy .policy-check,
.policy-row .policy-check {
  border-color: #0e7490;
}
.policy-check text {
  font-size: 22rpx;
  color: #0e7490;
}
.policy-text {
  font-size: 26rpx;
  color: #666;
}

/* Navigation bar */
.nav-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  gap: 16rpx;
  background: #fff;
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  box-shadow: 0 -4rpx 20rpx rgba(0, 0, 0, 0.06);
  z-index: 100;
}
.btn-prev {
  flex: 1;
  padding: 24rpx;
  text-align: center;
  border: 1rpx solid #ddd;
  border-radius: 12rpx;
  background: #fff;
}
.btn-prev text {
  font-size: 28rpx;
  color: #666;
}
.btn-next, .btn-submit {
  flex: 2;
  padding: 24rpx;
  text-align: center;
  border-radius: 12rpx;
}
.btn-next {
  background: #0e7490;
}
.btn-next text {
  font-size: 28rpx;
  color: #fff;
  font-weight: 600;
}
.btn-submit {
  background: #ff6b35;
}
.btn-submit text {
  font-size: 28rpx;
  color: #fff;
  font-weight: 600;
}
.btn-submit.disabled {
  background: #ccc;
}

/* Empty state */
.empty-inline {
  text-align: center;
  padding: 60rpx 0;
  color: #999;
  font-size: 26rpx;
}
</style>
