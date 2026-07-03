<template>
  <div class="finance-report">
    <!-- Summary Cards -->
    <div class="summary-cards">
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日收入</div>
        <div class="summary-value income">¥{{ formatMoney(summary.today_income) }}</div>
        <div class="summary-trend" :class="summary.income_trend >= 0 ? 'up' : 'down'">
          {{ summary.income_trend >= 0 ? '↑' : '↓' }} {{ Math.abs(summary.income_trend || 0) }}%
        </div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">本月收入</div>
        <div class="summary-value income">¥{{ formatMoney(summary.month_income) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日退款</div>
        <div class="summary-value refund">¥{{ formatMoney(summary.today_refund) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">毛利润</div>
        <div class="summary-value profit">¥{{ formatMoney(summary.month_profit) }}</div>
        <div class="summary-sub">毛利率 {{ summary.profit_rate || 0 }}%</div>
      </el-card>
    </div>

    <!-- Date Range Filter -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>财务报表</span>
          <div class="header-actions">
            <el-radio-group v-model="reportType" @change="loadReport">
              <el-radio-button value="daily">日报</el-radio-button>
              <el-radio-button value="monthly">月报</el-radio-button>
              <el-radio-button value="yearly">年报</el-radio-button>
            </el-radio-group>
            <el-date-picker v-if="reportType === 'daily'" v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="loadReport" />
            <el-date-picker v-else-if="reportType === 'monthly'" v-model="monthRange" type="monthrange" range-separator="至" start-placeholder="开始月份" end-placeholder="结束月份" value-format="YYYY-MM" @change="loadReport" />
            <el-button type="primary" @click="exportExcel" :loading="exporting">
              <el-icon><Download /></el-icon> 导出Excel
            </el-button>
          </div>
        </div>
      </template>

      <!-- Revenue Table -->
      <el-table :data="reportData" v-loading="isLoading" stripe show-summary :summary-method="getSummary">
        <el-table-column prop="period" label="时间" width="120" />
        <el-table-column label="订单收入" width="120" align="right">
          <template #default="{ row }">¥{{ (row.order_income / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="退款支出" width="120" align="right">
          <template #default="{ row }"><span class="deduction">-¥{{ (row.refund_amount / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="净收入" width="120" align="right">
          <template #default="{ row }"><span class="amount">¥{{ (row.net_income / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="供应商付款" width="130" align="right">
          <template #default="{ row }">¥{{ (row.supplier_payment / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="佣金收入" width="120" align="right">
          <template #default="{ row }"><span class="income">¥{{ (row.commission_income / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="毛利润" width="120" align="right">
          <template #default="{ row }"><span class="profit">¥{{ (row.gross_profit / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="毛利率" width="100" align="right">
          <template #default="{ row }">{{ row.profit_rate }}%</template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Channel Analysis -->
    <el-card style="margin-top: 20px;">
      <template #header><span>渠道收入分析</span></template>
      <el-table :data="channelData" v-loading="isLoading" stripe>
        <el-table-column prop="channel" label="支付渠道" width="120">
          <template #default="{ row }">
            <el-tag :type="channelTagType(row.channel)">{{ channelLabel(row.channel) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="订单数" width="100" prop="order_count" align="right" />
        <el-table-column label="支付金额" width="120" align="right">
          <template #default="{ row }">¥{{ (row.payment_amount / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="退款金额" width="120" align="right">
          <template #default="{ row }"><span class="deduction">¥{{ (row.refund_amount / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="手续费" width="120" align="right">
          <template #default="{ row }">¥{{ (row.fee / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="占比" width="100" align="right">
          <template #default="{ row }">{{ row.percentage }}%</template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Product Analysis -->
    <el-card style="margin-top: 20px;">
      <template #header><span>产品收入分析</span></template>
      <el-table :data="productData" v-loading="isLoading" stripe>
        <el-table-column prop="product_name" label="产品名称" min-width="200" show-overflow-tooltip />
        <el-table-column prop="category" label="品类" width="100" />
        <el-table-column prop="order_count" label="订单数" width="100" align="right" />
        <el-table-column label="收入金额" width="120" align="right">
          <template #default="{ row }"><span class="amount">¥{{ (row.revenue / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="占比" width="100" align="right">
          <template #default="{ row }">{{ row.percentage }}%</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { adminApi } from '@/api/request'

const isLoading = ref(false)
const exporting = ref(false)
const reportType = ref('daily')
const dateRange = ref<[string, string] | null>(null)
const monthRange = ref<[string, string] | null>(null)
const reportData = ref<any[]>([])
const channelData = ref<any[]>([])
const productData = ref<any[]>([])
const summary = reactive({
  today_income: 0, month_income: 0, today_refund: 0, month_profit: 0,
  profit_rate: 0, income_trend: 0,
})

function formatMoney(cents: number): string {
  return (cents / 100).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}
function channelLabel(ch: string): string {
  const map: Record<string, string> = { alipay: '支付宝', wechat: '微信支付', unionpay: '银联' }
  return map[ch] || ch
}
function channelTagType(ch: string): string {
  const map: Record<string, string> = { alipay: 'primary', wechat: 'success', unionpay: 'warning' }
  return map[ch] || 'info'
}

function getSummary({ columns, data }: { columns: any[]; data: any[] }) {
  const sums: string[] = []
  columns.forEach((col, idx) => {
    if (idx === 0) { sums[idx] = '合计'; return }
    const prop = col.property
    if (!prop) { sums[idx] = ''; return }
    const values = data.map(item => Number(item[prop]) || 0)
    const total = values.reduce((a, b) => a + b, 0)
    if (['order_income', 'refund_amount', 'net_income', 'supplier_payment', 'commission_income', 'gross_profit'].includes(prop)) {
      sums[idx] = `¥${(total / 100).toFixed(2)}`
    } else {
      sums[idx] = ''
    }
  })
  return sums
}

async function loadReport() {
  isLoading.value = true
  try {
    const params: any = { type: reportType.value }
    if (reportType.value === 'daily' && dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    } else if (monthRange.value) {
      params.start_month = monthRange.value[0]
      params.end_month = monthRange.value[1]
    }
    const res = await adminApi.get<any>('/admin/finance/reports', { params })
    reportData.value = res.items || []
    channelData.value = res.channels || []
    productData.value = res.products || []
    if (res.summary) Object.assign(summary, res.summary)
  } catch (err) {
    console.error('Failed to load report:', err)
  } finally {
    isLoading.value = false
  }
}

async function exportExcel() {
  exporting.value = true
  try {
    const params: any = { type: reportType.value, format: 'excel' }
    if (reportType.value === 'daily' && dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await adminApi.get<{ download_url: string }>('/admin/finance/reports/export', { params })
    if (res.download_url) window.open(res.download_url)
    ElMessage.success('导出成功')
  } catch (err: any) {
    ElMessage.error(err.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

onMounted(loadReport)
</script>

<style scoped>
.finance-report { display: flex; flex-direction: column; gap: 20px; }
.summary-cards { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.summary-card { border-radius: 12px !important; }
.summary-label { font-size: 14px; color: #909399; margin-bottom: 8px; }
.summary-value { font-size: 28px; font-weight: 700; }
.summary-value.income { color: #409eff; }
.summary-value.refund { color: #e6a23c; }
.summary-value.profit { color: #67c23a; }
.summary-trend { font-size: 13px; margin-top: 4px; }
.summary-trend.up { color: #67c23a; }
.summary-trend.down { color: #f56c6c; }
.summary-sub { font-size: 13px; color: #909399; margin-top: 4px; }
.card-header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 12px; }
.header-actions { display: flex; gap: 12px; align-items: center; }
.amount { color: #f56c6c; font-weight: 600; }
.income { color: #67c23a; }
.deduction { color: #e6a23c; }
.profit { color: #409eff; font-weight: 600; }
</style>
