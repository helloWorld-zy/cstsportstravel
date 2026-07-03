<template>
  <div class="statistics">
    <div class="page-header">
      <h2>数据统计</h2>
      <el-radio-group v-model="timeRange" @change="loadStatistics">
        <el-radio-button value="today">今日</el-radio-button>
        <el-radio-button value="week">本周</el-radio-button>
        <el-radio-button value="month">本月</el-radio-button>
        <el-radio-button value="year">本年</el-radio-button>
      </el-radio-group>
    </div>

    <!-- Loading -->
    <div v-if="loading">
      <el-row :gutter="16">
        <el-col :span="6" v-for="i in 4" :key="i">
          <el-skeleton :rows="2" animated />
        </el-col>
      </el-row>
    </div>

    <template v-else>
      <!-- Core metrics cards -->
      <div class="metrics-grid">
        <el-card class="metric-card">
          <div class="metric-icon sales">
            <el-icon><ShoppingCart /></el-icon>
          </div>
          <div class="metric-info">
            <span class="metric-label">订单量</span>
            <span class="metric-value">{{ stats.orderCount || 0 }}</span>
            <span class="metric-trend" :class="stats.orderTrend >= 0 ? 'up' : 'down'">
              {{ stats.orderTrend >= 0 ? '↑' : '↓' }}{{ Math.abs(stats.orderTrend || 0) }}%
            </span>
          </div>
        </el-card>

        <el-card class="metric-card">
          <div class="metric-icon revenue">
            <el-icon><Money /></el-icon>
          </div>
          <div class="metric-info">
            <span class="metric-label">销售额</span>
            <span class="metric-value">¥{{ formatMoney(stats.totalRevenue) }}</span>
            <span class="metric-trend" :class="stats.revenueTrend >= 0 ? 'up' : 'down'">
              {{ stats.revenueTrend >= 0 ? '↑' : '↓' }}{{ Math.abs(stats.revenueTrend || 0) }}%
            </span>
          </div>
        </el-card>

        <el-card class="metric-card">
          <div class="metric-icon income">
            <el-icon><Wallet /></el-icon>
          </div>
          <div class="metric-info">
            <span class="metric-label">净收入</span>
            <span class="metric-value">¥{{ formatMoney(stats.netIncome) }}</span>
            <span class="metric-trend" :class="stats.incomeTrend >= 0 ? 'up' : 'down'">
              {{ stats.incomeTrend >= 0 ? '↑' : '↓' }}{{ Math.abs(stats.incomeTrend || 0) }}%
            </span>
          </div>
        </el-card>

        <el-card class="metric-card">
          <div class="metric-icon rating">
            <el-icon><Star /></el-icon>
          </div>
          <div class="metric-info">
            <span class="metric-label">平均评分</span>
            <span class="metric-value">{{ stats.avgRating?.toFixed(1) || '-' }}</span>
            <span class="metric-sub">共{{ stats.reviewCount || 0 }}条评价</span>
          </div>
        </el-card>
      </div>

      <!-- Charts placeholder -->
      <el-row :gutter="16" class="chart-row">
        <el-col :span="16">
          <el-card>
            <template #header>
              <span>销售趋势</span>
            </template>
            <div class="chart-placeholder">
              <div class="trend-bars">
                <div
                  v-for="(item, index) in trendData"
                  :key="index"
                  class="trend-bar-item"
                >
                  <div class="bar-wrapper">
                    <div
                      class="bar"
                      :style="{ height: `${(item.value / maxTrend) * 100}%` }"
                    />
                  </div>
                  <span class="bar-label">{{ item.label }}</span>
                </div>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card>
            <template #header>
              <span>产品排行</span>
            </template>
            <div v-if="topProducts.length === 0" class="empty-chart">
              <el-empty description="暂无数据" :image-size="80" />
            </div>
            <div v-else class="product-ranking">
              <div
                v-for="(item, index) in topProducts"
                :key="item.product_id"
                class="ranking-item"
              >
                <span class="rank" :class="{ top: index < 3 }">{{ index + 1 }}</span>
                <span class="name">{{ item.product_name }}</span>
                <span class="count">{{ item.order_count }}单</span>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- Review summary -->
      <el-card class="review-card">
        <template #header>
          <span>评价概览</span>
        </template>
        <el-row :gutter="24">
          <el-col :span="6">
            <div class="review-score">
              <span class="score">{{ stats.avgRating?.toFixed(1) || '-' }}</span>
              <el-rate v-model="stats.avgRating" disabled allow-half />
              <span class="review-count">共{{ stats.reviewCount || 0 }}条评价</span>
            </div>
          </el-col>
          <el-col :span="18">
            <div class="rating-bars">
              <div v-for="star in [5, 4, 3, 2, 1]" :key="star" class="rating-bar-row">
                <span class="star-label">{{ star }}星</span>
                <el-progress
                  :percentage="getRatingPercent(star)"
                  :stroke-width="12"
                  :show-text="false"
                  :color="star >= 4 ? '#059669' : star >= 3 ? '#f59e0b' : '#ef4444'"
                />
                <span class="rating-count">{{ stats.ratingDistribution?.[star] || 0 }}</span>
              </div>
            </div>
          </el-col>
        </el-row>
      </el-card>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { ShoppingCart, Money, Wallet, Star } from '@element-plus/icons-vue'
import { supplierApi } from '@/api/supplier/request'

interface Stats {
  orderCount: number
  totalRevenue: number
  netIncome: number
  avgRating: number
  reviewCount: number
  orderTrend: number
  revenueTrend: number
  incomeTrend: number
  ratingDistribution: Record<number, number>
}

interface TrendItem {
  label: string
  value: number
}

interface TopProduct {
  product_id: number
  product_name: string
  order_count: number
}

const loading = ref(true)
const timeRange = ref('month')
const stats = reactive<Stats>({
  orderCount: 0,
  totalRevenue: 0,
  netIncome: 0,
  avgRating: 0,
  reviewCount: 0,
  orderTrend: 0,
  revenueTrend: 0,
  incomeTrend: 0,
  ratingDistribution: {},
})

const trendData = ref<TrendItem[]>([])
const topProducts = ref<TopProduct[]>([])

const maxTrend = computed(() => Math.max(...trendData.value.map(i => i.value), 1))

const getRatingPercent = (star: number) => {
  const total = stats.reviewCount || 1
  return Math.round(((stats.ratingDistribution?.[star] || 0) / total) * 100)
}

const formatMoney = (val: number) => {
  if (!val) return '0.00'
  if (val >= 10000) return (val / 10000).toFixed(2) + '万'
  return val.toFixed(2)
}

const loadStatistics = async () => {
  loading.value = true
  try {
    const res = await supplierApi.get<Stats>('/statistics', {
      params: { range: timeRange.value },
    })
    Object.assign(stats, res)
  } catch (err: any) {
    ElMessage.error(err.message || '加载统计数据失败')
  } finally {
    loading.value = false
  }
}

const loadTrend = async () => {
  try {
    const res = await supplierApi.get<{ items: TrendItem[] }>('/statistics/trend', {
      params: { range: timeRange.value },
    })
    trendData.value = res.items || []
  } catch {
    trendData.value = []
  }
}

const loadTopProducts = async () => {
  try {
    const res = await supplierApi.get<{ items: TopProduct[] }>('/statistics/top-products', {
      params: { range: timeRange.value, limit: 10 },
    })
    topProducts.value = res.items || []
  } catch {
    topProducts.value = []
  }
}

onMounted(() => {
  loadStatistics()
  loadTrend()
  loadTopProducts()
})
</script>

<style scoped>
.statistics { padding: 0; }
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}

.metric-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px;
}

.metric-icon {
  width: 52px;
  height: 52px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  color: #fff;
  flex-shrink: 0;
}

.metric-icon.sales { background: linear-gradient(135deg, #3b82f6, #2563eb); }
.metric-icon.revenue { background: linear-gradient(135deg, #059669, #047857); }
.metric-icon.income { background: linear-gradient(135deg, #0891b2, #0e7490); }
.metric-icon.rating { background: linear-gradient(135deg, #f59e0b, #d97706); }

.metric-info { display: flex; flex-direction: column; }
.metric-label { font-size: 13px; color: #64748b; }
.metric-value { font-size: 24px; font-weight: 700; color: #1e293b; margin: 4px 0; }
.metric-trend { font-size: 12px; font-weight: 600; }
.metric-trend.up { color: #059669; }
.metric-trend.down { color: #ef4444; }
.metric-sub { font-size: 12px; color: #94a3b8; }

.chart-row { margin-bottom: 20px; }

.chart-placeholder { min-height: 260px; padding: 16px 0; }

.trend-bars {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  height: 220px;
  padding: 0 8px;
}

.trend-bar-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}

.bar-wrapper {
  width: 100%;
  height: 180px;
  display: flex;
  align-items: flex-end;
}

.bar {
  width: 100%;
  background: linear-gradient(180deg, #0891b2 0%, #06b6d4 100%);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  transition: height 0.3s;
}

.bar-label { font-size: 11px; color: #94a3b8; }

.empty-chart { min-height: 200px; display: flex; align-items: center; justify-content: center; }

.product-ranking { display: flex; flex-direction: column; gap: 10px; }

.ranking-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid #f1f5f9;
}

.rank {
  width: 24px;
  height: 24px;
  border-radius: 6px;
  background: #f1f5f9;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: 700;
  color: #64748b;
  flex-shrink: 0;
}

.rank.top { background: linear-gradient(135deg, #f59e0b, #d97706); color: #fff; }
.name { flex: 1; font-size: 13px; color: #334155; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.count { font-size: 13px; color: #64748b; flex-shrink: 0; }

.review-card { margin-bottom: 20px; }
.review-score {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}
.score { font-size: 48px; font-weight: 800; color: #f59e0b; }
.review-count { font-size: 13px; color: #94a3b8; }

.rating-bars { display: flex; flex-direction: column; gap: 8px; }
.rating-bar-row { display: flex; align-items: center; gap: 12px; }
.star-label { width: 32px; font-size: 13px; color: #64748b; flex-shrink: 0; }
.rating-count { width: 40px; font-size: 13px; color: #94a3b8; text-align: right; flex-shrink: 0; }
</style>
