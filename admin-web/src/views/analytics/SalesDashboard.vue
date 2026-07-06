<template>
  <div class="sales-dashboard">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>销售数据看板</span>
          <el-button type="primary" @click="handleExport">导出报表</el-button>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" style="margin-bottom: 16px">
        <el-form-item label="时间范围">
          <el-date-picker v-model="dateRange" type="daterange" range-separator="至"
            start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
            @change="loadData" />
        </el-form-item>
        <el-form-item label="产品类型">
          <el-select v-model="filters.product_type" clearable placeholder="全部" @change="loadData">
            <el-option label="境内游" value="domestic_group" />
            <el-option label="出境游" value="outbound_group" />
            <el-option label="邮轮" value="cruise" />
          </el-select>
        </el-form-item>
        <el-form-item label="时间粒度">
          <el-radio-group v-model="filters.granularity" @change="loadData">
            <el-radio-button value="day">日</el-radio-button>
            <el-radio-button value="week">周</el-radio-button>
            <el-radio-button value="month">月</el-radio-button>
            <el-radio-button value="quarter">季</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <!-- Summary Cards -->
      <el-row :gutter="16" style="margin-bottom: 24px">
        <el-col :span="4" v-for="item in summaryItems" :key="item.label">
          <el-statistic :title="item.label" :value="item.value" :suffix="item.suffix" />
        </el-col>
      </el-row>

      <!-- Trend Chart -->
      <el-tabs v-model="activeTab">
        <el-tab-pane label="趋势图" name="trend">
          <BaseChart :option="trendOption" :height="400" />
        </el-tab-pane>
        <el-tab-pane label="产品类型对比" name="product">
          <BaseChart :option="productBarOption" :height="400" />
        </el-tab-pane>
        <el-tab-pane label="明细数据" name="detail">
          <el-table :data="trend" style="width: 100%">
            <el-table-column prop="date" label="日期" width="120" />
            <el-table-column prop="order_count" label="订单量" width="100" />
            <el-table-column label="GMV" width="150">
              <template #default="{ row }">¥{{ (row.gmv_cents / 100).toFixed(2) }}</template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import BaseChart from '@/components/charts/BaseChart.vue'
import request from '@/utils/request'

const dateRange = ref<string[]>([])
const filters = ref({ product_type: '', granularity: 'day' })
const activeTab = ref('trend')
const summary = ref<any>({})
const trend = ref<any[]>([])
const byProductType = ref<any[]>([])

const summaryItems = computed(() => [
  { label: '订单量', value: summary.value.order_count || 0, suffix: '单' },
  { label: 'GMV', value: ((summary.value.gmv_cents || 0) / 100).toFixed(0), suffix: '元' },
  { label: '实付GMV', value: ((summary.value.paid_gmv_cents || 0) / 100).toFixed(0), suffix: '元' },
  { label: '退款额', value: ((summary.value.refund_amount_cents || 0) / 100).toFixed(0), suffix: '元' },
  { label: '退款率', value: ((summary.value.refund_rate || 0) * 100).toFixed(1), suffix: '%' },
  { label: '客单价', value: ((summary.value.avg_order_cents || 0) / 100).toFixed(0), suffix: '元' },
])

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  legend: { data: ['订单量', 'GMV'] },
  grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
  xAxis: { type: 'category', data: trend.value.map(t => t.date) },
  yAxis: [
    { type: 'value', name: '订单量' },
    { type: 'value', name: 'GMV (元)' },
  ],
  series: [
    { name: '订单量', type: 'bar', data: trend.value.map(t => t.order_count) },
    { name: 'GMV', type: 'line', yAxisIndex: 1, data: trend.value.map(t => t.gmv_cents / 100), smooth: true },
  ],
}))

const productBarOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  legend: { data: ['订单量', 'GMV'] },
  xAxis: { type: 'category', data: byProductType.value.map(p => p.label) },
  yAxis: [
    { type: 'value', name: '订单量' },
    { type: 'value', name: 'GMV (元)' },
  ],
  series: [
    { name: '订单量', type: 'bar', data: byProductType.value.map(p => p.order_count) },
    { name: 'GMV', type: 'bar', yAxisIndex: 1, data: byProductType.value.map(p => p.gmv_cents / 100) },
  ],
}))

const loadData = async () => {
  if (!dateRange.value || dateRange.value.length < 2) return
  const params = new URLSearchParams({
    date_from: dateRange.value[0],
    date_to: dateRange.value[1],
    granularity: filters.value.granularity,
  })
  if (filters.value.product_type) params.set('product_type', filters.value.product_type)

  try {
    const res = await request.get(`/admin/analytics/sales/dashboard?${params}`)
    summary.value = res.data?.summary || {}
    trend.value = res.data?.trend || []
    byProductType.value = res.data?.by_product_type || []
  } catch (err) {
    console.error('Failed to load sales data:', err)
  }
}

const handleExport = async () => {
  if (!dateRange.value || dateRange.value.length < 2) {
    ElMessage.warning('请先选择时间范围')
    return
  }
  try {
    await request.post('/admin/analytics/export', {
      report_type: 'sales',
      date_from: dateRange.value[0],
      date_to: dateRange.value[1],
      format: 'xlsx',
      filters: { product_type: filters.value.product_type },
    })
    ElMessage.success('导出任务已提交，完成后将通知您')
  } catch (err) {
    ElMessage.error('导出失败')
  }
}

onMounted(() => {
  const today = new Date()
  dateRange.value = [
    new Date(today.getFullYear(), today.getMonth(), 1).toISOString().split('T')[0],
    today.toISOString().split('T')[0],
  ]
  loadData()
})
</script>

<style scoped>
.card-header { display: flex; justify-content: space-between; align-items: center; }
</style>
