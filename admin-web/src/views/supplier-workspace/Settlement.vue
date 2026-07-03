<template>
  <div class="settlement">
    <div class="page-header">
      <h2>结算对账</h2>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-select v-model="filters.status" placeholder="结算状态" clearable @change="loadSettlements">
        <el-option label="全部" value="" />
        <el-option label="待确认" value="pending" />
        <el-option label="已确认" value="confirmed" />
        <el-option label="有异议" value="disputed" />
        <el-option label="已打款" value="paid" />
      </el-select>
      <el-button type="primary" @click="loadSettlements">刷新</el-button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="state-container">
      <el-skeleton :rows="5" animated />
    </div>

    <!-- Empty -->
    <div v-else-if="settlements.length === 0" class="state-container">
      <el-empty description="暂无结算单" />
    </div>

    <!-- Settlement table -->
    <el-table v-else :data="settlements" stripe>
      <el-table-column prop="settlement_no" label="结算单号" width="220" />
      <el-table-column label="结算周期" width="220">
        <template #default="{ row }">
          {{ row.period_start }} ~ {{ row.period_end }}
        </template>
      </el-table-column>
      <el-table-column prop="order_count" label="订单数" width="80" align="center" />
      <el-table-column prop="order_total_amount" label="订单总额" width="120" align="right">
        <template #default="{ row }">¥{{ row.order_total_amount?.toFixed(2) }}</template>
      </el-table-column>
      <el-table-column prop="platform_commission" label="平台佣金" width="120" align="right">
        <template #default="{ row }">
          <span class="commission">¥{{ row.platform_commission?.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="refund_amount" label="退款扣减" width="120" align="right">
        <template #default="{ row }">
          <span class="refund">-¥{{ row.refund_amount?.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="payable_amount" label="应付金额" width="130" align="right">
        <template #default="{ row }">
          <span class="payable">¥{{ row.payable_amount?.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="settlementStatusType(row.status)" size="small">
            {{ settlementStatusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="viewDetail(row)">明细</el-button>
          <el-button
            v-if="row.status === 'pending'"
            size="small"
            type="success"
            @click="handleAction(row, 'confirm')"
          >
            确认
          </el-button>
          <el-button
            v-if="row.status === 'pending'"
            size="small"
            type="warning"
            @click="openDispute(row)"
          >
            提出异议
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <el-pagination
      v-if="pagination.total > 0"
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.pageSize"
      :total="pagination.total"
      layout="total, prev, pager, next"
      @current-change="loadSettlements"
      class="pagination"
    />

    <!-- Detail drawer -->
    <el-drawer v-model="detailVisible" title="结算单明细" size="700px">
      <div v-if="currentSettlement">
        <el-descriptions :column="2" border class="mb-4">
          <el-descriptions-item label="结算单号">{{ currentSettlement.settlement_no }}</el-descriptions-item>
          <el-descriptions-item label="结算周期">{{ currentSettlement.period_start }} ~ {{ currentSettlement.period_end }}</el-descriptions-item>
          <el-descriptions-item label="订单数">{{ currentSettlement.order_count }}笔</el-descriptions-item>
          <el-descriptions-item label="订单总额">¥{{ currentSettlement.order_total_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="平台佣金">¥{{ currentSettlement.platform_commission?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="退款扣减">¥{{ currentSettlement.refund_amount?.toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="应付金额" :span="2">
            <span class="payable large">¥{{ currentSettlement.payable_amount?.toFixed(2) }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <h4>订单明细</h4>
        <el-table :data="detailItems" stripe size="small">
          <el-table-column prop="order_no" label="订单号" width="180" />
          <el-table-column prop="product_name" label="产品名称" min-width="150" />
          <el-table-column prop="travel_date" label="出行日期" width="110" />
          <el-table-column prop="order_amount" label="订单金额" width="100" align="right">
            <template #default="{ row }">¥{{ row.order_amount?.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column prop="commission_rate" label="佣金比例" width="90" align="center">
            <template #default="{ row }">{{ row.commission_rate }}%</template>
          </el-table-column>
          <el-table-column prop="commission_amount" label="佣金" width="100" align="right">
            <template #default="{ row }">¥{{ row.commission_amount?.toFixed(2) }}</template>
          </el-table-column>
          <el-table-column prop="payable" label="应收" width="100" align="right">
            <template #default="{ row }">
              <span class="payable">¥{{ row.payable?.toFixed(2) }}</span>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-drawer>

    <!-- Dispute dialog -->
    <el-dialog v-model="disputeVisible" title="提出异议" width="480px">
      <el-form label-width="80px">
        <el-form-item label="异议原因">
          <el-input v-model="disputeReason" type="textarea" :rows="4" placeholder="请详细描述异议原因" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="disputeVisible = false">取消</el-button>
        <el-button type="warning" :loading="actionLoading" @click="confirmDispute">提交异议</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { supplierApi } from '@/api/supplier/request'

interface Settlement {
  id: number
  settlement_no: string
  period_start: string
  period_end: string
  order_count: number
  order_total_amount: number
  platform_commission: number
  refund_amount: number
  payable_amount: number
  status: string
}

interface SettlementDetail {
  order_no: string
  product_name: string
  travel_date: string
  order_amount: number
  commission_rate: number
  commission_amount: number
  payable: number
}

const loading = ref(false)
const actionLoading = ref(false)
const settlements = ref<Settlement[]>([])
const detailItems = ref<SettlementDetail[]>([])
const detailVisible = ref(false)
const disputeVisible = ref(false)
const currentSettlement = ref<Settlement | null>(null)
const disputeReason = ref('')

const filters = reactive({ status: '' })
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const loadSettlements = async () => {
  loading.value = true
  try {
    const res = await supplierApi.get<{ items: Settlement[]; total: number }>('/settlements', {
      params: {
        status: filters.status || undefined,
        page: pagination.page,
        pageSize: pagination.pageSize,
      },
    })
    settlements.value = res.items || []
    pagination.total = res.total || 0
  } catch (err: any) {
    ElMessage.error(err.message || '加载结算单失败')
  } finally {
    loading.value = false
  }
}

const viewDetail = async (row: Settlement) => {
  currentSettlement.value = row
  detailVisible.value = true
  try {
    const res = await supplierApi.get<{ items: SettlementDetail[] }>(`/settlements/${row.id}/details`)
    detailItems.value = res.items || []
  } catch {
    detailItems.value = []
  }
}

const handleAction = async (row: Settlement, action: string) => {
  const label = action === 'confirm' ? '确认' : '异议'
  await ElMessageBox.confirm(`确认${label}结算单「${row.settlement_no}」？`, '确认操作')
  try {
    await supplierApi.post(`/settlements/${row.id}/confirm`, { action })
    ElMessage.success(`已${label}`)
    loadSettlements()
  } catch (err: any) {
    ElMessage.error(err.message || `${label}失败`)
  }
}

let disputeTarget: Settlement | null = null
const openDispute = (row: Settlement) => {
  disputeTarget = row
  disputeReason.value = ''
  disputeVisible.value = true
}

const confirmDispute = async () => {
  if (!disputeTarget || !disputeReason.value.trim()) {
    ElMessage.warning('请填写异议原因')
    return
  }
  actionLoading.value = true
  try {
    await supplierApi.post(`/settlements/${disputeTarget.id}/confirm`, {
      action: 'dispute',
      disputeReason: disputeReason.value,
    })
    ElMessage.success('异议已提交')
    disputeVisible.value = false
    loadSettlements()
  } catch (err: any) {
    ElMessage.error(err.message || '提交失败')
  } finally {
    actionLoading.value = false
  }
}

const settlementStatusType = (s: string) => {
  const map: Record<string, string> = { pending: 'warning', confirmed: 'success', disputed: 'danger', paid: '' }
  return map[s] || 'info'
}

const settlementStatusLabel = (s: string) => {
  const map: Record<string, string> = { pending: '待确认', confirmed: '已确认', disputed: '有异议', paid: '已打款' }
  return map[s] || s
}

onMounted(loadSettlements)
</script>

<style scoped>
.settlement { padding: 0; }
.page-header { margin-bottom: 20px; }
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; }
.state-container { min-height: 300px; display: flex; align-items: center; justify-content: center; }
.commission { color: #f59e0b; }
.refund { color: #ef4444; }
.payable { color: #059669; font-weight: 600; }
.payable.large { font-size: 18px; }
.pagination { margin-top: 16px; justify-content: flex-end; }
.mb-4 { margin-bottom: 16px; }
h4 { margin: 16px 0 8px; font-size: 15px; font-weight: 600; }
</style>
