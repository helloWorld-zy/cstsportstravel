<template>
  <div class="distribution-report">
    <!-- Summary Cards -->
    <div class="summary-cards">
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">活跃分销商</div>
        <div class="summary-value">{{ summary.active_distributors || 0 }}</div>
        <div class="summary-sub">总注册 {{ summary.total_distributors || 0 }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">本月分销订单</div>
        <div class="summary-value orders">{{ summary.month_orders || 0 }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">本月成交额</div>
        <div class="summary-value amount">¥{{ formatMoney(summary.month_gmv) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">本月佣金支出</div>
        <div class="summary-value commission">¥{{ formatMoney(summary.month_commission) }}</div>
      </el-card>
    </div>

    <!-- Date Range Filter -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>分销数据报表</span>
          <div class="header-actions">
            <el-radio-group v-model="timeRange" @change="loadReport">
              <el-radio-button value="today">今日</el-radio-button>
              <el-radio-button value="week">本周</el-radio-button>
              <el-radio-button value="month">本月</el-radio-button>
              <el-radio-button value="custom">自定义</el-radio-button>
            </el-radio-group>
            <el-date-picker v-if="timeRange === 'custom'" v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="loadReport" />
            <el-button type="primary" @click="exportExcel" :loading="exporting">
              <el-icon><Download /></el-icon> 导出
            </el-button>
          </div>
        </div>
      </template>

      <!-- Order Stats -->
      <h4>分销订单统计</h4>
      <el-table :data="orderStats" v-loading="isLoading" stripe style="margin-bottom: 24px;">
        <el-table-column prop="period" label="时间" width="120" />
        <el-table-column prop="order_count" label="订单数" width="100" align="right" />
        <el-table-column label="成交额" width="130" align="right">
          <template #default="{ row }"><span class="amount">¥{{ (row.gmv / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="一级佣金" width="120" align="right">
          <template #default="{ row }">¥{{ (row.level1_commission / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="二级佣金" width="120" align="right">
          <template #default="{ row }">¥{{ (row.level2_commission / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="佣金合计" width="120" align="right">
          <template #default="{ row }"><span class="commission">¥{{ (row.total_commission / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="佣金率" width="100" align="right">
          <template #default="{ row }">{{ row.commission_rate }}%</template>
        </el-table-column>
      </el-table>

      <!-- Distributor Activity -->
      <h4>分销商活跃度分析</h4>
      <el-table :data="activityData" v-loading="isLoading" stripe>
        <el-table-column prop="metric" label="指标" min-width="200" />
        <el-table-column prop="value" label="数值" width="120" align="right" />
        <el-table-column label="环比" width="100" align="right">
          <template #default="{ row }">
            <span :class="row.change >= 0 ? 'trend-up' : 'trend-down'">
              {{ row.change >= 0 ? '+' : '' }}{{ row.change }}%
            </span>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Commission Spend -->
    <el-card style="margin-top: 20px;">
      <template #header><span>佣金支出统计</span></template>
      <el-table :data="commissionSpend" v-loading="isLoading" stripe>
        <el-table-column prop="period" label="时间" width="120" />
        <el-table-column label="已结算佣金" width="130" align="right">
          <template #default="{ row }">¥{{ (row.settled / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="冻结中佣金" width="130" align="right">
          <template #default="{ row }">¥{{ (row.frozen / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="待结算佣金" width="130" align="right">
          <template #default="{ row }">¥{{ (row.pending / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="已追回佣金" width="130" align="right">
          <template #default="{ row }"><span class="deduction">¥{{ (row.recovered / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="总支出" width="130" align="right">
          <template #default="{ row }"><span class="commission">¥{{ (row.total / 100).toFixed(2) }}</span></template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Top Distributors -->
    <el-card style="margin-top: 20px;">
      <template #header><span>分销商业绩排行</span></template>
      <el-table :data="topDistributors" v-loading="isLoading" stripe>
        <el-table-column prop="rank" label="排名" width="60" />
        <el-table-column prop="nickname" label="分销商" width="120" />
        <el-table-column prop="grade" label="等级" width="80">
          <template #default="{ row }">
            <el-tag :type="row.grade === 'senior' ? 'warning' : 'info'" size="small">{{ row.grade === 'senior' ? '高级' : '普通' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="order_count" label="订单数" width="100" align="right" />
        <el-table-column label="成交额" width="130" align="right">
          <template #default="{ row }"><span class="amount">¥{{ (row.gmv / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="佣金收入" width="130" align="right">
          <template #default="{ row }"><span class="commission">¥{{ (row.commission / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column label="转化率" width="100" align="right">
          <template #default="{ row }">{{ row.conversion_rate }}%</template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { adminApi } from '@/api/request'

const isLoading = ref(false)
const exporting = ref(false)
const timeRange = ref('month')
const dateRange = ref<[string, string] | null>(null)
const orderStats = ref<any[]>([])
const activityData = ref<any[]>([])
const commissionSpend = ref<any[]>([])
const topDistributors = ref<any[]>([])
const summary = ref<any>({})

function formatMoney(cents: number | undefined): string {
  if (!cents) return '0.00'
  return (cents / 100).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

async function loadReport() {
  isLoading.value = true
  try {
    const params: any = { range: timeRange.value }
    if (timeRange.value === 'custom' && dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await adminApi.get<any>('/admin/distribution/reports', { params })
    orderStats.value = res.order_stats || []
    activityData.value = res.activity || []
    commissionSpend.value = res.commission_spend || []
    topDistributors.value = res.top_distributors || []
    if (res.summary) summary.value = res.summary
  } catch (err) {
    console.error('Failed to load report:', err)
  } finally {
    isLoading.value = false
  }
}

async function exportExcel() {
  exporting.value = true
  try {
    const params: any = { range: timeRange.value, format: 'excel' }
    if (timeRange.value === 'custom' && dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await adminApi.get<{ download_url: string }>('/admin/distribution/reports/export', { params })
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
.distribution-report { display: flex; flex-direction: column; gap: 20px; }
.summary-cards { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.summary-card { border-radius: 12px !important; }
.summary-label { font-size: 14px; color: #909399; margin-bottom: 8px; }
.summary-value { font-size: 28px; font-weight: 700; color: #303133; }
.summary-value.orders { color: #409eff; }
.summary-value.amount { color: #e6a23c; }
.summary-value.commission { color: #f56c6c; }
.summary-sub { font-size: 13px; color: #909399; margin-top: 4px; }
.card-header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 12px; }
.header-actions { display: flex; gap: 12px; align-items: center; }
.amount { color: #f56c6c; font-weight: 600; }
.commission { color: #e6a23c; font-weight: 600; }
.deduction { color: #909399; }
.trend-up { color: #67c23a; }
.trend-down { color: #f56c6c; }
</style>
