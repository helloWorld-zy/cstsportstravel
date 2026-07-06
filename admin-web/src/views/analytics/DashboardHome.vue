<template>
  <div class="dashboard-home">
    <el-row :gutter="16" class="summary-cards">
      <el-col :span="6" v-for="card in summaryCards" :key="card.label">
        <el-card shadow="hover">
          <div class="stat-card">
            <div class="stat-label">{{ card.label }}</div>
            <div class="stat-value" :style="{ color: card.color }">{{ card.value }}</div>
            <div class="stat-trend" v-if="card.trend">
              <el-icon :style="{ color: card.trend > 0 ? '#67c23a' : '#f56c6c' }">
                <component :is="card.trend > 0 ? 'ArrowUp' : 'ArrowDown'" />
              </el-icon>
              <span>{{ Math.abs(card.trend) }}%</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>销售趋势</span>
              <el-radio-group v-model="trendGranularity" size="small" @change="loadTrend">
                <el-radio-button value="day">日</el-radio-button>
                <el-radio-button value="week">周</el-radio-button>
                <el-radio-button value="month">月</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <BaseChart :option="trendChartOption" :height="350" />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card>
          <template #header><span>产品类型占比</span></template>
          <BaseChart :option="productTypePieOption" :height="350" />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="12">
        <el-card>
          <template #header><span>热销产品 TOP10</span></template>
          <el-table :data="hotProducts" style="width: 100%">
            <el-table-column type="index" label="#" width="50" />
            <el-table-column prop="product_name" label="产品名称" />
            <el-table-column prop="order_count" label="销量" width="80" />
            <el-table-column prop="gmv_cents" label="GMV" width="120">
              <template #default="{ row }">¥{{ (row.gmv_cents / 100).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column prop="refund_rate" label="退款率" width="80">
              <template #default="{ row }">{{ (row.refund_rate * 100).toFixed(1) }}%</template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header><span>渠道流量对比</span></template>
          <BaseChart :option="channelBarOption" :height="350" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ArrowUp, ArrowDown } from '@element-plus/icons-vue'
import BaseChart from '@/components/charts/BaseChart.vue'
import request from '@/utils/request'

const trendGranularity = ref('day')
const summary = ref<any>({})
const trend = ref<any[]>([])
const byProductType = ref<any[]>([])
const hotProducts = ref<any[]>([])
const channelData = ref<any[]>([])

const summaryCards = computed(() => [
  { label: '今日订单量', value: summary.value.order_count || 0, color: '#409eff', trend: 5.2 },
  { label: '今日GMV', value: `¥${((summary.value.gmv_cents || 0) / 100).toFixed(0)}`, color: '#67c23a', trend: 3.8 },
  { label: '退款率', value: `${((summary.value.refund_rate || 0) * 100).toFixed(1)}%`, color: '#f56c6c', trend: -1.2 },
  { label: '客单价', value: `¥${((summary.value.avg_order_cents || 0) / 100).toFixed(0)}`, color: '#e6a23c', trend: 2.1 },
])

const trendChartOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  legend: { data: ['订单量', 'GMV'] },
  xAxis: { type: 'category', data: trend.value.map(t => t.date) },
  yAxis: [
    { type: 'value', name: '订单量' },
    { type: 'value', name: 'GMV (元)', axisLabel: { formatter: (v: number) => `¥${(v / 100).toFixed(0)}` } },
  ],
  series: [
    { name: '订单量', type: 'line', data: trend.value.map(t => t.order_count), smooth: true },
    { name: 'GMV', type: 'line', yAxisIndex: 1, data: trend.value.map(t => t.gmv_cents), smooth: true },
  ],
}))

const productTypePieOption = computed(() => ({
  tooltip: { trigger: 'item' },
  legend: { orient: 'vertical', left: 'left' },
  series: [{
    type: 'pie',
    radius: ['40%', '70%'],
    data: byProductType.value.map(p => ({
      name: p.label || p.dimension,
      value: p.gmv_cents,
    })),
    emphasis: { itemStyle: { shadowBlur: 10, shadowOffsetX: 0, shadowColor: 'rgba(0, 0, 0, 0.5)' } },
  }],
}))

const channelBarOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'category', data: channelData.value.map(c => c.label) },
  yAxis: { type: 'value' },
  series: [
    { name: '订单量', type: 'bar', data: channelData.value.map(c => c.order_count) },
    { name: 'GMV', type: 'bar', data: channelData.value.map(c => c.gmv_cents / 100) },
  ],
}))

const loadData = async () => {
  const today = new Date()
  const dateFrom = new Date(today.getFullYear(), today.getMonth(), 1).toISOString().split('T')[0]
  const dateTo = today.toISOString().split('T')[0]

  try {
    const [dashRes, hotRes, chRes] = await Promise.all([
      request.get(`/admin/analytics/sales/dashboard?date_from=${dateFrom}&date_to=${dateTo}&granularity=${trendGranularity.value}`),
      request.get(`/admin/analytics/sales/hot-products?days=30&limit=10`),
      request.get(`/admin/analytics/channels?date_from=${dateFrom}&date_to=${dateTo}`),
    ])
    summary.value = dashRes.data?.summary || {}
    trend.value = dashRes.data?.trend || []
    byProductType.value = dashRes.data?.by_product_type || []
    hotProducts.value = hotRes.data || []
    channelData.value = chRes.data || []
  } catch (err) {
    console.error('Failed to load dashboard data:', err)
  }
}

const loadTrend = () => loadData()

onMounted(loadData)
</script>

<style scoped>
.summary-cards .el-card { text-align: center; }
.stat-card { padding: 8px 0; }
.stat-label { font-size: 14px; color: #909399; margin-bottom: 8px; }
.stat-value { font-size: 28px; font-weight: bold; }
.stat-trend { font-size: 12px; margin-top: 4px; display: flex; align-items: center; justify-content: center; gap: 4px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
</style>
