<template>
  <div class="performance-page">
    <!-- Period selector -->
    <div class="period-bar">
      <button
        v-for="p in periods"
        :key="p.value"
        class="period-tag"
        :class="{ active: selectedPeriod === p.value }"
        @click="selectedPeriod = p.value; loadPerformance()"
      >
        {{ p.label }}
      </button>
    </div>

    <!-- Summary cards -->
    <div class="summary-row">
      <div class="summary-card">
        <div class="summary-header">
          <span class="summary-label">今日数据</span>
          <span class="summary-change up" v-if="summary.today.change > 0">+{{ summary.today.change }}%</span>
          <span class="summary-change down" v-else-if="summary.today.change < 0">{{ summary.today.change }}%</span>
        </div>
        <div class="summary-grid">
          <div class="mini-stat">
            <div class="mini-value">{{ summary.today.visitors }}</div>
            <div class="mini-label">访客数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">{{ summary.today.orders }}</div>
            <div class="mini-label">订单数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.today.amount) }}</div>
            <div class="mini-label">成交额</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.today.commission) }}</div>
            <div class="mini-label">佣金</div>
          </div>
        </div>
      </div>

      <div class="summary-card">
        <div class="summary-header">
          <span class="summary-label">本周数据</span>
          <span class="summary-change up" v-if="summary.week.change > 0">+{{ summary.week.change }}%</span>
          <span class="summary-change down" v-else-if="summary.week.change < 0">{{ summary.week.change }}%</span>
        </div>
        <div class="summary-grid">
          <div class="mini-stat">
            <div class="mini-value">{{ summary.week.visitors }}</div>
            <div class="mini-label">访客数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">{{ summary.week.orders }}</div>
            <div class="mini-label">订单数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.week.amount) }}</div>
            <div class="mini-label">成交额</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.week.commission) }}</div>
            <div class="mini-label">佣金</div>
          </div>
        </div>
      </div>

      <div class="summary-card">
        <div class="summary-header">
          <span class="summary-label">本月数据</span>
          <span class="summary-change up" v-if="summary.month.change > 0">+{{ summary.month.change }}%</span>
          <span class="summary-change down" v-else-if="summary.month.change < 0">{{ summary.month.change }}%</span>
        </div>
        <div class="summary-grid">
          <div class="mini-stat">
            <div class="mini-value">{{ summary.month.visitors }}</div>
            <div class="mini-label">访客数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">{{ summary.month.orders }}</div>
            <div class="mini-label">订单数</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.month.amount) }}</div>
            <div class="mini-label">成交额</div>
          </div>
          <div class="mini-stat">
            <div class="mini-value">¥{{ formatMoney(summary.month.commission) }}</div>
            <div class="mini-label">佣金</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Trend Chart (placeholder) -->
    <div class="chart-card">
      <h3 class="card-title">近30天趋势</h3>
      <div class="chart-placeholder">
        <div class="chart-bars">
          <div
            v-for="(point, idx) in trendData"
            :key="idx"
            class="chart-bar-group"
          >
            <div class="chart-bar" :style="{ height: getBarHeight(point.visitors) + '%' }"></div>
            <div class="chart-label">{{ point.date.slice(5) }}</div>
          </div>
        </div>
        <div class="chart-legend">
          <span class="legend-item"><span class="legend-dot visitors"></span>访客数</span>
          <span class="legend-item"><span class="legend-dot orders"></span>订单数</span>
          <span class="legend-item"><span class="legend-dot amount"></span>成交额</span>
        </div>
      </div>
    </div>

    <!-- Product Ranking -->
    <div class="ranking-card">
      <h3 class="card-title">产品表现排行 (TOP 10)</h3>
      <div v-if="productRanking.length" class="ranking-list">
        <div v-for="(item, idx) in productRanking" :key="item.productId" class="ranking-item">
          <span class="rank-number" :class="{ top: idx < 3 }">{{ idx + 1 }}</span>
          <span class="rank-name">{{ item.productName }}</span>
          <span class="rank-amount">¥{{ formatMoney(item.amount) }}</span>
          <span class="rank-orders">{{ item.orders }} 单</span>
        </div>
      </div>
      <div v-else class="empty-state">暂无数据</div>
    </div>

    <!-- Channel Analysis -->
    <div class="channel-card">
      <h3 class="card-title">渠道分析</h3>
      <div v-if="channelData.length" class="channel-list">
        <div v-for="ch in channelData" :key="ch.channel" class="channel-item">
          <div class="channel-header">
            <span class="channel-name">{{ ch.channel }}</span>
            <span class="channel-rate">转化率 {{ ch.conversionRate }}%</span>
          </div>
          <div class="channel-bar-bg">
            <div class="channel-bar-fill" :style="{ width: ch.percentage + '%' }"></div>
          </div>
          <div class="channel-stats">
            <span>{{ ch.clicks }} 点击</span>
            <span>{{ ch.orders }} 订单</span>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">暂无数据</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'

definePageMeta({ layout: 'distributor' })

const selectedPeriod = ref('30d')

const periods = [
  { label: '近7天', value: '7d' },
  { label: '近30天', value: '30d' },
  { label: '近90天', value: '90d' },
]

const summary = ref({
  today: { visitors: 0, orders: 0, amount: 0, commission: 0, change: 0 },
  week: { visitors: 0, orders: 0, amount: 0, commission: 0, change: 0 },
  month: { visitors: 0, orders: 0, amount: 0, commission: 0, change: 0 },
})

const trendData = ref<Array<{ date: string; visitors: number; orders: number; amount: number }>>([])
const productRanking = ref<Array<{ productId: number; productName: string; amount: number; orders: number }>>([])
const channelData = ref<Array<{ channel: string; clicks: number; orders: number; conversionRate: number; percentage: number }>>([])

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function getBarHeight(value: number): number {
  if (!trendData.value.length) return 0
  const max = Math.max(...trendData.value.map(d => d.visitors), 1)
  return Math.max(5, (value / max) * 100)
}

async function loadPerformance() {
  try {
    const data = await $fetch<any>('/api/v2/distributor/performance', {
      params: { period: selectedPeriod.value },
    })
    if (data.summary) summary.value = data.summary
    if (data.trend) trendData.value = data.trend
    if (data.productRanking) productRanking.value = data.productRanking
    if (data.channelAnalysis) channelData.value = data.channelAnalysis
  } catch (err) {
    console.error('Failed to load performance:', err)
  }
}

onMounted(() => {
  loadPerformance()
})
</script>

<style scoped>
.performance-page { display: flex; flex-direction: column; gap: 20px; }

.period-bar { display: flex; gap: 8px; }

.period-tag {
  padding: 8px 20px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  font-size: 13px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.period-tag:hover { border-color: #93c5fd; }
.period-tag.active { background: #3b82f6; color: #fff; border-color: #3b82f6; }

.summary-row { display: flex; gap: 16px; }

.summary-card {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.summary-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.summary-label { font-size: 14px; font-weight: 700; color: #1e293b; }
.summary-change { font-size: 13px; font-weight: 600; }
.summary-change.up { color: #059669; }
.summary-change.down { color: #ef4444; }

.summary-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

.mini-stat { text-align: center; }
.mini-value { font-size: 18px; font-weight: 800; color: #1e293b; margin-bottom: 2px; }
.mini-label { font-size: 12px; color: #94a3b8; }

/* Chart */
.chart-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.card-title { font-size: 16px; font-weight: 700; color: #1e293b; margin: 0 0 20px; }

.chart-placeholder { min-height: 200px; }

.chart-bars {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  height: 180px;
  padding-bottom: 24px;
  border-bottom: 1px solid #f1f5f9;
  margin-bottom: 12px;
}

.chart-bar-group {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
  justify-content: flex-end;
}

.chart-bar {
  width: 100%;
  max-width: 20px;
  background: linear-gradient(180deg, #3b82f6 0%, #93c5fd 100%);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  transition: height 0.3s;
}

.chart-label {
  font-size: 10px;
  color: #94a3b8;
  margin-top: 6px;
  writing-mode: vertical-rl;
  text-orientation: mixed;
  height: 40px;
  display: flex;
  align-items: center;
}

.chart-legend { display: flex; justify-content: center; gap: 24px; }

.legend-item { display: flex; align-items: center; gap: 6px; font-size: 13px; color: #64748b; }

.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.legend-dot.visitors { background: #3b82f6; }
.legend-dot.orders { background: #059669; }
.legend-dot.amount { background: #d97706; }

/* Ranking */
.ranking-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.ranking-list { display: flex; flex-direction: column; }

.ranking-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid #f1f5f9;
}

.ranking-item:last-child { border-bottom: none; }

.rank-number {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: #f1f5f9;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  color: #64748b;
  flex-shrink: 0;
}

.rank-number.top { background: #fef3c7; color: #d97706; }

.rank-name { flex: 1; font-size: 14px; color: #334155; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rank-amount { font-size: 14px; font-weight: 700; color: #1e293b; min-width: 80px; text-align: right; }
.rank-orders { font-size: 13px; color: #94a3b8; min-width: 60px; text-align: right; }

/* Channel */
.channel-card {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.channel-list { display: flex; flex-direction: column; gap: 16px; }

.channel-header { display: flex; justify-content: space-between; margin-bottom: 8px; }
.channel-name { font-size: 14px; font-weight: 600; color: #334155; }
.channel-rate { font-size: 13px; color: #059669; font-weight: 600; }

.channel-bar-bg {
  height: 8px;
  background: #f1f5f9;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 6px;
}

.channel-bar-fill {
  height: 100%;
  background: linear-gradient(90deg, #3b82f6 0%, #6366f1 100%);
  border-radius: 4px;
  transition: width 0.3s;
}

.channel-stats { display: flex; gap: 16px; font-size: 13px; color: #94a3b8; }

.empty-state { text-align: center; padding: 40px; color: #94a3b8; font-size: 15px; }

@media (max-width: 768px) {
  .summary-row { flex-direction: column; }
  .summary-grid { grid-template-columns: 1fr 1fr; }
}
</style>
