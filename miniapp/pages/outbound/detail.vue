<template>
  <view class="outbound-detail">
    <!-- Loading State -->
    <view v-if="isLoading" class="loading-state">
      <view class="skeleton-image" />
      <view class="skeleton-block" />
      <view class="skeleton-block short" />
    </view>

    <template v-else-if="product">
      <!-- Image Swiper -->
      <swiper class="image-swiper" indicator-dots autoplay circular :interval="4000">
        <swiper-item v-for="(img, idx) in product.images" :key="idx">
          <image :src="img" mode="aspectFill" class="swiper-image" @click="previewImage(idx)" />
        </swiper-item>
      </swiper>

      <!-- Product Info -->
      <view class="info-card">
        <view class="visa-badges">
          <text v-if="product.visa_type === 'visa_free'" class="badge badge-free">免签</text>
          <text v-else-if="product.visa_type === 'on_arrival'" class="badge badge-arrival">落地签</text>
          <text v-else-if="product.visa_type === 'e_visa'" class="badge badge-evisa">电子签</text>
          <text v-else class="badge badge-required">需办签</text>
          <text v-if="product.direct_flight" class="badge badge-direct">直飞</text>
          <text v-if="product.reject_refund" class="badge badge-refund">拒签全退</text>
        </view>
        <text class="product-name">{{ product.product_name }}</text>
        <view class="product-meta">
          <text class="meta-item">{{ product.destination_country }}</text>
          <text class="meta-divider">|</text>
          <text class="meta-item">{{ product.days }}天{{ product.nights }}晚</text>
          <text class="meta-divider">|</text>
          <text class="meta-item">出发: {{ product.origin_city }}</text>
        </view>
        <view class="price-row">
          <text class="price-symbol">¥</text>
          <text class="price-value">{{ (product.min_price / 100).toFixed(0) }}</text>
          <text class="price-suffix">起/人</text>
        </view>
      </view>

      <!-- Visa Info Card -->
      <view class="section-card" v-if="product.visa_info">
        <view class="section-title">签证信息</view>
        <view class="visa-info-grid">
          <view class="visa-info-item">
            <text class="info-label">签证类型</text>
            <text class="info-value">{{ visaTypeLabel(product.visa_info.visa_type) }}</text>
          </view>
          <view class="visa-info-item">
            <text class="info-label">办理周期</text>
            <text class="info-value">{{ product.visa_info.processing_days }}个工作日</text>
          </view>
          <view class="visa-info-item" v-if="product.visa_info.fee_amount">
            <text class="info-label">签证费用</text>
            <text class="info-value fee">¥{{ (product.visa_info.fee_amount / 100).toFixed(0) }}</text>
          </view>
        </view>
        <!-- Material Preview by Occupation -->
        <view class="material-preview" v-if="product.visa_info.material_preview">
          <text class="preview-label">材料清单预览</text>
          <view class="occupation-tabs">
            <text
              v-for="occ in occupationTypes"
              :key="occ.value"
              class="occ-tab"
              :class="{ active: selectedOccupation === occ.value }"
              @click="selectedOccupation = occ.value"
            >{{ occ.label }}</text>
          </view>
          <view class="material-list">
            <text v-for="(item, idx) in currentMaterials" :key="idx" class="material-item">
              • {{ item }}
            </text>
          </view>
        </view>
      </view>

      <!-- Flight Info Card -->
      <view class="section-card" v-if="product.international_flight">
        <view class="section-title">国际航班信息</view>
        <view class="flight-info">
          <text class="flight-item">航空公司: {{ product.international_flight.airline }}</text>
          <text class="flight-item">航班号: {{ product.international_flight.flight_no }}</text>
          <text class="flight-item">出发: {{ product.international_flight.departure_time }}</text>
          <text class="flight-item">到达: {{ product.international_flight.arrival_time }}</text>
        </view>
      </view>

      <!-- Itinerary -->
      <view class="section-card">
        <view class="section-title">行程安排</view>
        <view v-for="(day, idx) in product.itinerary" :key="idx" class="itinerary-day">
          <view class="day-header">
            <text class="day-number">D{{ day.day_number }}</text>
            <text class="day-title">{{ day.title }}</text>
          </view>
          <text class="day-content">{{ day.description }}</text>
          <view class="day-meta" v-if="day.hotel || day.meals">
            <text v-if="day.hotel" class="meta-tag">🏨 {{ day.hotel }}</text>
            <text v-if="day.meals" class="meta-tag">🍽 {{ day.meals }}</text>
          </view>
        </view>
      </view>

      <!-- Fees -->
      <view class="section-card" v-if="product.fee_includes || product.fee_excludes">
        <view class="section-title">费用说明</view>
        <view v-if="product.fee_includes" class="fee-section">
          <text class="fee-label include">费用包含</text>
          <text v-for="(item, idx) in product.fee_includes" :key="idx" class="fee-item">• {{ item }}</text>
        </view>
        <view v-if="product.fee_excludes" class="fee-section">
          <text class="fee-label exclude">费用不含</text>
          <text v-for="(item, idx) in product.fee_excludes" :key="idx" class="fee-item">• {{ item }}</text>
        </view>
      </view>

      <!-- Cancellation Policy -->
      <view class="section-card" v-if="product.cancellation_rules?.length">
        <view class="section-title">退改规则</view>
        <view v-for="(rule, idx) in product.cancellation_rules" :key="idx" class="cancel-rule">
          <text class="rule-period">{{ rule.rule_name }}</text>
          <text class="rule-refund">退{{ rule.refund_percentage }}%</text>
        </view>
      </view>

      <!-- FAQ -->
      <view class="section-card" v-if="product.faq?.length">
        <view class="section-title">常见问题</view>
        <view v-for="(item, idx) in product.faq" :key="idx" class="faq-item" @click="toggleFaq(idx)">
          <view class="faq-question">
            <text>Q: {{ item.question }}</text>
            <text class="faq-arrow">{{ expandedFaq === idx ? '▲' : '▼' }}</text>
          </view>
          <text v-if="expandedFaq === idx" class="faq-answer">A: {{ item.answer }}</text>
        </view>
      </view>

      <!-- Reviews Summary -->
      <view class="section-card" v-if="product.review_summary">
        <view class="section-title">用户评价</view>
        <view class="review-summary">
          <text class="rating-value">{{ product.review_summary.avg_rating?.toFixed(1) }}</text>
          <text class="rating-count">{{ product.review_summary.total_count }}条评价</text>
          <text class="satisfaction">满意度 {{ product.review_summary.satisfaction_rate }}%</text>
        </view>
      </view>

      <!-- Bottom spacer for fixed bar -->
      <view style="height: 120rpx;" />
    </template>

    <!-- Fixed Bottom Booking Bar -->
    <view class="booking-bar" v-if="product && !isLoading">
      <view class="bar-price">
        <text class="bar-price-symbol">¥</text>
        <text class="bar-price-value">{{ (product.min_price / 100).toFixed(0) }}</text>
        <text class="bar-price-suffix">起</text>
      </view>
      <view class="bar-actions">
        <view class="bar-btn btn-favorite" @click="toggleFavorite">
          <text>{{ isFavorite ? '❤️' : '🤍' }}</text>
        </view>
        <view class="bar-btn btn-book" @click="goBooking">立即预订</view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { api } from '@/shared/api/request'

interface VisaInfo {
  visa_type: string
  processing_days: number
  fee_amount?: number
  material_preview?: Record<string, string[]>
}

interface ItineraryDay {
  day_number: number
  title: string
  description: string
  hotel?: string
  meals?: string
}

interface CancellationRule {
  rule_name: string
  days_before: number
  refund_percentage: number
}

interface FaqItem {
  question: string
  answer: string
}

interface OutboundProduct {
  id: number
  product_name: string
  destination_country: string
  visa_type: string
  direct_flight: boolean
  reject_refund: boolean
  days: number
  nights: number
  origin_city: string
  min_price: number
  images: string[]
  visa_info?: VisaInfo
  international_flight?: {
    airline: string
    flight_no: string
    departure_time: string
    arrival_time: string
  }
  itinerary: ItineraryDay[]
  fee_includes?: string[]
  fee_excludes?: string[]
  cancellation_rules: CancellationRule[]
  faq?: FaqItem[]
  review_summary?: {
    avg_rating: number
    total_count: number
    satisfaction_rate: number
  }
}

const product = ref<OutboundProduct | null>(null)
const isLoading = ref(true)
const isFavorite = ref(false)
const expandedFaq = ref<number | null>(null)
const selectedOccupation = ref('employed')

const occupationTypes = [
  { label: '在职', value: 'employed' },
  { label: '自由职业', value: 'freelance' },
  { label: '退休', value: 'retired' },
  { label: '学生', value: 'student' },
  { label: '儿童', value: 'child' },
]

const currentMaterials = computed(() => {
  return product.value?.visa_info?.material_preview?.[selectedOccupation.value] || []
})

function visaTypeLabel(type: string): string {
  const map: Record<string, string> = {
    visa_free: '免签',
    on_arrival: '落地签',
    e_visa: '电子签',
    required: '需提前办签',
  }
  return map[type] || type
}

function previewImage(idx: number) {
  if (product.value?.images) {
    uni.previewImage({ urls: product.value.images, current: idx })
  }
}

function toggleFaq(idx: number) {
  expandedFaq.value = expandedFaq.value === idx ? null : idx
}

function toggleFavorite() {
  isFavorite.value = !isFavorite.value
  uni.showToast({ title: isFavorite.value ? '已收藏' : '已取消收藏', icon: 'none' })
}

function goBooking() {
  if (!product.value) return
  uni.navigateTo({ url: `/pages/outbound/booking?productId=${product.value.id}` })
}

onLoad((options) => {
  const id = options?.id
  if (id) loadProduct(id)
})

async function loadProduct(id: string) {
  try {
    isLoading.value = true
    product.value = await api.get<OutboundProduct>(`/products/outbound/${id}`)
    uni.setNavigationBarTitle({ title: product.value?.product_name || '产品详情' })
  } catch (err) {
    console.error('Failed to load outbound product:', err)
    uni.showToast({ title: '加载失败', icon: 'error' })
  } finally {
    isLoading.value = false
  }
}
</script>

<style scoped>
.outbound-detail {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: env(safe-area-inset-bottom);
}

/* Image Swiper */
.image-swiper {
  width: 100%;
  height: 480rpx;
}
.swiper-image {
  width: 100%;
  height: 100%;
}

/* Loading Skeleton */
.loading-state {
  padding: 20rpx;
}
.skeleton-image {
  width: 100%;
  height: 480rpx;
  background: #e0e0e0;
  border-radius: 8rpx;
}
.skeleton-block {
  height: 200rpx;
  background: #e0e0e0;
  border-radius: 8rpx;
  margin: 20rpx 0;
}
.skeleton-block.short {
  height: 100rpx;
  width: 60%;
}

/* Info Card */
.info-card {
  background: #fff;
  padding: 32rpx;
  margin: 20rpx;
  border-radius: 16rpx;
}
.visa-badges {
  display: flex;
  gap: 12rpx;
  margin-bottom: 16rpx;
  flex-wrap: wrap;
}
.badge {
  font-size: 22rpx;
  padding: 4rpx 16rpx;
  border-radius: 6rpx;
  color: #fff;
}
.badge-free { background: #52c41a; }
.badge-arrival { background: #1890ff; }
.badge-evisa { background: #722ed1; }
.badge-required { background: #fa8c16; }
.badge-direct { background: #13c2c2; }
.badge-refund { background: #ff4d4f; }
.product-name {
  font-size: 36rpx;
  font-weight: 600;
  color: #1a1a1a;
  line-height: 1.4;
  display: block;
  margin-bottom: 12rpx;
}
.product-meta {
  display: flex;
  align-items: center;
  gap: 8rpx;
  margin-bottom: 16rpx;
}
.meta-item {
  font-size: 26rpx;
  color: #666;
}
.meta-divider {
  color: #ddd;
  font-size: 24rpx;
}
.price-row {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
}
.price-symbol {
  font-size: 28rpx;
  color: #ff4d4f;
  font-weight: 600;
}
.price-value {
  font-size: 48rpx;
  color: #ff4d4f;
  font-weight: 700;
}
.price-suffix {
  font-size: 24rpx;
  color: #999;
  margin-left: 4rpx;
}

/* Section Card */
.section-card {
  background: #fff;
  padding: 32rpx;
  margin: 0 20rpx 20rpx;
  border-radius: 16rpx;
}
.section-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 24rpx;
  padding-left: 16rpx;
  border-left: 6rpx solid #1890ff;
}

/* Visa Info Grid */
.visa-info-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-bottom: 24rpx;
}
.visa-info-item {
  flex: 1;
  min-width: 200rpx;
  background: #f8f9fa;
  padding: 20rpx;
  border-radius: 12rpx;
}
.info-label {
  font-size: 24rpx;
  color: #999;
  display: block;
  margin-bottom: 8rpx;
}
.info-value {
  font-size: 28rpx;
  color: #1a1a1a;
  font-weight: 500;
}
.info-value.fee {
  color: #ff4d4f;
}

/* Material Preview */
.material-preview {
  margin-top: 16rpx;
}
.preview-label {
  font-size: 26rpx;
  color: #666;
  margin-bottom: 12rpx;
  display: block;
}
.occupation-tabs {
  display: flex;
  gap: 12rpx;
  margin-bottom: 16rpx;
  flex-wrap: wrap;
}
.occ-tab {
  font-size: 24rpx;
  padding: 8rpx 24rpx;
  border-radius: 24rpx;
  background: #f0f0f0;
  color: #666;
}
.occ-tab.active {
  background: #1890ff;
  color: #fff;
}
.material-list {
  padding-left: 16rpx;
}
.material-item {
  font-size: 26rpx;
  color: #444;
  line-height: 1.8;
  display: block;
}

/* Flight Info */
.flight-info {
  display: flex;
  flex-direction: column;
  gap: 12rpx;
}
.flight-item {
  font-size: 28rpx;
  color: #333;
}

/* Itinerary */
.itinerary-day {
  padding: 20rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}
.itinerary-day:last-child {
  border-bottom: none;
}
.day-header {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-bottom: 12rpx;
}
.day-number {
  font-size: 24rpx;
  color: #fff;
  background: #1890ff;
  padding: 4rpx 16rpx;
  border-radius: 6rpx;
  font-weight: 600;
}
.day-title {
  font-size: 28rpx;
  font-weight: 500;
  color: #1a1a1a;
}
.day-content {
  font-size: 26rpx;
  color: #666;
  line-height: 1.6;
  display: block;
  margin-bottom: 8rpx;
}
.day-meta {
  display: flex;
  gap: 24rpx;
  flex-wrap: wrap;
}
.meta-tag {
  font-size: 24rpx;
  color: #999;
}

/* Fees */
.fee-section {
  margin-bottom: 20rpx;
}
.fee-section:last-child {
  margin-bottom: 0;
}
.fee-label {
  font-size: 28rpx;
  font-weight: 500;
  display: block;
  margin-bottom: 8rpx;
}
.fee-label.include { color: #52c41a; }
.fee-label.exclude { color: #ff4d4f; }
.fee-item {
  font-size: 26rpx;
  color: #666;
  line-height: 1.8;
  display: block;
  padding-left: 8rpx;
}

/* Cancellation Rules */
.cancel-rule {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.cancel-rule:last-child { border-bottom: none; }
.rule-period {
  font-size: 26rpx;
  color: #333;
}
.rule-refund {
  font-size: 26rpx;
  color: #ff4d4f;
  font-weight: 500;
}

/* FAQ */
.faq-item {
  padding: 20rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.faq-item:last-child { border-bottom: none; }
.faq-question {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 28rpx;
  color: #333;
  font-weight: 500;
}
.faq-arrow {
  font-size: 22rpx;
  color: #999;
}
.faq-answer {
  font-size: 26rpx;
  color: #666;
  line-height: 1.6;
  margin-top: 12rpx;
  display: block;
  padding-left: 8rpx;
}

/* Reviews */
.review-summary {
  display: flex;
  align-items: center;
  gap: 24rpx;
}
.rating-value {
  font-size: 48rpx;
  color: #ff9900;
  font-weight: 700;
}
.rating-count {
  font-size: 26rpx;
  color: #666;
}
.satisfaction {
  font-size: 26rpx;
  color: #52c41a;
}

/* Booking Bar */
.booking-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  background: #fff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16rpx 32rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  box-shadow: 0 -4rpx 16rpx rgba(0, 0, 0, 0.08);
  z-index: 100;
}
.bar-price {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
}
.bar-price-symbol {
  font-size: 24rpx;
  color: #ff4d4f;
}
.bar-price-value {
  font-size: 40rpx;
  color: #ff4d4f;
  font-weight: 700;
}
.bar-price-suffix {
  font-size: 22rpx;
  color: #999;
}
.bar-actions {
  display: flex;
  gap: 16rpx;
}
.bar-btn {
  height: 72rpx;
  line-height: 72rpx;
  text-align: center;
  border-radius: 36rpx;
  font-size: 28rpx;
  padding: 0 32rpx;
}
.btn-favorite {
  width: 72rpx;
  padding: 0;
  background: #f5f5f5;
  font-size: 36rpx;
}
.btn-book {
  background: linear-gradient(135deg, #ff6b35, #ff4d4f);
  color: #fff;
  font-weight: 600;
  padding: 0 48rpx;
}
</style>
