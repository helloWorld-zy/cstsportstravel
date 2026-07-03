<template>
  <div class="distributor-performance">
    <!-- Period selector -->
    <el-card shadow="hover" class="filter-card">
      <div class="filter-bar">
        <el-radio-group v-model="period" @change="loadPerformance">
          <el-radio-button value="last7days">近7天</el-radio-button>
          <el-radio-button value="last30days">近30天</el-radio-button>
        </el-radio-group>
      </div>
    </el-card>

    <!-- Data summary cards -->
    <div class="summary-cards">
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日访客</div>
        <div class="summary-value">{{ performance.todayVisitors }}</div>
        <div class="summary-change" :class="performance.visitorsChange >= 0 ? 'up' : 'down'">
          {{ performance.visitorsChange >= 0 ? '↑' : '↓' }} {{ Math.abs(performance.visitorsChange) }}%
        </div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日订单</div>
        <div class="summary-value">{{ performance.todayOrders }}</div>
        <div class="summary-change" :class="performance.ordersChange >= 0 ? 'up' : 'down'">
          {{ performance.ordersChange >= 0 ? '↑' : '↓' }} {{ Math.abs(performance.ordersChange) }}%
        </div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日成交额</div>
        <div class="summary-value">¥{{ formatMoney(performance.todayAmount) }}</div>
        <div class="summary-change" :class="performance.amountChange >= 0 ? 'up' : 'down'">
          {{ performance.amountChange >= 0 ? '↑' : '↓' }} {{ Math.abs(performance.amountChange) }}%
        </div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日佣金</div>
        <div class="summary-value">¥{{ formatMoney(performance.todayCommission) }}</div>
        <div class="summary-change" :class="performance.commissionChange >= 0 ? 'up' : 'down'">
          {{ performance.commissionChange >= 0 ? '↑' : '↓' }} {{ Math.abs(performance.commissionChange) }}%
        </div>
      </el-card>
    </div>

    <!-- Trend chart (ECharts) -->
    <el-card shadow="hover">
      <template #header>
        <span class="card-title">趋势图表</span>
      </template>
      <div ref="trendChartRef" class="chart-container"></div>
    </el-card>

    <!-- Product TOP10 ranking -->
    <el-card shadow="hover">
      <template #header>
        <span class="card-title">产品表现排行（TOP10）</span>
      </template>
      <el-table :data="productRanking" stripe>
        <el-table-column label="排名" width="80" align="center">
          <template #default="{ $index }">
            <el-tag :type="rankTag($index)" effect="dark" size="small">
              {{ $index + 1 }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="productName" label="产品名称" min-width="200" show-overflow-tooltip />
        <el-table-column prop="orderCount" label="成交订单" width="100" align="center" />
        <el-table-column prop="amount" label="成交金额" width="140" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.amount) }}
          </template>
        </el-table-column>
        <el-table-column prop="commission" label="佣金贡献" width="140" align="right">
          <template #default="{ row }">
            <span class="commission-val">¥{{ formatMoney(row.commission) }}</span>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Channel analysis -->
    <el-card shadow="hover">
      <template #header>
        <span class="card-title">渠道分析</span>
      </template>
      <div ref="channelChartRef" class="chart-container"></div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import * as echarts from 'echarts'
import { distributorApi } from '@/api/distributor/request'

interface PerformanceData {
  todayVisitors: number
  todayOrders: number
  todayAmount: number
  todayCommission: number
  visitorsChange: number
  ordersChange: number
  amountChange: number
  commissionChange: number
  trendDates: string[]
  trendVisitors: number[]
  trendOrders: number[]
  trendAmount: number[]
  trendCommission: number[]
  productRanking: Array<{
    productName: string
    orderCount: number
    amount: number
    commission: number
  }>
  channelData: Array<{
    channel: string
    clicks: number
    conversionRate: number
  }>
}

const period = ref('last30days')
const trendChartRef = ref<HTMLElement>()
const channelChartRef = ref<HTMLElement>()
let trendChart: echarts.ECharts | null = null
let channelChart: echarts.ECharts | null = null

const performance = ref<PerformanceData>({
  todayVisitors: 0,
  todayOrders: 0,
  todayAmount: 0,
  todayCommission: 0,
  visitorsChange: 0,
  ordersChange: 0,
  amountChange: 0,
  commissionChange: 0,
  trendDates: [],
  trendVisitors: [],
  trendOrders: [],
  trendAmount: [],
  trendCommission: [],
  productRanking: [],
  channelData: [],
})

const productRanking = ref<PerformanceData['productRanking']>([])

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function rankTag(index: number): string {
  if (index === 0) return 'danger'
  if (index === 1) return 'warning'
  if (index === 2) return 'success'
  return 'info'
}

function initTrendChart() {
  if (!trendChartRef.value) return
  trendChart = echarts.init(trendChartRef.value)

  const option: echarts.EChartsOption = {
    tooltip: { trigger: 'axis' },
    legend: { data: ['访客数', '订单数', '成交额', '佣金'], top: 0 },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: { type: 'category', data: performance.value.trendDates },
    yAxis: [
      { type: 'value', name: '数量' },
      { type: 'value', name: '金额(¥)', position: 'right' },
    ],
    series: [
      {
        name: '访客数',
        type: 'line',
        smooth: true,
        data: performance.value.trendVisitors,
        itemStyle: { color: '#3b82f6' },
      },
      {
        name: '订单数',
        type: 'line',
        smooth: true,
        data: performance.value.trendOrders,
        itemStyle: { color: '#10b981' },
      },
      {
        name: '成交额',
        type: 'line',
        smooth: true,
        yAxisIndex: 1,
        data: performance.value.trendAmount,
        itemStyle: { color: '#f59e0b' },
      },
      {
        name: '佣金',
        type: 'line',
        smooth: true,
        yAxisIndex: 1,
        data: performance.value.trendCommission,
        itemStyle: { color: '#8b5cf6' },
      },
    ],
  }

  trendChart.setOption(option)
}

function initChannelChart() {
  if (!channelChartRef.value) return
  channelChart = echarts.init(channelChartRef.value)

  const option: echarts.EChartsOption = {
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    legend: { data: ['点击量', '转化率'], top: 0 },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: { type: 'category', data: performance.value.channelData.map(d => d.channel) },
    yAxis: [
      { type: 'value', name: '点击量' },
      { type: 'value', name: '转化率(%)', position: 'right' },
    ],
    series: [
      {
        name: '点击量',
        type: 'bar',
        data: performance.value.channelData.map(d => d.clicks),
        itemStyle: { color: '#3b82f6' },
      },
      {
        name: '转化率',
        type: 'line',
        yAxisIndex: 1,
        data: performance.value.channelData.map(d => d.conversionRate),
        itemStyle: { color: '#f59e0b' },
      },
    ],
  }

  channelChart.setOption(option)
}

async function loadPerformance() {
  try {
    const res = await distributorApi.get<PerformanceData>('/performance', {
      params: { period: period.value },
    })
    performance.value = res
    productRanking.value = res.productRanking || []

    await nextTick()
    if (trendChart) {
      trendChart.setOption({
        xAxis: { data: res.trendDates },
        series: [
          { data: res.trendVisitors },
          { data: res.trendOrders },
          { data: res.trendAmount },
          { data: res.trendCommission },
        ],
      })
    }

    if (channelChart) {
      channelChart.setOption({
        xAxis: { data: res.channelData.map(d => d.channel) },
        series: [
          { data: res.channelData.map(d => d.clicks) },
          { data: res.channelData.map(d => d.conversionRate) },
        ],
      })
    }
  } catch (err) {
    console.error('Failed to load performance:', err)
  }
}

function handleResize() {
  trendChart?.resize()
  channelChart?.resize()
}

onMounted(async () => {
  await loadPerformance()
  await nextTick()
  initTrendChart()
  initChannelChart()
  window.addEventListener('resize', handleResize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  trendChart?.dispose()
  channelChart?.dispose()
})
</script>

<style scoped>
.distributor-performance {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.filter-bar {
  display: flex;
  gap: 12px;
  align-items: center;
}

.summary-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.summary-card {
  border-radius: 12px !important;
}

.summary-label {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 8px;
}

.summary-value {
  font-size: 24px;
  font-weight: 800;
  color: #1e293b;
  margin-bottom: 4px;
}

.summary-change {
  font-size: 13px;
  font-weight: 600;
}

.summary-change.up {
  color: #059669;
}

.summary-change.down {
  color: #ef4444;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
}

.chart-container {
  width: 100%;
  height: 350px;
}

.commission-val {
  color: #059669;
  font-weight: 600;
}

@media (max-width: 768px) {
  .summary-cards {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
