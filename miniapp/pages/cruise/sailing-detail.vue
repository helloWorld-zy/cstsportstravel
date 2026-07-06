<template>
  <view class="sailing-detail">
    <!-- Loading -->
    <view v-if="loading" class="loading">
      <view v-for="i in 4" :key="i" class="skeleton-block" />
    </view>

    <template v-else-if="sailing">
      <!-- Header -->
      <view class="header-section">
        <text class="route-name">{{ sailing.route_name }}</text>
        <view class="header-meta">
          <text class="meta-item">{{ sailing.ship_name_cn || '' }}</text>
          <text class="meta-item">{{ sailing.departure_date }} — {{ sailing.return_date }}</text>
          <text class="meta-item highlight">{{ sailing.duration_days }}天</text>
          <text class="meta-item">{{ sailing.departure_port }}出发</text>
        </view>
      </view>

      <!-- Route Map -->
      <view v-if="sailing.route_map_url" class="route-map">
        <image :src="sailing.route_map_url" mode="widthFix" class="map-image" />
      </view>

      <!-- Day-by-Day Timeline -->
      <view v-if="sailing.ports_of_call?.length" class="section">
        <text class="section-title">行程安排</text>
        <view class="timeline">
          <view
            v-for="(port, i) in sailing.ports_of_call"
            :key="i"
            class="timeline-item"
            :class="port.stop_type"
          >
            <view class="timeline-dot" />
            <view class="timeline-line" v-if="i < sailing.ports_of_call.length - 1" />
            <view class="timeline-content">
              <view class="timeline-header">
                <text class="day-label">Day {{ port.port_order }}</text>
                <text class="port-name">{{ port.port_name }}</text>
                <text v-if="port.country" class="country">{{ port.country }}</text>
              </view>
              <view v-if="port.stop_type === 'sea_day'" class="sea-day-badge">
                <text>🌊 海上航行日</text>
              </view>
              <view v-else-if="port.arrival_time || port.departure_time" class="time-info">
                <text v-if="port.arrival_time" class="time-item">
                  到港 {{ formatTime(port.arrival_time) }}
                </text>
                <text v-if="port.departure_time" class="time-item">
                  离港 {{ formatTime(port.departure_time) }}
                </text>
                <text v-if="port.stay_hours" class="stay-hours">
                  停留{{ port.stay_hours }}h
                </text>
              </view>
            </view>
          </view>
        </view>
      </view>

      <!-- Cabin Comparison -->
      <view class="section">
        <text class="section-title">选择舱房</text>
        <view v-if="!cabinCategories.length && cabinLoading" class="loading-inline">
          <text>加载舱房信息...</text>
        </view>
        <view v-else-if="!cabinCategories.length" class="empty-inline">
          <text>暂无可预订舱房</text>
        </view>
        <view v-for="cat in cabinCategories" :key="cat.code" class="cabin-group">
          <text class="group-title">{{ cat.name_cn }}</text>
          <view
            v-for="st in cat.sub_types"
            :key="st.sub_type_code"
            class="cabin-card"
            :class="{ selected: selectedSubType?.id === st.id }"
            @tap="selectSubType(st)"
          >
            <view class="cabin-header">
              <text class="cabin-name">{{ st.sub_type_name_cn }}</text>
              <text class="cabin-code">{{ st.sub_type_code }}</text>
            </view>
            <view class="cabin-specs">
              <view class="spec-item">
                <text class="spec-label">面积</text>
                <text class="spec-value">{{ st.area_sqm }}m²</text>
              </view>
              <view class="spec-item">
                <text class="spec-label">窗户</text>
                <text class="spec-value">{{ viewTypeLabel(st.view_type) }}</text>
              </view>
              <view class="spec-item">
                <text class="spec-label">容纳</text>
                <text class="spec-value">{{ st.max_occupancy }}人</text>
              </view>
              <view v-if="st.has_balcony" class="spec-item">
                <text class="spec-label">阳台</text>
                <text class="spec-value">{{ st.balcony_area_sqm || '-' }}m²</text>
              </view>
            </view>
            <view class="cabin-price">
              <text class="price-from-label">起</text>
              <text class="price-from-value">{{ st.price_from_display }}</text>
              <text class="price-from-unit">/人</text>
            </view>
            <view class="select-btn" @tap.stop="selectSubType(st)">
              <text>选择此舱型</text>
            </view>
          </view>
        </view>
      </view>

      <!-- Guest Count & Price -->
      <view v-if="selectedSubType" class="section guest-section">
        <text class="section-title">入住人数</text>
        <view class="guest-selector">
          <view
            v-for="n in selectedSubType.max_occupancy"
            :key="n"
            class="guest-btn"
            :class="{ active: guestCount === n }"
            @tap="setGuestCount(n)"
          >
            <text>{{ n }}人</text>
          </view>
        </view>

        <!-- Price Breakdown -->
        <view v-if="priceResult" class="price-card">
          <text class="price-title">费用明细</text>
          <view
            v-for="g in priceResult.guests"
            :key="g.ordinal"
            class="price-row"
          >
            <text class="price-label">
              第{{ g.ordinal }}位
              <text v-if="g.age_range_label">({{ g.age_range_label }})</text>
            </text>
            <text class="price-amount">
              {{ formatCents(g.price_cents + g.tax_cents + g.service_fee_cents) }}
            </text>
          </view>
          <view class="price-divider" />
          <view class="price-total-row">
            <text class="total-label">总计</text>
            <text class="total-amount">{{ priceResult.total_display }}</text>
          </view>
        </view>
      </view>

      <!-- Bottom Booking Bar -->
      <view v-if="selectedSubType" class="booking-bar">
        <view class="bar-info">
          <text class="bar-cabin">{{ selectedSubType.sub_type_name_cn }}</text>
          <text v-if="priceResult" class="bar-price">{{ priceResult.total_display }}</text>
          <text v-else class="bar-price">{{ selectedSubType.price_from_display }}/人</text>
        </view>
        <view class="bar-btn" @tap="goToBooking">
          <text>立即预订</text>
        </view>
      </view>
    </template>

    <!-- Error state -->
    <view v-else class="empty">
      <text class="empty-icon">😕</text>
      <text class="empty-text">航次信息加载失败</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  getSailingDetail,
  getCabinComparison,
  calculatePrice,
} from '../../api/cruise'
import type {
  SailingDetail,
  CabinCategory,
  CabinSubType,
  PriceCalculationResponse,
} from '../../shared/types/cruise'

// ----------------------------------------------------------------
// State
// ----------------------------------------------------------------
const loading = ref(true)
const cabinLoading = ref(true)
const sailing = ref<SailingDetail | null>(null)
const cabinCategories = ref<CabinCategory[]>([])
const selectedSubType = ref<CabinSubType | null>(null)
const guestCount = ref(2)
const priceResult = ref<PriceCalculationResponse | null>(null)
const sailingId = ref(0)

// ----------------------------------------------------------------
// Page params
// ----------------------------------------------------------------
const pages = getCurrentPages()
const page = pages[pages.length - 1] as any
const options = page?.$page?.options || page?.options || {}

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

const formatTime = (t?: string) => {
  if (!t) return ''
  try {
    const d = new Date(t)
    const h = d.getHours().toString().padStart(2, '0')
    const m = d.getMinutes().toString().padStart(2, '0')
    return `${h}:${m}`
  } catch {
    return t
  }
}

const formatCents = (cents: number) => `¥${(cents / 100).toFixed(2)}`

// ----------------------------------------------------------------
// Data fetching
// ----------------------------------------------------------------
const fetchSailing = async (id: number) => {
  try {
    sailing.value = await getSailingDetail(id)
  } catch (e) {
    console.error('[sailing-detail] fetch error', e)
  }
}

const fetchCabins = async (id: number) => {
  cabinLoading.value = true
  try {
    const res = await getCabinComparison(id)
    cabinCategories.value = res?.categories || []
  } catch (e) {
    console.error('[sailing-detail] cabin fetch error', e)
  } finally {
    cabinLoading.value = false
  }
}

// ----------------------------------------------------------------
// Cabin & price interactions
// ----------------------------------------------------------------
const selectSubType = (st: CabinSubType) => {
  if (selectedSubType.value?.id === st.id) {
    // Deselect
    selectedSubType.value = null
    priceResult.value = null
    return
  }
  selectedSubType.value = st
  recalculatePrice()
}

const setGuestCount = (n: number) => {
  guestCount.value = n
  recalculatePrice()
}

const recalculatePrice = async () => {
  if (!selectedSubType.value) return
  try {
    const guests = Array.from({ length: guestCount.value }, (_, i) => ({
      ordinal: i + 1,
    }))
    priceResult.value = await calculatePrice(sailingId.value, {
      cabin_category_id: selectedSubType.value.id,
      guests,
    })
  } catch (e) {
    console.error('[sailing-detail] price calc error', e)
    priceResult.value = null
  }
}

// ----------------------------------------------------------------
// Navigation
// ----------------------------------------------------------------
const goToBooking = () => {
  if (!selectedSubType.value) {
    uni.showToast({ title: '请先选择舱房', icon: 'none' })
    return
  }
  uni.navigateTo({
    url: `/pages/cruise/booking?sailing_id=${sailingId.value}&cabin_id=${selectedSubType.value.id}&guests=${guestCount.value}`,
  })
}

// ----------------------------------------------------------------
// Init
// ----------------------------------------------------------------
onMounted(async () => {
  const sid = Number(options.sailing_id)
  if (!sid) {
    loading.value = false
    return
  }
  sailingId.value = sid

  await Promise.all([fetchSailing(sid), fetchCabins(sid)])
  loading.value = false
})
</script>

<style scoped>
.sailing-detail {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: 140rpx;
}

/* Header */
.header-section {
  background: #fff;
  padding: 30rpx;
}
.route-name {
  display: block;
  font-size: 38rpx;
  font-weight: 700;
  color: #1a1a2e;
  margin-bottom: 16rpx;
}
.header-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.meta-item {
  font-size: 24rpx;
  color: #666;
  padding: 4rpx 12rpx;
  background: #f5f5f5;
  border-radius: 6rpx;
}
.meta-item.highlight {
  color: #0e7490;
  font-weight: 600;
  background: #e6f7f9;
}

/* Route map */
.route-map {
  background: #fff;
  margin-top: 16rpx;
  padding: 20rpx;
}
.map-image {
  width: 100%;
  border-radius: 12rpx;
}

/* Sections */
.section {
  background: #fff;
  margin-top: 16rpx;
  padding: 30rpx;
}
.section-title {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 24rpx;
}

/* Timeline */
.timeline {
  position: relative;
  padding-left: 40rpx;
}
.timeline-item {
  position: relative;
  padding-bottom: 32rpx;
}
.timeline-item:last-child {
  padding-bottom: 0;
}
.timeline-dot {
  position: absolute;
  left: -40rpx;
  top: 8rpx;
  width: 20rpx;
  height: 20rpx;
  border-radius: 50%;
  background: #0e7490;
  border: 4rpx solid #b2ebf2;
  z-index: 2;
}
.timeline-item.sea_day .timeline-dot {
  background: #93c5fd;
  border-color: #dbeafe;
}
.timeline-line {
  position: absolute;
  left: -32rpx;
  top: 28rpx;
  bottom: 0;
  width: 4rpx;
  background: #e0f2f1;
}
.timeline-item.sea_day .timeline-line {
  background: #dbeafe;
}
.timeline-content {
  padding-left: 16rpx;
}
.timeline-header {
  display: flex;
  align-items: center;
  gap: 12rpx;
  flex-wrap: wrap;
}
.day-label {
  font-size: 24rpx;
  font-weight: 700;
  color: #0e7490;
  background: #e6f7f9;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
}
.port-name {
  font-size: 30rpx;
  font-weight: 500;
  color: #333;
}
.country {
  font-size: 22rpx;
  color: #999;
}
.sea-day-badge {
  margin-top: 8rpx;
}
.sea-day-badge text {
  font-size: 24rpx;
  color: #60a5fa;
}
.time-info {
  display: flex;
  gap: 24rpx;
  margin-top: 8rpx;
}
.time-item {
  font-size: 24rpx;
  color: #666;
}
.stay-hours {
  font-size: 22rpx;
  color: #0e7490;
  padding: 2rpx 10rpx;
  background: #e6f7f9;
  border-radius: 6rpx;
}

/* Cabin groups */
.cabin-group {
  margin-bottom: 30rpx;
}
.group-title {
  display: block;
  font-size: 30rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 16rpx;
  padding-bottom: 12rpx;
  border-bottom: 3rpx solid #0e7490;
}
.cabin-card {
  background: #f8f9ff;
  border: 2rpx solid #eef0f5;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
  transition: all 0.2s;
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
  font-size: 24rpx;
  color: #999;
  background: #eef0f5;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
}
.cabin-specs {
  display: flex;
  flex-wrap: wrap;
  gap: 24rpx;
  margin-top: 16rpx;
}
.spec-item {
  display: flex;
  flex-direction: column;
}
.spec-label {
  font-size: 20rpx;
  color: #999;
}
.spec-value {
  font-size: 26rpx;
  color: #333;
  font-weight: 500;
}
.cabin-price {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
  margin-top: 16rpx;
  padding: 16rpx;
  background: #fff8f0;
  border-radius: 10rpx;
}
.price-from-label {
  font-size: 22rpx;
  color: #dc2626;
}
.price-from-value {
  font-size: 36rpx;
  font-weight: 700;
  color: #dc2626;
}
.price-from-unit {
  font-size: 22rpx;
  color: #999;
}
.select-btn {
  margin-top: 16rpx;
  padding: 16rpx;
  background: #0e7490;
  border-radius: 10rpx;
  text-align: center;
}
.select-btn text {
  color: #fff;
  font-size: 28rpx;
  font-weight: 500;
}

/* Guest selector */
.guest-section {
  padding-bottom: 40rpx;
}
.guest-selector {
  display: flex;
  gap: 16rpx;
  margin-bottom: 24rpx;
}
.guest-btn {
  flex: 1;
  padding: 20rpx;
  text-align: center;
  border: 2rpx solid #ddd;
  border-radius: 12rpx;
  background: #fff;
}
.guest-btn.active {
  border-color: #0e7490;
  background: #0e7490;
}
.guest-btn.active text {
  color: #fff;
  font-weight: 600;
}
.guest-btn text {
  font-size: 28rpx;
  color: #333;
}

/* Price card */
.price-card {
  background: #fff;
  border: 1rpx solid #e8e8e8;
  border-radius: 12rpx;
  padding: 24rpx;
}
.price-title {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #1a1a2e;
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
  padding-top: 8rpx;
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

/* Booking bar */
.booking-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  padding: 20rpx 30rpx;
  padding-bottom: calc(20rpx + env(safe-area-inset-bottom));
  box-shadow: 0 -4rpx 20rpx rgba(0, 0, 0, 0.08);
  z-index: 100;
}
.bar-info {
  flex: 1;
}
.bar-cabin {
  display: block;
  font-size: 28rpx;
  font-weight: 500;
  color: #333;
}
.bar-price {
  display: block;
  font-size: 32rpx;
  font-weight: 700;
  color: #dc2626;
}
.bar-btn {
  background: #ff6b35;
  color: #fff;
  padding: 20rpx 48rpx;
  border-radius: 12rpx;
}
.bar-btn text {
  font-size: 30rpx;
  font-weight: 600;
}

/* Loading & empty */
.loading {
  padding: 24rpx;
}
.skeleton-block {
  height: 200rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: 16rpx;
  margin-bottom: 24rpx;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
.loading-inline, .empty-inline {
  text-align: center;
  padding: 40rpx 0;
  color: #999;
  font-size: 26rpx;
}
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0;
}
.empty-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}
.empty-text {
  font-size: 30rpx;
  color: #666;
}
</style>
