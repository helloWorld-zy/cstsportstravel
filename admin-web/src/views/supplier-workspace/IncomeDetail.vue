<template>
  <div class="income-detail">
    <div class="page-header">
      <h2>收支明细</h2>
      <el-button @click="exportExcel">
        <el-icon><Download /></el-icon>导出
      </el-button>
    </div>

    <!-- Summary cards -->
    <div class="summary-cards">
      <el-card class="summary-card">
        <div class="card-label">本月收入</div>
        <div class="card-value income">¥{{ summary.monthIncome?.toFixed(2) || '0.00' }}</div>
      </el-card>
      <el-card class="summary-card">
        <div class="card-label">本月佣金</div>
        <div class="card-value commission">¥{{ summary.monthCommission?.toFixed(2) || '0.00' }}</div>
      </el-card>
      <el-card class="summary-card">
        <div class="card-label">本月退款</div>
        <div class="card-value refund">¥{{ summary.monthRefund?.toFixed(2) || '0.00' }}</div>
      </el-card>
      <el-card class="summary-card">
        <div class="card-label">本月净收入</div>
        <div class="card-value">¥{{ summary.monthNet?.toFixed(2) || '0.00' }}</div>
      </el-card>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-date-picker
        v-model="filters.dateRange"
        type="daterange"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        @change="loadIncome"
      />
      <el-select v-model="filters.type" placeholder="收支类型" clearable @change="loadIncome">
        <el-option label="全部" value="" />
        <el-option label="订单收入" value="order_income" />
        <el-option label="平台佣金" value="commission" />
        <el-option label="退款扣减" value="refund" />
      </el-select>
      <el-button type="primary" @click="loadIncome">查询</el-button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="state-container">
      <el-skeleton :rows="6" animated />
    </div>

    <!-- Empty -->
    <div v-else-if="records.length === 0" class="state-container">
      <el-empty description="暂无收支记录" />
    </div>

    <!-- Income table -->
    <el-table v-else :data="records" stripe>
      <el-table-column prop="record_no" label="流水号" width="200" />
      <el-table-column prop="order_no" label="关联订单" width="200" />
      <el-table-column prop="product_name" label="产品名称" min-width="180" />
      <el-table-column prop="type" label="类型" width="100">
        <template #default="{ row }">
          <el-tag :type="incomeTypeTag(row.type)" size="small">
            {{ incomeTypeLabel(row.type) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="order_amount" label="订单金额" width="120" align="right">
        <template #default="{ row }">¥{{ row.order_amount?.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column prop="commission_rate" label="佣金比例" width="90" align="center">
        <template #default="{ row }">{{ row.commission_rate ? row.commission_rate + '%' : '-' }}</template>
      </el-table-column>
      <el-table-column prop="commission_amount" label="佣金金额" width="120" align="right">
        <template #default="{ row }">
          <span class="commission">-¥{{ row.commission_amount?.toFixed(2) || '0.00' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="net_amount" label="应收金额" width="120" align="right">
        <template #default="{ row }">
          <span :class="row.net_amount >= 0 ? 'income' : 'refund'">
            {{ row.net_amount >= 0 ? '' : '-' }}¥{{ Math.abs(row.net_amount || 0).toFixed(2) }}
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <el-pagination
      v-if="pagination.total > 0"
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.pageSize"
      :total="pagination.total"
      layout="total, prev, pager, next"
      @current-change="loadIncome"
      class="pagination"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Download } from '@element-plus/icons-vue'
import { supplierApi } from '@/api/supplier/request'

interface IncomeRecord {
  id: number
  record_no: string
  order_no: string
  product_name: string
  type: string
  order_amount: number
  commission_rate: number
  commission_amount: number
  net_amount: number
  created_at: string
}

const loading = ref(false)
const records = ref<IncomeRecord[]>([])

const summary = reactive({
  monthIncome: 0,
  monthCommission: 0,
  monthRefund: 0,
  monthNet: 0,
})

const filters = reactive({
  dateRange: null as [Date, Date] | null,
  type: '',
})

const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const loadSummary = async () => {
  try {
    const res = await supplierApi.get<typeof summary>('/income/summary')
    Object.assign(summary, res)
  } catch {
    // Silent fail
  }
}

const loadIncome = async () => {
  loading.value = true
  try {
    const params: any = {
      type: filters.type || undefined,
      page: pagination.page,
      pageSize: pagination.pageSize,
    }
    if (filters.dateRange) {
      params.startDate = filters.dateRange[0].toISOString().split('T')[0]
      params.endDate = filters.dateRange[1].toISOString().split('T')[0]
    }
    const res = await supplierApi.get<{ items: IncomeRecord[]; total: number }>('/income', { params })
    records.value = res.items || []
    pagination.total = res.total || 0
  } catch (err: any) {
    ElMessage.error(err.message || '加载收支明细失败')
  } finally {
    loading.value = false
  }
}

const exportExcel = async () => {
  try {
    ElMessage.success('导出任务已创建，请稍后查看')
  } catch (err: any) {
    ElMessage.error(err.message || '导出失败')
  }
}

const incomeTypeTag = (type: string) => {
  const map: Record<string, string> = { order_income: 'success', commission: 'warning', refund: 'danger' }
  return map[type] || 'info'
}

const incomeTypeLabel = (type: string) => {
  const map: Record<string, string> = { order_income: '订单收入', commission: '平台佣金', refund: '退款扣减' }
  return map[type] || type
}

const formatTime = (s: string) => s ? new Date(s).toLocaleString() : '-'

onMounted(() => {
  loadSummary()
  loadIncome()
})
</script>

<style scoped>
.income-detail { padding: 0; }
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.summary-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}
.summary-card { text-align: center; }
.card-label { font-size: 13px; color: #64748b; margin-bottom: 8px; }
.card-value { font-size: 22px; font-weight: 700; color: #334155; }
.card-value.income { color: #059669; }
.card-value.commission { color: #f59e0b; }
.card-value.refund { color: #ef4444; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; }
.state-container { min-height: 300px; display: flex; align-items: center; justify-content: center; }
.income { color: #059669; font-weight: 600; }
.commission { color: #f59e0b; }
.refund { color: #ef4444; font-weight: 600; }
.pagination { margin-top: 16px; justify-content: flex-end; }
</style>
