<template>
  <view class="cruise-detail">
    <!-- Loading -->
    <view v-if="loading" class="loading">
      <view class="skeleton-hero" />
      <view v-for="i in 3" :key="i" class="skeleton-block" />
    </view>

    <template v-else-if="ship">
      <!-- Hero Image Swiper -->
      <swiper
        v-if="heroImages.length"
        class="hero-swiper"
        :indicator-dots="true"
        :autoplay="true"
        :interval="5000"
      >
        <swiper-item v-for="(img, i) in heroImages" :key="i">
          <image class="hero-image" :src="img" mode="aspectFill" />
        </swiper-item>
      </swiper>
      <view v-else class="hero-placeholder">
        <image class="hero-image" src="/static/images/default-ship-hero.png" mode="aspectFill" />
      </view>

      <!-- Promo Headline -->
      <view v-if="ship.promo_headline" class="promo-section">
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

      <!-- Brand Story -->
      <view v-if="ship.company_background" class="section">
        <text class="section-title">品牌故事</text>
        <rich-text class="story-content" :nodes="ship.company_background" />
      </view>

      <!-- Core Params -->
      <view class="section">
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
            <text class="param-label">船员数</text>
            <text class="param-value">{{ ship.crew_count?.toLocaleString() }}人</text>
          </view>
          <view class="param-item">
            <text class="param-label">舱房数</text>
            <text class="param-value">{{ ship.cabin_count?.toLocaleString() }}间</text>
          </view>
          <view class="param-item">
            <text class="param-label">首航年份</text>
            <text class="param-value">{{ ship.maiden_year }}年</text>
          </view>
          <view class="param-item">
            <text class="param-label">甲板层数</text>
            <text class="param-value">{{ ship.deck_count }}层</text>
          </view>
          <view v-if="ship.length_meters" class="param-item">
            <text class="param-label">船长</text>
            <text class="param-value">{{ ship.length_meters }}米</text>
          </view>
          <view v-if="ship.speed_knots" class="param-item">
            <text class="param-label">航速</text>
            <text class="param-value">{{ ship.speed_knots }}节</text>
          </view>
        </view>
      </view>

      <!-- Deck Plan -->
      <view v-if="ship.deck_plan_url" class="section" @tap="previewDeckPlan">
        <text class="section-title">甲板平面图</text>
        <view class="deck-plan-preview">
          <image :src="ship.deck_plan_url" mode="widthFix" class="deck-plan-img" />
          <view class="deck-plan-overlay">
            <text>点击放大查看</text>
          </view>
        </view>
      </view>

      <!-- Facilities by Category -->
      <view v-if="facilitiesByCategory.length" class="section">
        <text class="section-title">船上设施</text>
        <scroll-view scroll-x class="facility-tabs">
          <view class="facility-tab-list">
            <view
              v-for="cat in facilitiesByCategory"
              :key="cat.code"
              class="facility-tab"
              :class="{ active: activeFacilityTab === cat.code }"
              @tap="activeFacilityTab = cat.code"
            >
              <text>{{ cat.name }}</text>
            </view>
          </view>
        </scroll-view>
        <view v-if="activeFacilities.length" class="facility-list">
          <view v-for="f in activeFacilities" :key="f.id" class="facility-item">
            <text class="facility-name">{{ f.name_cn }}</text>
            <text v-if="f.deck_location" class="facility-deck">{{ f.deck_location }}</text>
            <view class="facility-tags">
              <text class="facility-tag" :class="f.charge_type">
                {{ chargeTypeLabel(f.charge_type) }}
              </text>
            </view>
          </view>
        </view>
      </view>

      <!-- Upcoming Sailings -->
      <view v-if="ship.upcoming_sailings?.length" class="section">
        <text class="section-title">可预订航次</text>
        <view
          v-for="s in ship.upcoming_sailings"
          :key="s.sailing_id"
          class="sailing-item"
          @tap="goToSailingDetail(s.sailing_id)"
        >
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

      <!-- Check-in & Ticket Entry -->
      <view v-if="ship.need_online_checkin || ship.need_manual_ticket" class="section">
        <text class="section-title">出行服务</text>
        <view class="service-grid">
          <view
            v-if="ship.need_online_checkin"
            class="service-item"
            @tap="goToCheckin('guide')"
          >
            <text class="service-icon">📋</text>
            <text class="service-name">值船指南</text>
            <text class="service-desc">查看值船流程</text>
          </view>
          <view
            v-if="ship.need_manual_ticket"
            class="service-item"
            @tap="goToCheckin('ticket')"
          >
            <text class="service-icon">🎫</text>
            <text class="service-name">我的船票</text>
            <text class="service-desc">下载船票</text>
          </view>
        </view>
      </view>
    </template>

    <!-- Error -->
    <view v-else class="empty-state">
      <text class="empty-icon">😕</text>
      <text class="empty-text">邮轮信息加载失败</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getShipDetail } from '../../api/cruise'
import type { ShipDetail, ShipHighlight, CruiseFacility } from '../../shared/types/cruise'

// ----------------------------------------------------------------
// State
// ----------------------------------------------------------------
const loading = ref(true)
const ship = ref<ShipDetail | null>(null)
const activeFacilityTab = ref('')

// ----------------------------------------------------------------
// Page params
// ----------------------------------------------------------------
const pages = getCurrentPages()
const currentPage = pages[pages.length - 1] as any
const options = currentPage?.$page?.options || currentPage?.options || {}

// ----------------------------------------------------------------
// Computed
// ----------------------------------------------------------------
const heroImages = computed(() => {
  if (!ship.value?.hero_media) return []
  try {
    const media =
      typeof ship.value.hero_media === 'string'
        ? JSON.parse(ship.value.hero_media)
        : ship.value.hero_media
    return media?.images || []
  } catch {
    return []
  }
})

const highlightList = computed<ShipHighlight[]>(() => {
  if (!ship.value?.highlights) return []
  try {
    return typeof ship.value.highlights === 'string'
      ? JSON.parse(ship.value.highlights)
      : ship.value.highlights
  } catch {
    return []
  }
})

interface FacilityCategory {
  code: string
  name: string
  items: CruiseFacility[]
}

const categoryNames: Record<string, string> = {
  DIN: '餐厅',
  BAR: '酒吧',
  ENT: '娱乐',
  WEL: '健身水疗',
  POL: '泳池',
  SHO: '购物',
  KID: '儿童',
  OUT: '户外',
  PUB: '公共',
  MED: '医疗',
  SVC: '服务',
}

const facilitiesByCategory = computed<FacilityCategory[]>(() => {
  if (!ship.value?.facilities?.length) return []
  const grouped = new Map<string, CruiseFacility[]>()
  for (const f of ship.value.facilities) {
    const arr = grouped.get(f.category_code) || []
    arr.push(f)
    grouped.set(f.category_code, arr)
  }
  return Array.from(grouped.entries()).map(([code, items]) => ({
    code,
    name: categoryNames[code] || code,
    items,
  }))
})

const activeFacilities = computed(() => {
  if (!activeFacilityTab.value) {
    return facilitiesByCategory.value[0]?.items || []
  }
  return facilitiesByCategory.value.find((c) => c.code === activeFacilityTab.value)?.items || []
})

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------
const iconMap: Record<string, string> = {
  cabin: '🛏️',
  dining: '🍽️',
  fitness: '💪',
  entertainment: '🎭',
  pool: '🏊',
  spa: '💆',
  kids: '👶',
  shopping: '🛍️',
}
const getIcon = (icon: string) => iconMap[icon] || '✨'

const chargeTypeLabel = (ct: string) => {
  const map: Record<string, string> = {
    free: '免费',
    paid: '付费',
    included: '含在船票中',
    members_only: '会员专享',
  }
  return map[ct] || ct
}

// ----------------------------------------------------------------
// Data fetching
// ----------------------------------------------------------------
const fetchShip = async (shipId: number) => {
  try {
    ship.value = await getShipDetail(shipId)
    // Set first facility tab
    if (facilitiesByCategory.value.length) {
      activeFacilityTab.value = facilitiesByCategory.value[0].code
    }
  } catch (e) {
    console.error('[detail] fetch error', e)
  }
}

// ----------------------------------------------------------------
// Navigation
// ----------------------------------------------------------------
const goToSailingDetail = (sailingId: number) => {
  uni.navigateTo({
    url: `/pages/cruise/sailing-detail?sailing_id=${sailingId}`,
  })
}

const goToCheckin = (tab: 'guide' | 'ticket') => {
  const shipId = ship.value?.id || ''
  uni.navigateTo({
    url: `/pages/cruise/checkin?ship_id=${shipId}&tab=${tab}`,
  })
}

const previewDeckPlan = () => {
  if (!ship.value?.deck_plan_url) return
  uni.previewImage({
    urls: [ship.value.deck_plan_url],
    current: ship.value.deck_plan_url,
  })
}

// ----------------------------------------------------------------
// Init
// ----------------------------------------------------------------
onMounted(async () => {
  const shipId = Number(options.ship_id)
  if (!shipId) {
    loading.value = false
    return
  }
  await fetchShip(shipId)
  loading.value = false
})
</script>

<style scoped>
.cruise-detail {
  background: #f5f5f5;
  min-height: 100vh;
}

/* Hero */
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

/* Promo */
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

/* Section */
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

/* Highlights */
.highlights-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.highlight-card {
  width: calc(50% - 8rpx);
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
  font-size: 22rpx;
  color: #666;
  margin-top: 8rpx;
  line-height: 1.4;
}

/* Story */
.story-content {
  font-size: 28rpx;
  color: #444;
  line-height: 1.8;
}

/* Params */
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

/* Deck plan */
.deck-plan-preview {
  position: relative;
  border-radius: 12rpx;
  overflow: hidden;
}
.deck-plan-img {
  width: 100%;
}
.deck-plan-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 16rpx;
  background: rgba(0, 0, 0, 0.4);
  text-align: center;
}
.deck-plan-overlay text {
  color: #fff;
  font-size: 24rpx;
}

/* Facility tabs */
.facility-tabs {
  white-space: nowrap;
  margin-bottom: 20rpx;
}
.facility-tab-list {
  display: inline-flex;
  gap: 12rpx;
}
.facility-tab {
  display: inline-block;
  padding: 10rpx 24rpx;
  border-radius: 32rpx;
  background: #f0f2f5;
  font-size: 24rpx;
  color: #666;
}
.facility-tab.active {
  background: #0e7490;
  color: #fff;
}
.facility-tab text {
  font-size: 24rpx;
}
.facility-list {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}
.facility-item {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 16rpx;
  background: #f8f9ff;
  border-radius: 10rpx;
}
.facility-name {
  flex: 1;
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}
.facility-deck {
  font-size: 22rpx;
  color: #999;
}
.facility-tag {
  font-size: 20rpx;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
}
.facility-tag.free {
  background: #ecfdf5;
  color: #166534;
}
.facility-tag.paid {
  background: #fff7ed;
  color: #9a3412;
}
.facility-tag.included {
  background: #e6f7f9;
  color: #0e7490;
}

/* Sailings */
.sailing-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx;
  background: #f8f9ff;
  border-radius: 12rpx;
  margin-bottom: 12rpx;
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
  color: #dc2626;
}
.price-unit {
  font-size: 22rpx;
  color: #999;
}

/* Services */
.service-grid {
  display: flex;
  gap: 16rpx;
}
.service-item {
  flex: 1;
  background: #f8f9ff;
  border-radius: 12rpx;
  padding: 24rpx;
  text-align: center;
}
.service-icon {
  display: block;
  font-size: 48rpx;
  margin-bottom: 8rpx;
}
.service-name {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
}
.service-desc {
  display: block;
  font-size: 22rpx;
  color: #999;
  margin-top: 4rpx;
}

/* Loading */
.loading {
  padding: 0;
}
.skeleton-hero {
  height: 400rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}
.skeleton-block {
  height: 200rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  margin: 16rpx 0;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

/* Empty */
.empty-state {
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
