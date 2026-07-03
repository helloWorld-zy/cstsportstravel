<template>
  <div class="supplier-settlement">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>供应商结算</span>
          <el-button @click="loadSettlements" :loading="isLoading">刷新</el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-input v-model="filters.supplier_name" placeholder="供应商名称" clearable style="width: 180px" @clear="loadSettlements" @keyup.enter="loadSettlements" />
        <el-select v-model="filters.status" placeholder="结算状态" clearable style="width: 140px" @change="loadSettlements">
          <el-option label="待核对" value="pending" />
          <el-option label="已确认" value="confirmed" />
          <el-option label="有异议" value="disputed" />
          <el-option label="已打款" value="paid" />
          <el-option label="已归档" value="archived" />
        </el-select>
        <el-date-picker v-model="filters.period" type="month" placeholder="结算周期" value-format="YYYY-MM" @change="loadSettlements" />
        <el-button type="primary" @click="loadSettlements">搜索</el-button>
      </div>

      <el-table :data="settlements" v-loading="isLoading" stripe>
        <el-table-column prop="statement_no" label="结算单号" width="200" />
        <el-table-column prop="supplier_name" label="供应商" min-width="150" />
        <el-table-column prop="settlement_period" label="结算周期" width="120" />
        <el-table-column label="订单总额" width="120" align="right">
          <template #default="{ row }">¥{{ (row.total_order_amount / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="退款扣减" width="120" align="right">
          <template #default="{ row }">
            <span class="deduction">-¥{{ (row.refund_deduction / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="平台佣金" width="120" align="right">
          <template #default="{ row }">¥{{ (row.platform_commission / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column label="应结算金额" width="130" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.settle_amount / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewDetail(row)">详情</el-button>
            <el-button v-if="row.status === 'confirmed'" size="small" type="primary" @click="handleApprove(row)">审批</el-button>
            <el-button v-if="row.status === 'confirmed'" size="small" @click="showPayDialog(row)">执行打款</el-button>
            <el-button v-if="row.status === 'paid'" size="small" @click="archiveSettlement(row)">归档</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadSettlements" @size-change="loadSettlements" />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetailDialog" title="结算单详情" width="900px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="结算单号">{{ detail.statement_no }}</el-descriptions-item>
          <el-descriptions-item label="供应商">{{ detail.supplier_name }}</el-descriptions-item>
          <el-descriptions-item label="结算周期">{{ detail.settlement_period }}</el-descriptions-item>
          <el-descriptions-item label="状态"><el-tag :type="statusTagType(detail.status)">{{ statusLabel(detail.status) }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="订单总额"><span class="amount">¥{{ (detail.total_order_amount / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="退款扣减"><span class="deduction">-¥{{ (detail.refund_deduction / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="平台佣金">¥{{ (detail.platform_commission / 100).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="应结算金额"><span class="amount" style="font-size: 18px">¥{{ (detail.settle_amount / 100).toFixed(2) }}</span></el-descriptions-item>
        </el-descriptions>

        <h4 style="margin: 20px 0 12px;">订单明细</h4>
        <el-table :data="detail.order_details || []" stripe size="small" max-height="300">
          <el-table-column prop="order_no" label="订单号" width="180" />
          <el-table-column prop="product_name" label="产品名称" min-width="150" />
          <el-table-column prop="departure_date" label="出行日期" width="120" />
          <el-table-column label="订单金额" width="100" align="right">
            <template #default="{ row }">¥{{ (row.amount / 100).toFixed(2) }}</template>
          </el-table-column>
          <el-table-column label="佣金比例" width="100" align="right">
            <template #default="{ row }">{{ row.commission_rate }}%</template>
          </el-table-column>
          <el-table-column label="佣金金额" width="100" align="right">
            <template #default="{ row }">¥{{ (row.commission_amount / 100).toFixed(2) }}</template>
          </el-table-column>
          <el-table-column label="应收金额" width="100" align="right">
            <template #default="{ row }"><span class="amount">¥{{ (row.payable_amount / 100).toFixed(2) }}</span></template>
          </el-table-column>
        </el-table>
      </template>
      <template #footer>
        <el-button @click="showDetailDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- Pay Dialog -->
    <el-dialog v-model="showPayDialogVisible" title="执行打款" width="500px">
      <el-form label-width="100px">
        <el-form-item label="结算金额">
          <span class="amount" style="font-size: 20px">¥{{ payTarget ? (payTarget.settle_amount / 100).toFixed(2) : '0.00' }}</span>
        </el-form-item>
        <el-form-item label="审批级别">
          <el-tag>{{ approvalLevelLabel(payTarget?.settle_amount) }}</el-tag>
        </el-form-item>
        <el-form-item label="收款账户">
          <span>{{ payTarget?.bank_account || '--' }}</span>
        </el-form-item>
        <el-form-item label="回单上传">
          <el-upload action="#" :auto-upload="false" :limit="1" accept=".jpg,.jpeg,.png,.pdf">
            <el-button size="small">选择文件</el-button>
            <template #tip><div class="el-upload__tip">上传银行转账回单</div></template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPayDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="paying" @click="confirmPay">确认打款</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api/request'

const isLoading = ref(false)
const settlements = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ supplier_name: '', status: '', period: '' })
const showDetailDialog = ref(false)
const detail = ref<any>(null)
const showPayDialogVisible = ref(false)
const payTarget = ref<any>(null)
const paying = ref(false)

function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待核对', confirmed: '已确认', disputed: '有异议', paid: '已打款', archived: '已归档' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', confirmed: 'primary', disputed: 'danger', paid: 'success', archived: 'info' }
  return map[s] || 'info'
}
function approvalLevelLabel(amount: number | undefined): string {
  if (!amount) return '--'
  const yuan = amount / 100
  if (yuan <= 10000) return '财务专员审批'
  if (yuan <= 50000) return '财务主管审批'
  return '总监联合审批'
}

async function viewDetail(row: any) {
  try {
    detail.value = await adminApi.get<any>(`/admin/finance/settlements/${row.id}`)
    showDetailDialog.value = true
  } catch (err: any) {
    ElMessage.error(err.message || '加载详情失败')
  }
}

function showPayDialog(row: any) {
  payTarget.value = row
  showPayDialogVisible.value = true
}

async function handleApprove(row: any) {
  try {
    await ElMessageBox.confirm('确认审批通过该结算单？', '审批确认')
    await adminApi.put(`/admin/finance/settlements/${row.id}/approve`)
    ElMessage.success('审批通过')
    loadSettlements()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function confirmPay() {
  paying.value = true
  try {
    await adminApi.put(`/admin/finance/settlements/${payTarget.value.id}/pay`)
    ElMessage.success('打款成功')
    showPayDialogVisible.value = false
    loadSettlements()
  } catch (err: any) {
    ElMessage.error(err.message || '打款失败')
  } finally {
    paying.value = false
  }
}

async function archiveSettlement(row: any) {
  try {
    await ElMessageBox.confirm('确认归档该结算单？', '归档确认')
    await adminApi.put(`/admin/finance/settlements/${row.id}/archive`)
    ElMessage.success('已归档')
    loadSettlements()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function loadSettlements() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.supplier_name) params.supplier_name = filters.supplier_name
    if (filters.status) params.status = filters.status
    if (filters.period) params.period = filters.period
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/finance/settlements', { params })
    settlements.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load settlements:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadSettlements)
</script>

<style scoped>
.supplier-settlement { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
.deduction { color: #e6a23c; }
</style>
