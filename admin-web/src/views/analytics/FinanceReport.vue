<template>
  <div class="finance-report">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>财务报表</span>
          <div>
            <el-button @click="handleExport('xlsx')">导出 Excel</el-button>
            <el-button @click="handleExport('pdf')">导出 PDF</el-button>
          </div>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" style="margin-bottom: 16px">
        <el-form-item label="时间范围">
          <el-date-picker v-model="dateRange" type="daterange" range-separator="至"
            start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
            @change="loadData" />
        </el-form-item>
        <el-form-item label="报表类型">
          <el-radio-group v-model="reportType" @change="loadData">
            <el-radio-button value="daily">日报</el-radio-button>
            <el-radio-button value="monthly">月报</el-radio-button>
            <el-radio-button value="yearly">年报</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="营收报表" name="revenue">
          <BaseChart :option="revenueChartOption" :height="400" />
          <el-table :data="revenue.daily_revenue" style="width: 100%; margin-top: 16px">
            <el-table-column prop="date" label="日期" width="120" />
            <el-table-column label="收入" width="150">
              <template #default="{ row }">¥{{ (row.revenue_cents / 100).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="退款" width="150">
              <template #default="{ row }">¥{{ (row.refund_cents / 100).toFixed(2) }}</template>
            </el-table-column>
            <el-table-column label="净收入" width="150">
              <template #default="{ row }">
                <span :style="{ color: row.revenue_cents - row.refund_cents >= 0 ? '#67c23a' : '#f56c6c' }">
                  ¥{{ ((row.revenue_cents - row.refund_cents) / 100).toFixed(2) }}
                </span>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="月度趋势" name="monthly">
          <BaseChart :option="monthlyTrendOption" :height="400" />
          <el-table :data="revenue.monthly_trend" style="width: 100%; margin-top: 16px">
            <el-table-column prop="month" label="月份" width="100" />
            <el-table-column label="营收" width="150">
              <template #default="{ row }">¥{{ (row.revenue_cents / 100).toFixed(0) }}</template>
            </el-table-column>
            <el-table-column label="环比增长" width="100">
              <template #default="{ row }">
                <span :style="{ color: row.mom_growth >= 0 ? '#67c23a' : '#f56c6c' }">
                  {{ (row.mom_growth * 100).toFixed(1) }}%
                </span>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="毛利分析" name="gross">
          <el-table :data="grossProfit" style="width: 100%">
            <el-table-column prop="label" label="维度" width="150" />
            <el-table-column label="收入" width="150">
              <template #default="{ row }">¥{{ (row.revenue_cents / 100).toFixed(0) }}</template>
            </el-table-column>
            <el-table-column label="利润" width="150">
              <template #default="{ row }">¥{{ (row.profit_cents / 100).toFixed(0) }}</template>
            </el-table-column>
            <el-table-column label="利润率" width="100">
              <template #default="{ row }">{{ (row.profit_margin * 100).toFixed(1) }}%</template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="退改分析" name="refund">
          <el-row :gutter="16">
            <el-col :span="8">
              <el-statistic title="总退款率" :value="((refundAnalysis.total_refund_rate || 0) * 100).toFixed(1)" suffix="%" />
            </el-col>
            <el-col :span="8">
              <el-statistic title="总退款额" :value="((refundAnalysis.total_refund_cents || 0) / 100).toFixed(0)" prefix="¥" />
            </el-col>
          </el-row>
          <el-row :gutter="16" style="margin-top: 16px">
            <el-col :span="12">
              <el-card>
                <template #header><span>退款原因分布</span></template>
                <BaseChart :option="refundReasonPieOption" :height="300" />
              </el-card>
            </el-col>
            <el-col :span="12">
              <el-card>
                <template #header><span>退款提前期</span></template>
                <BaseChart :option="refundLeadTimeOption" :height="300" />
              </el-card>
            </el-col>
          </el-row>
        </el-tab-pane>

        <el-tab-pane label="供应商绩效" name="supplier">
          <el-table :data="supplierPerf" style="width: 100%" default-sort="{ prop: 'gmv_cents', order: 'descending' }">
            <el-table-column prop="supplier_name" label="供应商" width="150" />
            <el-table-column prop="order_count" label="订单量" width="100" sortable />
            <el-table-column label="GMV" width="150" sortable sort-by="gmv_cents">
              <template #default="{ row }">¥{{ (row.gmv_cents / 100).toFixed(0) }}</template>
            </el-table-column>
            <el-table-column label="退款率" width="100" sortable sort-by="refund_rate">
              <template #default="{ row }">{{ (row.refund_rate * 100).toFixed(1) }}%</template>
            </el-table-column>
            <el-table-column label="评分" width="80">
              <template #default="{ row }">
                <el-rate v-model="row.rating" disabled :max="5" />
              </template>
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
const reportType = ref('daily')
const activeTab = ref('revenue')
const revenue = ref<any>({})
const grossProfit = ref<any[]>([])
const refundAnalysis = ref<any>({})
const supplierPerf = ref<any[]>([])

const revenueChartOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  legend: { data: ['收入', '退款'] },
  xAxis: { type: 'category', data: (revenue.value.daily_revenue || []).map((d: any) => d.date) },
  yAxis: { type: 'value', axisLabel: { formatter: (v: number) => `¥${(v / 100).toFixed(0)}` } },
  series: [
    { name: '收入', type: 'bar', data: (revenue.value.daily_revenue || []).map((d: any) => d.revenue_cents) },
    { name: '退款', type: 'bar', data: (revenue.value.daily_revenue || []).map((d: any) => d.refund_cents) },
  ],
}))

const monthlyTrendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'category', data: (revenue.value.monthly_trend || []).map((m: any) => m.month) },
  yAxis: { type: 'value' },
  series: [{
    name: '营收',
    type: 'line',
    data: (revenue.value.monthly_trend || []).map((m: any) => m.revenue_cents / 100),
    smooth: true,
    areaStyle: {},
  }],
}))

const refundReasonPieOption = computed(() => ({
  tooltip: { trigger: 'item' },
  series: [{
    type: 'pie',
    radius: ['40%', '70%'],
    data: (refundAnalysis.value.refund_reasons || []).map((r: any) => ({
      name: r.dimension,
      value: r.count,
    })),
  }],
}))

const refundLeadTimeOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'category', data: (refundAnalysis.value.refund_lead_time || []).map((r: any) => r.dimension) },
  yAxis: { type: 'value' },
  series: [{ type: 'bar', data: (refundAnalysis.value.refund_lead_time || []).map((r: any) => r.count) }],
}))

const loadData = async () => {
  if (!dateRange.value || dateRange.value.length < 2) return
  const params = `date_from=${dateRange.value[0]}&date_to=${dateRange.value[1]}`

  try {
    const [revRes, gpRes, refRes, supRes] = await Promise.all([
      request.get(`/admin/analytics/finance/revenue-report?${params}&report_type=${reportType.value}`),
      request.get(`/admin/analytics/finance/gross-profit?${params}&dimension=product_type`),
      request.get(`/admin/analytics/finance/refund-analysis?${params}`),
      request.get(`/admin/analytics/suppliers/performance?${params}`),
    ])
    revenue.value = revRes.data || {}
    grossProfit.value = gpRes.data || []
    refundAnalysis.value = refRes.data || {}
    supplierPerf.value = supRes.data || []
  } catch (err) {
    console.error('Failed to load finance data:', err)
  }
}

const handleExport = async (format: string) => {
  if (!dateRange.value || dateRange.value.length < 2) {
    ElMessage.warning('请先选择时间范围')
    return
  }
  try {
    await request.post('/admin/analytics/export', {
      report_type: activeTab.value === 'refund' ? 'refund' : 'finance',
      date_from: dateRange.value[0],
      date_to: dateRange.value[1],
      format,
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
