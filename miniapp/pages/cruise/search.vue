<template>
  <view class="cruise-search">
    <!-- Header -->
    <view class="header">
      <text class="title">邮轮旅行</text>
      <text class="subtitle">探索全球精选邮轮航线</text>
    </view>

    <!-- Filter Tags -->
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

    <!-- Sort Bar -->
    <view class="sort-bar">
      <view
        v-for="opt in sortOptions"
        :key="opt.value"
        class="sort-item"
        :class="{ active: filters.sort_by === opt.value }"
        @tap="filters.sort_by = opt.value; doSearch()"
      >
        <text>{{ opt.label }}</text>
      </view>
    </view>

    <!-- Results -->
    <view v-if="isLoading" class="loading">
      <view v-for="i in 3" :key="i" class="skeleton-card" />
    </view>

    <view v-else-if="results.length === 0" class="empty">
      <text>暂无符合条件的邮轮航次</text>
    </view>

    <view v-else class="sailing-list">
      <view
        v-for="item in results"
        :key="item.sailing_id"
        class="sailing-card"
        @tap="goToDetail(item.sailing_id)"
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
  </view>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'

interface SailingItem {
  sailing_id: number
  sailing_number: string
  route_name: string
  ship_name_cn: string
  departure_date: string
  duration_days: number
  departure_port: string
  min_price_display: string
  route_map_url?: string
  promo_tag?: string
}

const routeAreas = ['东南亚', '东北亚', '地中海', '加勒比海', '北欧', '阿拉斯加']
const departurePorts = ['上海', '天津', '深圳', '新加坡']
const sortOptions = [
  { label: '默认', value: '' },
  { label: '价格↑', value: 'price_asc' },
  { label: '价格↓', value: 'price_desc' },
  { label: '日期', value: 'date_asc' },
]

const filters = reactive({
  route_area: '',
  departure_port: '',
  sort_by: '',
  page: 1,
  page_size: 20,
})

const results = ref<SailingItem[]>([])
const isLoading = ref(false)
const total = ref(0)
const hasMore = ref(false)

const toggleFilter = (key: string, value: string) => {
  if ((filters as any)[key] === value) {
    ;(filters as any)[key] = ''
  } else {
    ;(filters as any)[key] = value
  }
  filters.page = 1
  doSearch()
}

const doSearch = async () => {
  isLoading.value = true
  try {
    const params = new URLSearchParams()
    if (filters.route_area) params.append('route_area', filters.route_area)
    if (filters.departure_port) params.append('departure_port', filters.departure_port)
    if (filters.sort_by) params.append('sort_by', filters.sort_by)
    params.append('page', String(filters.page))
    params.append('page_size', String(filters.page_size))

    const res = await uni.request({
      url: `/api/v1/cruise/search?${params.toString()}`,
      method: 'GET',
    })

    const data = (res as any).data
    if (filters.page === 1) {
      results.value = data?.items || []
    } else {
      results.value = [...results.value, ...(data?.items || [])]
    }
    total.value = data?.total || 0
    hasMore.value = results.value.length < total.value
  } catch (e) {
    console.error('search error', e)
  } finally {
    isLoading.value = false
  }
}

const loadMore = () => {
  filters.page++
  doSearch()
}

const goToDetail = (id: number) => {
  uni.navigateTo({ url: `/pages/cruise/detail?sailing_id=${id}` })
}

onMounted(() => {
  doSearch()
})
</script>

<style scoped>
.cruise-search {
  background: #f5f5f5;
  min-height: 100vh;
}
.header {
  background: linear-gradient(135deg, #4a6cf7 0%, #6b8cff 100%);
  padding: 40rpx 30rpx;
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
  color: rgba(255,255,255,0.8);
  margin-top: 8rpx;
}
.filter-scroll {
  white-space: nowrap;
  background: #fff;
  padding: 20rpx 0;
}
.filter-tags {
  display: inline-flex;
  gap: 16rpx;
  padding: 0 24rpx;
}
.tag-item {
  display: inline-block;
  padding: 12rpx 24rpx;
  border-radius: 32rpx;
  background: #f0f2f5;
  font-size: 24rpx;
  color: #666;
}
.tag-item.active {
  background: #4a6cf7;
  color: #fff;
}
.sort-bar {
  display: flex;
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
  color: #4a6cf7;
  font-weight: 600;
}
.sailing-list {
  padding: 24rpx;
}
.sailing-card {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
  margin-bottom: 24rpx;
  box-shadow: 0 2rpx 12rpx rgba(0,0,0,0.05);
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
}
.card-info {
  display: flex;
  gap: 24rpx;
  margin-top: 16rpx;
  font-size: 24rpx;
  color: #999;
}
.card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16rpx;
}
.price {
  display: flex;
  align-items: baseline;
  gap: 4rpx;
}
.price-label {
  font-size: 22rpx;
  color: #ff6b35;
}
.price-value {
  font-size: 36rpx;
  font-weight: 700;
  color: #ff6b35;
}
.price-unit {
  font-size: 22rpx;
  color: #999;
}
.promo-tag {
  background: #fff0e6;
  color: #ff6b35;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  font-size: 22rpx;
}
.loading, .empty {
  text-align: center;
  padding: 80rpx 0;
  color: #999;
}
.skeleton-card {
  height: 300rpx;
  background: #eee;
  border-radius: 16rpx;
  margin: 24rpx;
}
.load-more {
  text-align: center;
  padding: 30rpx;
  color: #4a6cf7;
  font-size: 28rpx;
}
</style>
