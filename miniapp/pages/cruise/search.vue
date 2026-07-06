<template>
  <view class="cruise-search">
    <!-- Header -->
    <view class="header">
      <text class="title">邮轮旅行</text>
      <text class="subtitle">探索全球精选邮轮航线</text>
    </view>

    <!-- Filter: Route Area -->
    <scroll-view scroll-x class="filter-scroll">
      <view class="filter-tags">
        <view
          v-for="area in routeAreas"
          :key="area"
          class="tag-item"
          :class="{ active: filters.route_area === area }"
          @tap="toggleFilter('route_area', area)"
        >
          <text>{{ area }}</text>
        </view>
      </view>
    </scroll-view>

    <!-- Filter: Departure Port -->
    <scroll-view scroll-x class="filter-scroll">
      <view class="filter-tags">
        <view
          v-for="port in departurePorts"
          :key="port"
          class="tag-item"
          :class="{ active: filters.departure_port === port }"
          @tap="toggleFilter('departure_port', port)"
        >
          <text>{{ port }}</text>
        </view>
      </view>
    </scroll-view>

    <!-- Filter: Duration & Cruise Line -->
    <view class="filter-row">
      <scroll-view scroll-x class="filter-scroll-inline">
        <view class="filter-tags">
          <view
            v-for="opt in durationOptions"
            :key="opt.value"
            class="tag-item tag-sm"
            :class="{ active: filters.duration_days === opt.value }"
            @tap="toggleDuration(opt.value)"
          >
            <text>{{ opt.label }}</text>
          </view>
        </view>
      </scroll-view>
    </view>

    <view v-if="cruiseLines.length" class="filter-row">
      <scroll-view scroll-x class="filter-scroll-inline">
        <view class="filter-tags">
          <view
            v-for="line in cruiseLines"
            :key="line.id"
            class="tag-item tag-sm"
            :class="{ active: filters.cruise_line_id === line.id }"
            @tap="toggleCruiseLine(line.id)"
          >
            <text>{{ line.name_cn }}</text>
          </view>
        </view>
      </scroll-view>
    </view>

    <!-- Date Range Picker -->
    <view class="date-picker-row">
      <view class="date-field" @tap="pickDate('date_from')">
        <text class="date-label">出发起</text>
        <text class="date-value">{{ filters.date_from || '选择日期' }}</text>
      </view>
      <text class="date-sep">—</text>
      <view class="date-field" @tap="pickDate('date_to')">
        <text class="date-label">出发止</text>
        <text class="date-value">{{ filters.date_to || '选择日期' }}</text>
      </view>
      <view v-if="hasDateFilter" class="date-clear" @tap="clearDates">
        <text>清除</text>
      </view>
    </view>

    <!-- Sort Bar -->
    <view class="sort-bar">
      <view
        v-for="opt in sortOptions"
        :key="opt.value"
        class="sort-item"
        :class="{ active: filters.sort_by === opt.value }"
        @tap="changeSort(opt.value)"
      >
        <text>{{ opt.label }}</text>
      </view>
      <view class="result-count">
        <text>{{ total }}条航线</text>
      </view>
    </view>

    <!-- Results -->
    <view v-if="isLoading && results.length === 0" class="loading">
      <view v-for="i in 3" :key="i" class="skeleton-card" />
    </view>

    <view v-else-if="results.length === 0" class="empty">
      <text class="empty-icon">🚢</text>
      <text class="empty-text">暂无符合条件的邮轮航次</text>
      <text class="empty-tip">请尝试调整筛选条件</text>
    </view>

    <view v-else class="sailing-list">
      <view
        v-for="item in results"
        :key="item.sailing_id"
        class="sailing-card"
        @tap="goToDetail(item)"
      >
        <image
          class="card-map"
          :src="item.route_map_url || '/static/images/default-route-map.png'"
          mode="aspectFill"
        />
        <view class="card-body">
          <text class="ship-name">{{ item.ship_name_cn }}</text>
          <text class="route-name">{{ item.route_name }}</text>
          <view class="card-info">
            <text class="date">{{ item.departure_date }}出发</text>
            <text class="duration">{{ item.duration_days }}天</text>
            <text class="port">{{ item.departure_port }}</text>
          </view>
          <view class="card-footer">
            <view class="price">
              <text class="price-label">起</text>
              <text class="price-value">{{ item.min_price_display }}</text>
              <text class="price-unit">/人</text>
            </view>
            <text v-if="item.promo_tag" class="promo-tag">{{ item.promo_tag }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Load More -->
    <view v-if="hasMore && !isLoading" class="load-more" @tap="loadMore">
      <text>加载更多</text>
    </view>
    <view v-if="isLoading && results.length > 0" class="loading-more">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { searchSailings, getCruiseLines } from '../../api/cruise'
import type { SailingItem, CruiseLine, CruiseSearchFilters } from '../../shared/types/cruise'

// ----------------------------------------------------------------
// Static option lists
// ----------------------------------------------------------------
const routeAreas = ['东南亚', '东北亚', '地中海', '加勒比海', '北欧', '阿拉斯加']
const departurePorts = ['上海', '天津', '深圳', '新加坡']
const durationOptions = [
  { label: '2-4天', value: 3 },
  { label: '5-7天', value: 6 },
  { label: '8-14天', value: 10 },
  { label: '15天+', value: 15 },
]
const sortOptions = [
  { label: '默认', value: '' },
  { label: '价格↑', value: 'price_asc' },
  { label: '价格↓', value: 'price_desc' },
  { label: '日期', value: 'date_asc' },
  { label: '天数', value: 'duration_asc' },
]

// ----------------------------------------------------------------
// State
// ----------------------------------------------------------------
const filters = reactive<CruiseSearchFilters>({
  route_area: '',
  departure_port: '',
  date_from: '',
  date_to: '',
  duration_days: 0,
  cruise_line_id: 0,
  sort_by: '',
  page: 1,
  page_size: 20,
})

const results = ref<SailingItem[]>([])
const cruiseLines = ref<CruiseLine[]>([])
const isLoading = ref(false)
const total = ref(0)
const hasMore = computed(() => results.value.length < total.value)

const hasDateFilter = computed(() => !!filters.date_from || !!filters.date_to)

// ----------------------------------------------------------------
// Filter helpers
// ----------------------------------------------------------------
const toggleFilter = (key: 'route_area' | 'departure_port', value: string) => {
  if (filters[key] === value) {
    filters[key] = ''
  } else {
    filters[key] = value
  }
  filters.page = 1
  doSearch()
}

const toggleDuration = (value: number) => {
  filters.duration_days = filters.duration_days === value ? 0 : value
  filters.page = 1
  doSearch()
}

const toggleCruiseLine = (id: number) => {
  filters.cruise_line_id = filters.cruise_line_id === id ? 0 : id
  filters.page = 1
  doSearch()
}

const changeSort = (value: string) => {
  filters.sort_by = value as any
  filters.page = 1
  doSearch()
}

// ----------------------------------------------------------------
// Date picker
// ----------------------------------------------------------------
const pickDate = (field: 'date_from' | 'date_to') => {
  // #ifdef MP-WEIXIN
  uni.chooseDate({
    success: (res) => {
      ;(filters as any)[field] = res.value
      filters.page = 1
      doSearch()
    },
  })
  // #endif

  // #ifdef H5
  // H5 fallback — use input[type=date] or simple prompt
  const today = new Date().toISOString().split('T')[0]
  ;(filters as any)[field] = today
  filters.page = 1
  doSearch()
  // #endif
}

const clearDates = () => {
  filters.date_from = ''
  filters.date_to = ''
  filters.page = 1
  doSearch()
}

// ----------------------------------------------------------------
// Search
// ----------------------------------------------------------------
const doSearch = async () => {
  isLoading.value = true
  try {
    const res = await searchSailings(filters)
    if (filters.page === 1) {
      results.value = res.items || []
    } else {
      results.value = [...results.value, ...(res.items || [])]
    }
    total.value = res.total || 0
  } catch (e) {
    console.error('[cruise/search] error', e)
    if (filters.page === 1) {
      results.value = []
      total.value = 0
    }
  } finally {
    isLoading.value = false
  }
}

const loadMore = () => {
  filters.page = (filters.page || 1) + 1
  doSearch()
}

// ----------------------------------------------------------------
// Navigation
// ----------------------------------------------------------------
const goToDetail = (item: SailingItem) => {
  uni.navigateTo({
    url: `/pages/cruise/sailing-detail?sailing_id=${item.sailing_id}`,
  })
}

// ----------------------------------------------------------------
// Init
// ----------------------------------------------------------------
onMounted(async () => {
  // Fetch cruise lines in parallel with first search
  const [_lines] = await Promise.allSettled([
    getCruiseLines(),
    doSearch(),
  ])
  if (_lines.status === 'fulfilled') {
    cruiseLines.value = _lines.value
  }
})
</script>

<style scoped>
.cruise-search {
  background: #f5f5f5;
  min-height: 100vh;
}

/* Header */
.header {
  background: linear-gradient(135deg, #0e7490 0%, #06b6d4 100%);
  padding: 40rpx 30rpx 30rpx;
}
.title {
  display: block;
  font-size: 44rpx;
  font-weight: 700;
  color: #fff;
}
.subtitle {
  display: block;
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 8rpx;
}

/* Filter rows */
.filter-scroll {
  white-space: nowrap;
  background: #fff;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}
.filter-scroll-inline {
  white-space: nowrap;
}
.filter-row {
  background: #fff;
  padding: 12rpx 0;
  border-bottom: 1rpx solid #f0f0f0;
}
.filter-tags {
  display: inline-flex;
  gap: 14rpx;
  padding: 0 24rpx;
}
.tag-item {
  display: inline-block;
  padding: 12rpx 24rpx;
  border-radius: 32rpx;
  background: #f0f2f5;
  font-size: 24rpx;
  color: #666;
  flex-shrink: 0;
}
.tag-item.active {
  background: #0e7490;
  color: #fff;
}
.tag-sm {
  padding: 8rpx 20rpx;
  font-size: 22rpx;
}

/* Date picker */
.date-picker-row {
  display: flex;
  align-items: center;
  background: #fff;
  padding: 20rpx 24rpx;
  gap: 16rpx;
  border-bottom: 1rpx solid #f0f0f0;
}
.date-field {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 16rpx 20rpx;
  background: #f8f9fa;
  border-radius: 12rpx;
  border: 1rpx solid #e8e8e8;
}
.date-label {
  font-size: 20rpx;
  color: #999;
}
.date-value {
  font-size: 26rpx;
  color: #333;
  margin-top: 4rpx;
}
.date-sep {
  color: #ccc;
  font-size: 28rpx;
}
.date-clear {
  padding: 12rpx 20rpx;
  background: #fff0e6;
  border-radius: 8rpx;
}
.date-clear text {
  font-size: 22rpx;
  color: #ff6b35;
}

/* Sort bar */
.sort-bar {
  display: flex;
  align-items: center;
  background: #fff;
  padding: 16rpx 24rpx;
  gap: 24rpx;
  border-bottom: 1rpx solid #eee;
}
.sort-item {
  font-size: 24rpx;
  color: #999;
}
.sort-item.active {
  color: #0e7490;
  font-weight: 600;
}
.result-count {
  margin-left: auto;
  font-size: 22rpx;
  color: #bbb;
}

/* Sailing cards */
.sailing-list {
  padding: 24rpx;
}
.sailing-card {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  margin-bottom: 24rpx;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.05);
}
.card-map {
  width: 100%;
  height: 240rpx;
}
.card-body {
  padding: 24rpx;
}
.ship-name {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #1a1a2e;
}
.route-name {
  display: block;
  font-size: 26rpx;
  color: #666;
  margin-top: 8rpx;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.card-info {
  display: flex;
  gap: 24rpx;
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #999;
}
.card-info .duration {
  color: #0e7490;
  font-weight: 600;
}
.card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16rpx;
  padding-top: 16rpx;
  border-top: 1rpx solid #f0f0f0;
}
.price {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
}
.price-label {
  font-size: 22rpx;
  color: #dc2626;
}
.price-value {
  font-size: 36rpx;
  font-weight: 700;
  color: #dc2626;
}
.price-unit {
  font-size: 22rpx;
  color: #999;
}
.promo-tag {
  background: linear-gradient(135deg, #dc2626, #f59e0b);
  color: #fff;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  font-size: 22rpx;
  font-weight: 600;
}

/* Loading / Empty */
.loading, .loading-more {
  text-align: center;
  padding: 40rpx 0;
  color: #999;
}
.skeleton-card {
  height: 300rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: 16rpx;
  margin: 24rpx;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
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
.empty-tip {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
}
.load-more {
  text-align: center;
  padding: 30rpx;
  color: #0e7490;
  font-size: 28rpx;
}
</style>
