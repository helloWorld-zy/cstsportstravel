<template>
  <view class="distributor-promote">
    <!-- Stats overview -->
    <view class="stats-bar">
      <view class="stat">
        <text class="stat-val">{{ stats.totalClicks }}</text>
        <text class="stat-lab">点击量</text>
      </view>
      <view class="stat">
        <text class="stat-val">{{ stats.totalOrders }}</text>
        <text class="stat-lab">订单数</text>
      </view>
      <view class="stat">
        <text class="stat-val">¥{{ formatMoney(stats.totalAmount) }}</text>
        <text class="stat-lab">成交额</text>
      </view>
    </view>

    <!-- Category filter -->
    <view class="filter-bar">
      <view
        v-for="cat in categories"
        :key="cat.value"
        class="filter-tag"
        :class="{ active: selectedCategory === cat.value }"
        @tap="selectedCategory = cat.value; loadProducts()"
      >
        <text>{{ cat.label }}</text>
      </view>
    </view>

    <!-- Product list -->
    <view class="product-list">
      <view
        v-for="product in products"
        :key="product.id"
        class="product-card"
      >
        <view class="product-main">
          <image
            :src="product.thumbnail || '/images/placeholder.png'"
            class="product-thumb"
            mode="aspectFill"
          />
          <view class="product-info">
            <text class="product-name">{{ product.name }}</text>
            <text class="product-meta">{{ product.departureCity }} · {{ product.days }}天 · ¥{{ product.price }}</text>
            <text class="commission-info">佣金 {{ product.commissionRate }}% · 预估 ¥{{ formatMoney(product.price * product.commissionRate / 100) }}</text>
          </view>
        </view>

        <view class="product-stats">
          <text class="mini-stat">{{ product.clickCount || 0 }} 点击</text>
          <text class="mini-stat">{{ product.orderCount || 0 }} 订单</text>
        </view>

        <!-- Actions -->
        <view class="product-actions">
          <view v-if="product.shortLink" class="action-row">
            <view class="copy-btn" @tap="copyLink(product.shortLink)">
              <text>复制链接</text>
            </view>
            <view class="share-btn" @tap="shareProduct(product)">
              <text>分享</text>
            </view>
            <view class="qr-btn" @tap="showQR(product)">
              <text>二维码</text>
            </view>
          </view>
          <view v-else class="generate-btn" @tap="generateLink(product)">
            <text>生成推广链接</text>
          </view>
        </view>
      </view>

      <view v-if="!products.length" class="empty-state">
        <text>暂无推广产品</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface PromotionProduct {
  id: number
  name: string
  thumbnail: string
  category: string
  departureCity: string
  days: number
  price: number
  commissionRate: number
  shortLink?: string
  clickCount: number
  orderCount: number
}

const products = ref<PromotionProduct[]>([])
const selectedCategory = ref('')
const stats = ref({ totalClicks: 0, totalOrders: 0, totalAmount: 0 })

const categories = [
  { label: '全部', value: '' },
  { label: '境内游', value: 'domestic' },
  { label: '出境游', value: 'outbound' },
  { label: '邮轮游', value: 'cruise' },
]

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

async function loadProducts() {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/promotion-links',
      method: 'GET',
      data: { category: selectedCategory.value || undefined },
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      products.value = res.data.data.items || []
    }
  } catch (err) {
    console.error('Failed to load products:', err)
  }
}

async function generateLink(product: PromotionProduct) {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/promotion-links',
      method: 'POST',
      data: { productId: product.id },
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      product.shortLink = res.data.data.shortLink
      uni.showToast({ title: '链接已生成', icon: 'success' })
    }
  } catch (err) {
    uni.showToast({ title: '生成失败', icon: 'none' })
  }
}

async function copyLink(link: string) {
  uni.setClipboardData({
    data: link,
    success: () => {
      uni.showToast({ title: '已复制', icon: 'success' })
    },
  })
}

function shareProduct(product: PromotionProduct) {
  // Use uni.share for WeChat sharing
  uni.share({
    title: product.name,
    path: product.shortLink,
    imageUrl: product.thumbnail,
  })
}

function showQR(product: PromotionProduct) {
  uni.previewImage({
    urls: [product.shortLink || ''],
  })
}

onMounted(async () => {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/promotion-stats',
      method: 'GET',
      data: { period: 'last30days' },
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      stats.value = res.data.data
    }
  } catch (err) {
    console.error('Failed to load stats:', err)
  }

  loadProducts()
})
</script>

<style scoped>
.distributor-promote {
  padding: 16px;
  background: #f5f5f5;
  min-height: 100vh;
}

.stats-bar {
  display: flex;
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 12px;
}

.stat {
  flex: 1;
  text-align: center;
}

.stat-val {
  font-size: 18px;
  font-weight: bold;
  color: #1e293b;
  display: block;
  margin-bottom: 4px;
}

.stat-lab {
  font-size: 12px;
  color: #999;
}

.filter-bar {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.filter-tag {
  padding: 6px 16px;
  background: #fff;
  border-radius: 20px;
  font-size: 13px;
  color: #666;
}

.filter-tag.active {
  background: #3b82f6;
  color: #fff;
}

.product-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.product-card {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
}

.product-main {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}

.product-thumb {
  width: 80px;
  height: 60px;
  border-radius: 8px;
  flex-shrink: 0;
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 14px;
  font-weight: 600;
  color: #1e293b;
  display: block;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta {
  font-size: 12px;
  color: #666;
  display: block;
  margin-bottom: 4px;
}

.commission-info {
  font-size: 12px;
  color: #3b82f6;
  font-weight: 600;
  display: block;
}

.product-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
}

.mini-stat {
  font-size: 12px;
  color: #999;
}

.product-actions {
  border-top: 1px solid #f0f0f0;
  padding-top: 12px;
}

.action-row {
  display: flex;
  gap: 8px;
}

.copy-btn,
.share-btn,
.qr-btn,
.generate-btn {
  flex: 1;
  text-align: center;
  padding: 8px;
  border-radius: 6px;
  font-size: 13px;
}

.copy-btn {
  background: #eff6ff;
  color: #3b82f6;
}

.share-btn {
  background: #f0fdf4;
  color: #059669;
}

.qr-btn {
  background: #fef3c7;
  color: #d97706;
}

.generate-btn {
  background: #3b82f6;
  color: #fff;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
  font-size: 14px;
}
</style>
