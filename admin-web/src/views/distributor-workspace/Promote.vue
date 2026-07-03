<template>
  <div class="distributor-promote">
    <!-- Header with search and filter -->
    <el-card class="filter-card" shadow="hover">
      <div class="filter-bar">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索产品名称"
          prefix-icon="Search"
          clearable
          class="search-input"
          @input="handleSearch"
        />
        <el-select v-model="categoryFilter" placeholder="品类筛选" clearable @change="loadProducts">
          <el-option label="境内游" value="domestic" />
          <el-option label="出境游" value="outbound" />
          <el-option label="邮轮游" value="cruise" />
        </el-select>
        <el-button type="primary" @click="showProductSelector = true">
          <el-icon><Plus /></el-icon>
          推广新产品
        </el-button>
      </div>
    </el-card>

    <!-- Stats overview -->
    <div class="stats-overview">
      <el-card shadow="hover">
        <div class="stats-row">
          <div class="stat-item">
            <span class="stat-value">{{ stats.totalClicks }}</span>
            <span class="stat-label">总点击量</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ stats.totalOrders }}</span>
            <span class="stat-label">总订单数</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">¥{{ formatMoney(stats.totalAmount) }}</span>
            <span class="stat-label">总成交额</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{{ stats.conversionRate }}%</span>
            <span class="stat-label">转化率</span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Product list with promotion links -->
    <div class="product-list">
      <el-card
        v-for="product in filteredProducts"
        :key="product.id"
        class="product-card"
        shadow="hover"
      >
        <div class="product-main">
          <div class="product-image">
            <img :src="product.thumbnail || '/images/placeholder.png'" :alt="product.name" />
            <el-tag :type="categoryTag(product.category)" size="small" class="category-tag">
              {{ categoryName(product.category) }}
            </el-tag>
          </div>
          <div class="product-info">
            <h3 class="product-name">{{ product.name }}</h3>
            <div class="product-meta">
              <span>{{ product.departureCity }}出发</span>
              <span>{{ product.days }}天</span>
              <span class="price">¥{{ product.price }}</span>
            </div>
            <div class="commission-info">
              <span class="commission-rate">佣金比例: {{ product.commissionRate }}%</span>
              <span class="commission-amount">预估佣金: ¥{{ formatMoney(product.price * product.commissionRate / 100) }}</span>
            </div>
          </div>
          <div class="product-stats">
            <div class="mini-stat">
              <span class="mini-value">{{ product.clickCount || 0 }}</span>
              <span class="mini-label">点击</span>
            </div>
            <div class="mini-stat">
              <span class="mini-value">{{ product.orderCount || 0 }}</span>
              <span class="mini-label">订单</span>
            </div>
          </div>
        </div>

        <!-- Promotion link section -->
        <div class="promotion-section">
          <div v-if="product.shortLink" class="link-row">
            <el-input
              :model-value="product.shortLink"
              readonly
              class="link-input"
            >
              <template #prepend>推广链接</template>
            </el-input>
            <el-button @click="copyLink(product.shortLink)" class="action-btn">
              <el-icon><CopyDocument /></el-icon>
              复制
            </el-button>
            <el-button @click="shareToWechat(product)" class="action-btn wechat">
              分享微信
            </el-button>
            <el-dropdown @command="(size: number) => downloadQR(product, size)">
              <el-button class="action-btn">
                <el-icon><Download /></el-icon>
                二维码
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item :command="300">300×300</el-dropdown-item>
                  <el-dropdown-item :command="500">500×500</el-dropdown-item>
                  <el-dropdown-item :command="800">800×800</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
          <div v-else class="no-link">
            <el-button type="primary" @click="generateLink(product)" :loading="product.generating">
              生成推广链接
            </el-button>
          </div>
        </div>
      </el-card>

      <el-empty v-if="!filteredProducts.length" description="暂无推广产品" />
    </div>

    <!-- Pagination -->
    <div class="pagination" v-if="total > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        @current-change="loadProducts"
      />
    </div>

    <!-- Product selector dialog -->
    <el-dialog
      v-model="showProductSelector"
      title="选择推广产品"
      width="600px"
    >
      <el-input
        v-model="selectorSearch"
        placeholder="搜索产品名称"
        prefix-icon="Search"
        clearable
        class="mb-4"
      />
      <div class="selector-list">
        <div
          v-for="product in availableProducts"
          :key="product.id"
          class="selector-item"
          @click="selectProduct(product)"
        >
          <div class="selector-name">{{ product.name }}</div>
          <div class="selector-meta">{{ product.departureCity }} · {{ product.days }}天 · ¥{{ product.price }}</div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Plus, CopyDocument, Download, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { distributorApi } from '@/api/distributor/request'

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
  qrCodeUrl?: string
  clickCount: number
  orderCount: number
  generating?: boolean
}

const products = ref<PromotionProduct[]>([])
const availableProducts = ref<any[]>([])
const searchKeyword = ref('')
const categoryFilter = ref('')
const selectorSearch = ref('')
const showProductSelector = ref(false)
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)

const stats = ref({
  totalClicks: 0,
  totalOrders: 0,
  totalAmount: 0,
  conversionRate: 0,
})

const filteredProducts = computed(() => {
  let list = products.value
  if (searchKeyword.value) {
    const kw = searchKeyword.value.toLowerCase()
    list = list.filter(p => p.name.toLowerCase().includes(kw))
  }
  return list
})

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function categoryTag(cat: string): string {
  const map: Record<string, string> = { domestic: 'success', outbound: 'primary', cruise: 'warning' }
  return map[cat] || 'info'
}

function categoryName(cat: string): string {
  const map: Record<string, string> = { domestic: '境内游', outbound: '出境游', cruise: '邮轮游' }
  return map[cat] || cat
}

async function loadProducts() {
  try {
    const res = await distributorApi.get<any>('/promotion-links', {
      params: {
        category: categoryFilter.value || undefined,
        page: currentPage.value,
        pageSize: pageSize.value,
      },
    })
    products.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load products:', err)
  }
}

async function loadStats() {
  try {
    const res = await distributorApi.get<any>('/promotion-stats', {
      params: { period: 'last30days' },
    })
    stats.value = res
  } catch (err) {
    console.error('Failed to load stats:', err)
  }
}

async function generateLink(product: PromotionProduct) {
  product.generating = true
  try {
    const res = await distributorApi.post<any>('/promotion-links', { productId: product.id })
    product.shortLink = res.shortLink
    product.qrCodeUrl = res.qrCodeUrl
    ElMessage.success('推广链接已生成')
  } catch (err: any) {
    ElMessage.error(err.message || '生成失败')
  } finally {
    product.generating = false
  }
}

async function copyLink(link: string) {
  try {
    await navigator.clipboard.writeText(link)
    ElMessage.success('链接已复制到剪贴板')
  } catch {
    // Fallback for older browsers
    const textarea = document.createElement('textarea')
    textarea.value = link
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
    ElMessage.success('链接已复制到剪贴板')
  }
}

function shareToWechat(product: PromotionProduct) {
  // Trigger WeChat share dialog
  // In production, this uses WeChat JS-SDK
  ElMessage.info('请在微信环境中使用分享功能')
}

async function downloadQR(product: PromotionProduct, size: number) {
  if (!product.qrCodeUrl) {
    ElMessage.warning('请先生成推广链接')
    return
  }
  try {
    const url = `${product.qrCodeUrl}?size=${size}`
    const link = document.createElement('a')
    link.href = url
    link.download = `qr-${product.id}-${size}x${size}.png`
    link.click()
    ElMessage.success(`${size}×${size} 二维码已下载`)
  } catch (err: any) {
    ElMessage.error('下载失败')
  }
}

async function selectProduct(product: any) {
  showProductSelector.value = false
  // Generate link for the selected product
  try {
    const res = await distributorApi.post<any>('/promotion-links', { productId: product.id })
    products.value.unshift({
      ...product,
      shortLink: res.shortLink,
      qrCodeUrl: res.qrCodeUrl,
      clickCount: 0,
      orderCount: 0,
    })
    ElMessage.success('推广链接已生成')
  } catch (err: any) {
    ElMessage.error(err.message || '生成失败')
  }
}

function handleSearch() {
  // Client-side filtering via computed
}

onMounted(() => {
  loadProducts()
  loadStats()
})
</script>

<style scoped>
.distributor-promote {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.filter-bar {
  display: flex;
  gap: 12px;
  align-items: center;
}

.search-input {
  width: 280px;
}

.stats-overview :deep(.el-card__body) {
  padding: 20px;
}

.stats-row {
  display: flex;
  gap: 48px;
}

.stat-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.stat-value {
  font-size: 22px;
  font-weight: 800;
  color: #1e293b;
}

.stat-label {
  font-size: 13px;
  color: #64748b;
}

.product-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.product-card {
  border-radius: 12px !important;
}

.product-main {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}

.product-image {
  width: 120px;
  height: 80px;
  border-radius: 8px;
  overflow: hidden;
  flex-shrink: 0;
  position: relative;
}

.product-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.category-tag {
  position: absolute;
  top: 4px;
  left: 4px;
}

.product-info {
  flex: 1;
  min-width: 0;
}

.product-name {
  font-size: 15px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-meta {
  display: flex;
  gap: 16px;
  font-size: 13px;
  color: #64748b;
  margin-bottom: 8px;
}

.product-meta .price {
  color: #ef4444;
  font-weight: 700;
}

.commission-info {
  display: flex;
  gap: 16px;
  font-size: 13px;
}

.commission-rate {
  color: #3b82f6;
  font-weight: 600;
}

.commission-amount {
  color: #059669;
  font-weight: 600;
}

.product-stats {
  display: flex;
  gap: 20px;
  flex-shrink: 0;
}

.mini-stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.mini-value {
  font-size: 18px;
  font-weight: 800;
  color: #1e293b;
}

.mini-label {
  font-size: 11px;
  color: #94a3b8;
}

.promotion-section {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #f1f5f9;
}

.link-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.link-input {
  flex: 1;
}

.action-btn {
  flex-shrink: 0;
}

.action-btn.wechat {
  color: #07c160;
  border-color: #07c160;
}

.no-link {
  text-align: center;
}

.selector-list {
  max-height: 400px;
  overflow-y: auto;
}

.selector-item {
  padding: 12px 16px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.2s;
}

.selector-item:hover {
  background: #f1f5f9;
}

.selector-name {
  font-size: 14px;
  font-weight: 600;
  color: #1e293b;
  margin-bottom: 4px;
}

.selector-meta {
  font-size: 12px;
  color: #64748b;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}

.mb-4 {
  margin-bottom: 16px;
}
</style>
