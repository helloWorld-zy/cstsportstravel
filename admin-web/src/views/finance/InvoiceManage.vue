<template>
  <div class="invoice-manage">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>发票管理</span>
          <el-button @click="loadInvoices" :loading="isLoading">刷新</el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-input v-model="filters.invoice_no" placeholder="发票号" clearable style="width: 180px" @clear="loadInvoices" @keyup.enter="loadInvoices" />
        <el-input v-model="filters.order_no" placeholder="订单号" clearable style="width: 180px" @clear="loadInvoices" @keyup.enter="loadInvoices" />
        <el-select v-model="filters.status" placeholder="开票状态" clearable style="width: 140px" @change="loadInvoices">
          <el-option label="待审核" value="pending" />
          <el-option label="已开票" value="issued" />
          <el-option label="已驳回" value="rejected" />
          <el-option label="已作废" value="voided" />
        </el-select>
        <el-select v-model="filters.invoice_type" placeholder="发票类型" clearable style="width: 160px" @change="loadInvoices">
          <el-option label="增值税普通发票(电子)" value="normal_electronic" />
          <el-option label="增值税专用发票(电子)" value="special_electronic" />
        </el-select>
        <el-button type="primary" @click="loadInvoices">搜索</el-button>
      </div>

      <el-table :data="invoices" v-loading="isLoading" stripe>
        <el-table-column prop="invoice_no" label="发票号" width="200" />
        <el-table-column prop="order_no" label="关联订单" width="180" />
        <el-table-column prop="invoice_type" label="发票类型" width="180">
          <template #default="{ row }">
            <el-tag>{{ invoiceTypeLabel(row.invoice_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="发票抬头" min-width="150" show-overflow-tooltip />
        <el-table-column prop="tax_no" label="税号" width="180" show-overflow-tooltip />
        <el-table-column label="发票金额" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.amount / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewDetail(row)">详情</el-button>
            <template v-if="row.status === 'pending'">
              <el-button size="small" type="success" @click="issueInvoice(row)">开票</el-button>
              <el-button size="small" type="danger" @click="rejectInvoice(row)">驳回</el-button>
            </template>
            <el-button v-if="row.status === 'issued'" size="small" @click="exportRecord(row)">导出</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadInvoices" @size-change="loadInvoices" />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetailDialog" title="发票详情" width="600px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="发票号">{{ detail.invoice_no }}</el-descriptions-item>
          <el-descriptions-item label="关联订单">{{ detail.order_no }}</el-descriptions-item>
          <el-descriptions-item label="发票类型" :span="2">{{ invoiceTypeLabel(detail.invoice_type) }}</el-descriptions-item>
          <el-descriptions-item label="发票抬头" :span="2">{{ detail.title }}</el-descriptions-item>
          <el-descriptions-item label="税号">{{ detail.tax_no }}</el-descriptions-item>
          <el-descriptions-item label="发票金额"><span class="amount">¥{{ (detail.amount / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="开户银行" v-if="detail.bank_name">{{ detail.bank_name }}</el-descriptions-item>
          <el-descriptions-item label="银行账号" v-if="detail.bank_account">{{ detail.bank_account }}</el-descriptions-item>
          <el-descriptions-item label="注册地址" v-if="detail.address">{{ detail.address }}</el-descriptions-item>
          <el-descriptions-item label="联系电话" v-if="detail.phone">{{ detail.phone }}</el-descriptions-item>
          <el-descriptions-item label="状态"><el-tag :type="statusTagType(detail.status)">{{ statusLabel(detail.status) }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="申请时间">{{ formatTime(detail.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2" v-if="detail.remark">{{ detail.remark }}</el-descriptions-item>
        </el-descriptions>
      </template>
      <template #footer>
        <el-button @click="showDetailDialog = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api/request'
import dayjs from 'dayjs'

const isLoading = ref(false)
const invoices = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ invoice_no: '', order_no: '', status: '', invoice_type: '' })
const showDetailDialog = ref(false)
const detail = ref<any>(null)

function invoiceTypeLabel(t: string): string {
  const map: Record<string, string> = { normal_electronic: '增值税普通发票(电子)', special_electronic: '增值税专用发票(电子)' }
  return map[t] || t
}
function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待审核', issued: '已开票', rejected: '已驳回', voided: '已作废' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', issued: 'success', rejected: 'danger', voided: 'info' }
  return map[s] || 'info'
}
function formatTime(t: string | null): string {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '--'
}

async function viewDetail(row: any) {
  try {
    detail.value = await adminApi.get<any>(`/admin/finance/invoices/${row.id}`)
    showDetailDialog.value = true
  } catch (err: any) {
    ElMessage.error(err.message || '加载失败')
  }
}

async function issueInvoice(row: any) {
  try {
    await ElMessageBox.confirm(`确认为订单 ${row.order_no} 开具发票？`, '开票确认')
    await adminApi.put(`/admin/finance/invoices/${row.id}/issue`)
    ElMessage.success('已开票')
    loadInvoices()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function rejectInvoice(row: any) {
  try {
    const { value } = await ElMessageBox.prompt('请输入驳回原因', '驳回发票', {
      inputType: 'textarea',
      inputValidator: (v) => !!v.trim() || '请输入原因',
    })
    await adminApi.put(`/admin/finance/invoices/${row.id}/reject`, { reason: value })
    ElMessage.success('已驳回')
    loadInvoices()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

function exportRecord(row: any) {
  ElMessage.info('导出功能开发中')
}

async function loadInvoices() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.invoice_no) params.invoice_no = filters.invoice_no
    if (filters.order_no) params.order_no = filters.order_no
    if (filters.status) params.status = filters.status
    if (filters.invoice_type) params.invoice_type = filters.invoice_type
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/finance/invoices', { params })
    invoices.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load invoices:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadInvoices)
</script>

<style scoped>
.invoice-manage { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
</style>
