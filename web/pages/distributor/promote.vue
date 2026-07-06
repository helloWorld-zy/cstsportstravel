<template>
  <div class="promote-page">
    <!-- Stats overview -->
    <div class="stats-bar">
      <div class="stat-card">
        <div class="stat-value">{{ stats.totalClicks }}</div>
        <div class="stat-label">点击量</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ stats.totalOrders }}</div>
        <div class="stat-label">订单数</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">¥{{ formatMoney(stats.totalAmount) }}</div>
        <div class="stat-label">成交额</div>
      </div>
    </div>

    <!-- Category filter -->
    <div class="filter-bar">
      <button
        v-for="cat in categories"
        :key="cat.value"
        class="filter-tag"
        :class="{ active: selectedCategory === cat.value }"
        @click="selectedCategory = cat.value; loadProducts()"
      >
        {{ cat.label }}
      </button>
    </div>

    <!-- Product list -->
    <div class="product-list">
      <div v-for="product in products" :key="product.id" class="product-card">
        <div class="product-main">
          <img :src="product.thumbnail || '/images/placeholder.png'" class="product-thumb" :alt="product.name" />
          <div class="product-info">
            <div class="product-name">{{ product.name }}</div>
            <div class="product-meta">{{ product.departureCity }} · {{ product.days }}天 · ¥{{ product.price }}</div>
            <div class="commission-info">佣金 {{ product.commissionRate }}% · 预估 ¥{{ formatMoney(product.price * product.commissionRate / 100) }}</div>
          </div>
        </div>

        <div class="product-stats">
          <span class="mini-stat">{{ product.clickCount || 0 }} 点击</span>
          <span class="mini-stat">{{ product.orderCount || 0 }} 订单</span>
        </div>

        <!-- Actions -->
        <div class="product-actions">
          <div v-if="product.shortLink" class="action-row">
            <button class="action-btn copy-btn" @click="copyLink(product.shortLink)">复制链接</button>
            <button class="action-btn share-btn" @click="shareProduct(product)">分享</button>
            <button class="action-btn qr-btn" @click="showQR(product)">二维码</button>
          </div>
          <button v-else class="action-btn generate-btn" @click="generateLink(product)">生成推广链接</button>
        </div>
      </div>

      <div v-if="!products.length" class="empty-state">暂无推广产品</div>
    </div>

    <!-- QR Code Modal -->
    <div v-if="qrProduct" class="modal-overlay" @click.self="qrProduct = null">
      <div class="modal-content">
        <h3>{{ qrProduct.name }} - 推广二维码</h3>
        <div class="qr-sizes">
          <div v-for="size in [300, 500, 800]" :key="size" class="qr-size-option">
            <div class="qr-placeholder">{{ size }}×{{ size }}</div>
            <button class="download-btn" @click="downloadQR(size)">下载 {{ size }}px</button>
          </div>
        </div>
        <button class="close-btn" @click="qrProduct = null">关闭</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

definePageMeta({ layout: 'distributor' })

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
const qrProduct = ref<PromotionProduct | null>(null)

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
    const data = await $fetch<any>('/api/v2/distributor/promotion-links', {
      params: { category: selectedCategory.value || undefined },
    })
    products.value = data.items || []
  } catch (err) {
    console.error('Failed to load products:', err)
  }
}

async function generateLink(product: PromotionProduct) {
  try {
    const data = await $fetch<any>('/api/v2/distributor/promotion-links', {
      method: 'POST',
      body: { productId: product.id },
    })
    product.shortLink = data.shortLink
  } catch (err) {
    alert('生成失败')
  }
}

function copyLink(link: string) {
  navigator.clipboard.writeText(link).then(() => {
    alert('已复制到剪贴板')
  })
}

function shareProduct(product: PromotionProduct) {
  if (navigator.share) {
    navigator.share({ title: product.name, url: product.shortLink })
  } else {
    copyLink(product.shortLink || '')
  }
}

function showQR(product: PromotionProduct) {
  qrProduct.value = product
}

function downloadQR(size: number) {
  alert(`下载 ${size}×${size} 二维码`)
}

onMounted(async () => {
  try {
    const data = await $fetch<any>('/api/v2/distributor/promotion-stats', {
      params: { period: 'last30days' },
    })
    stats.value = data
  } catch (err) {
    console.error('Failed to load stats:', err)
  }
  loadProducts()
})
</script>

<style scoped>
.promote-page { display: flex; flex-direction: column; gap: 20px; }

.stats-bar { display: flex; gap: 16px; }

.stat-card {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  text-align: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.stat-value { font-size: 24px; font-weight: 800; color: #1e293b; margin-bottom: 4px; }
.stat-label { font-size: 13px; color: #94a3b8; }

.filter-bar { display: flex; gap: 8px; }

.filter-tag {
  padding: 8px 20px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  font-size: 13px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.filter-tag:hover { border-color: #93c5fd; }
.filter-tag.active { background: #3b82f6; color: #fff; border-color: #3b82f6; }

.product-list { display: flex; flex-direction: column; gap: 16px; }

.product-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.product-main { display: flex; gap: 16px; margin-bottom: 16px; }

.product-thumb {
  width: 100px;
  height: 75px;
  border-radius: 8px;
  object-fit: cover;
  flex-shrink: 0;
}

.product-info { flex: 1; min-width: 0; }

.product-name {
  font-size: 15px;
  font-weight: 700;
  color: #1e293b;
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta { font-size: 13px; color: #64748b; margin-bottom: 4px; }
.commission-info { font-size: 13px; color: #3b82f6; font-weight: 600; }

.product-stats { display: flex; gap: 16px; margin-bottom: 16px; }
.mini-stat { font-size: 13px; color: #94a3b8; }

.product-actions {
  border-top: 1px solid #f1f5f9;
  padding-top: 16px;
}

.action-row { display: flex; gap: 8px; }

.action-btn {
  flex: 1;
  padding: 10px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  border: none;
  cursor: pointer;
  transition: all 0.2s;
}

.copy-btn { background: #eff6ff; color: #3b82f6; }
.copy-btn:hover { background: #dbeafe; }
.share-btn { background: #f0fdf4; color: #059669; }
.share-btn:hover { background: #dcfce7; }
.qr-btn { background: #fef3c7; color: #d97706; }
.qr-btn:hover { background: #fde68a; }
.generate-btn { background: #3b82f6; color: #fff; }
.generate-btn:hover { background: #2563eb; }

.empty-state { text-align: center; padding: 60px; color: #94a3b8; font-size: 15px; }

/* Modal */
.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex; align-items: center; justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: #fff;
  border-radius: 16px;
  padding: 24px;
  max-width: 600px;
  width: 90%;
}

.modal-content h3 { margin: 0 0 20px; font-size: 18px; color: #1e293b; }

.qr-sizes { display: flex; gap: 16px; margin-bottom: 20px; }

.qr-size-option {
  flex: 1;
  text-align: center;
}

.qr-placeholder {
  width: 100%;
  aspect-ratio: 1;
  background: #f1f5f9;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  color: #94a3b8;
  margin-bottom: 8px;
}

.download-btn {
  padding: 8px 16px;
  background: #3b82f6;
  color: #fff;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
}

.close-btn {
  width: 100%;
  padding: 12px;
  background: #f1f5f9;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  color: #64748b;
  cursor: pointer;
}
</style>
