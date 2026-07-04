<template>
  <view class="cruise-detail">
    <!-- Hero Image -->
    <swiper v-if="heroImages.length" class="hero-swiper" :indicator-dots="true" :autoplay="true" :interval="5000">
      <swiper-item v-for="(img, i) in heroImages" :key="i">
        <image class="hero-image" :src="img" mode="aspectFill" />
      </swiper-item>
    </swiper>
    <view v-else class="hero-placeholder">
      <image class="hero-image" src="/static/images/default-ship-hero.png" mode="aspectFill" />
    </view>

    <!-- Promo Headline -->
    <view v-if="ship?.promo_headline" class="promo-section">
      <text class="promo-title">{{ ship.promo_headline }}</text>
      <text v-if="ship.promo_subheadline" class="promo-sub">{{ ship.promo_subheadline }}</text>
    </view>

    <!-- Highlights -->
    <view v-if="highlightList.length" class="section">
      <text class="section-title">船舶亮点</text>
      <view class="highlights-grid">
        <view v-for="(h, i) in highlightList" :key="i" class="highlight-card">
          <text class="highlight-icon">{{ getIcon(h.icon) }}</text>
          <text class="highlight-label">{{ h.label }}</text>
          <text class="highlight-value">{{ h.value }}</text>
        </view>
      </view>
    </view>

    <!-- Core Params -->
    <view v-if="ship" class="section">
      <text class="section-title">船舶参数</text>
      <view class="params-grid">
        <view class="param-item">
          <text class="param-label">总吨位</text>
          <text class="param-value">{{ ship.gross_tonnage?.toLocaleString() }}吨</text>
        </view>
        <view class="param-item">
          <text class="param-label">载客量</text>
          <text class="param-value">{{ ship.passenger_capacity?.toLocaleString() }}人</text>
        </view>
        <view class="param-item">
          <text class="param-label">首航年份</text>
          <text class="param-value">{{ ship.maiden_year }}年</text>
        </view>
        <view class="param-item">
          <text class="param-label">甲板层数</text>
          <text class="param-value">{{ ship.deck_count }}层</text>
        </view>
      </view>
    </view>

    <!-- Upcoming Sailings -->
    <view v-if="ship?.upcoming_sailings?.length" class="section">
      <text class="section-title">可预订航次</text>
      <view v-for="s in ship.upcoming_sailings" :key="s.sailing_id" class="sailing-item" @tap="goToSailingDetail(s.sailing_id)">
        <view class="sailing-info">
          <text class="sailing-route">{{ s.route_name }}</text>
          <text class="sailing-date">{{ s.departure_date }} | {{ s.duration_days }}天</text>
        </view>
        <view class="sailing-price">
          <text class="price-value">{{ s.min_price_display }}</text>
          <text class="price-unit">起</text>
        </view>
      </view>
    </view>

    <!-- Cabin Comparison (if sailing selected) -->
    <view v-if="cabinCategories.length" class="section">
      <text class="section-title">选择舱房</text>
      <view v-for="cat in cabinCategories" :key="cat.code" class="cabin-group">
        <text class="group-title">{{ cat.name_cn }}</text>
        <view v-for="st in cat.sub_types" :key="st.sub_type_code" class="cabin-card" @tap="selectCabin(st)">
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

    <!-- Booking Bar -->
    <view v-if="selectedCabin" class="booking-bar">
      <view class="bar-info">
        <text class="bar-cabin">{{ selectedCabin.sub_type_name_cn }}</text>
        <text class="bar-price">{{ selectedCabin.price_from_display }}/人</text>
      </view>
      <view class="bar-btn" @tap="goToBooking">
        <text>立即预订</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

interface Highlight { icon: string; label: string; value: string }

const ship = ref<any>(null)
const cabinCategories = ref<any[]>([])
const selectedCabin = ref<any>(null)
const sailingId = ref(0)

const heroImages = computed(() => {
  if (!ship.value?.hero_media) return []
  try {
    const media = typeof ship.value.hero_media === 'string' ? JSON.parse(ship.value.hero_media) : ship.value.hero_media
    return media?.images || []
  } catch { return [] }
})

const highlightList = computed<Highlight[]>(() => {
  if (!ship.value?.highlights) return []
  try {
    return typeof ship.value.highlights === 'string' ? JSON.parse(ship.value.highlights) : ship.value.highlights
  } catch { return [] }
})

const iconMap: Record<string, string> = {
  cabin: '🛏️', dining: '🍽️', fitness: '💪', entertainment: '🎭',
  pool: '🏊', spa: '💆', kids: '👶', shopping: '🛍️',
}
const getIcon = (icon: string) => iconMap[icon] || '✨'

const viewTypeLabel = (vt: string) => {
  const map: Record<string, string> = { none: '无窗', window: '海景窗', balcony: '阳台', panoramic: '全景' }
  return map[vt] || vt
}

const pages = getCurrentPages()
const page = pages[pages.length - 1] as any
const options = page?.$page?.options || page?.options || {}

const fetchShip = async (shipId: number) => {
  try {
    const res = await uni.request({ url: `/api/v1/cruise/ships/${shipId}`, method: 'GET' })
    ship.value = (res as any).data
  } catch (e) { console.error(e) }
}

const fetchCabinComparison = async (sid: number) => {
  try {
    const res = await uni.request({ url: `/api/v1/cruise/sailings/${sid}/cabin-comparison`, method: 'GET' })
    cabinCategories.value = (res as any).data?.categories || []
  } catch (e) { console.error(e) }
}

const selectCabin = (st: any) => {
  selectedCabin.value = st
}

const goToSailingDetail = (id: number) => {
  sailingId.value = id
  fetchCabinComparison(id)
}

const goToBooking = () => {
  uni.navigateTo({
    url: `/pages/cruise/booking?sailing_id=${sailingId.value}&cabin_id=${selectedCabin.value?.id || ''}`
  })
}

onMounted(() => {
  if (options.sailing_id) {
    sailingId.value = Number(options.sailing_id)
    fetchCabinComparison(sailingId.value)
  }
  if (options.ship_id) {
    fetchShip(Number(options.ship_id))
  }
})
</script>

<style scoped>
.cruise-detail {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: 120rpx;
}
.hero-swiper {
  width: 100%;
  height: 400rpx;
}
.hero-image {
  width: 100%;
  height: 400rpx;
}
.hero-placeholder {
  width: 100%;
  height: 400rpx;
  background: #e0e0e0;
}
.promo-section {
  background: #fff;
  padding: 30rpx;
  text-align: center;
}
.promo-title {
  display: block;
  font-size: 40rpx;
  font-weight: 700;
  color: #1a1a2e;
}
.promo-sub {
  display: block;
  font-size: 28rpx;
  color: #666;
  margin-top: 8rpx;
}
.section {
  background: #fff;
  margin-top: 20rpx;
  padding: 30rpx;
}
.section-title {
  display: block;
  font-size: 34rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 24rpx;
}
.highlights-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
}
.highlight-card {
  width: calc(50% - 10rpx);
  background: linear-gradient(135deg, #f8f9ff 0%, #eef1ff 100%);
  border-radius: 16rpx;
  padding: 24rpx;
  text-align: center;
}
.highlight-icon {
  display: block;
  font-size: 48rpx;
  margin-bottom: 8rpx;
}
.highlight-label {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
}
.highlight-value {
  display: block;
  font-size: 24rpx;
  color: #666;
  margin-top: 8rpx;
  line-height: 1.4;
}
.params-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.param-item {
  width: calc(50% - 8rpx);
  background: #f8f9ff;
  border-radius: 12rpx;
  padding: 20rpx;
  text-align: center;
}
.param-label {
  display: block;
  font-size: 24rpx;
  color: #999;
}
.param-value {
  display: block;
  font-size: 30rpx;
  font-weight: 600;
  color: #333;
  margin-top: 4rpx;
}
.sailing-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx;
  background: #f8f9ff;
  border-radius: 12rpx;
  margin-bottom: 16rpx;
}
.sailing-route {
  display: block;
  font-size: 30rpx;
  font-weight: 500;
  color: #333;
}
.sailing-date {
  display: block;
  font-size: 24rpx;
  color: #999;
  margin-top: 4rpx;
}
.sailing-price {
  text-align: right;
}
.price-value {
  font-size: 34rpx;
  font-weight: 700;
  color: #ff6b35;
}
.price-unit {
  font-size: 22rpx;
  color: #999;
}
.cabin-group {
  margin-bottom: 24rpx;
}
.group-title {
  display: block;
  font-size: 30rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 16rpx;
  padding-bottom: 12rpx;
  border-bottom: 2rpx solid #4a6cf7;
}
.cabin-card {
  background: #f8f9ff;
  border-radius: 12rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
  border: 2rpx solid #eef0f5;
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
  gap: 24rpx;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #666;
}
.cabin-price {
  margin-top: 12rpx;
}
.price-from {
  font-size: 28rpx;
  color: #ff6b35;
  font-weight: 600;
}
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
  box-shadow: 0 -4rpx 20rpx rgba(0,0,0,0.08);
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
  font-size: 24rpx;
  color: #ff6b35;
}
.bar-btn {
  background: #ff6b35;
  color: #fff;
  padding: 20rpx 48rpx;
  border-radius: 12rpx;
  font-size: 30rpx;
  font-weight: 600;
}
</style>
