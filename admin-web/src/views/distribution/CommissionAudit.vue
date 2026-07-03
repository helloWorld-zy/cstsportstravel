<template>
  <div class="commission-audit">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>佣金结算审核</span>
          <div class="header-actions">
            <el-button @click="loadWithdrawals" :loading="isLoading">刷新</el-button>
            <el-button type="primary" :disabled="!selectedIds.length" @click="batchApprove">批量打款 ({{ selectedIds.length }})</el-button>
          </div>
        </div>
      </template>

      <div class="filter-bar">
        <el-input v-model="filters.distributor_name" placeholder="分销商昵称" clearable style="width: 160px" @clear="loadWithdrawals" @keyup.enter="loadWithdrawals" />
        <el-select v-model="filters.status" placeholder="提现状态" clearable style="width: 140px" @change="loadWithdrawals">
          <el-option label="待审核" value="pending" />
          <el-option label="已打款" value="paid" />
          <el-option label="已拒绝" value="rejected" />
        </el-select>
        <el-button type="primary" @click="loadWithdrawals">搜索</el-button>
      </div>

      <el-table :data="withdrawals" v-loading="isLoading" stripe @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="50" :selectable="(row: any) => row.status === 'pending'" />
        <el-table-column prop="withdrawal_no" label="提现单号" width="200" />
        <el-table-column prop="distributor_name" label="分销商" width="120" />
        <el-table-column label="提现金额" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.amount / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="收款银行" width="120">
          <template #default="{ row }">{{ row.bank_name }}</template>
        </el-table-column>
        <el-table-column label="银行卡号" width="180">
          <template #default="{ row }">{{ maskBankCard(row.bank_card_no) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column prop="reviewed_at" label="审核时间" width="180">
          <template #default="{ row }">{{ formatTime(row.reviewed_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <template v-if="row.status === 'pending'">
              <el-button size="small" type="success" @click="approveWithdrawal(row)">确认打款</el-button>
              <el-button size="small" type="danger" @click="showRejectDialog(row)">拒绝</el-button>
            </template>
            <span v-else-if="row.status === 'rejected'" class="reject-reason" :title="row.reject_reason">{{ row.reject_reason || '--' }}</span>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadWithdrawals" @size-change="loadWithdrawals" />
      </div>
    </el-card>

    <!-- Reject Dialog -->
    <el-dialog v-model="showReject" title="拒绝提现" width="450px">
      <el-form label-width="80px">
        <el-form-item label="分销商">
          <span>{{ rejectTarget?.distributor_name }}</span>
        </el-form-item>
        <el-form-item label="提现金额">
          <span class="amount">¥{{ rejectTarget ? (rejectTarget.amount / 100).toFixed(2) : '0.00' }}</span>
        </el-form-item>
        <el-form-item label="拒绝原因" required>
          <el-input v-model="rejectReason" type="textarea" :rows="4" maxlength="500" show-word-limit placeholder="请输入拒绝原因" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showReject = false">取消</el-button>
        <el-button type="danger" :loading="rejecting" @click="confirmReject">确认拒绝</el-button>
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
const withdrawals = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ distributor_name: '', status: '' })
const selectedIds = ref<number[]>([])
const showReject = ref(false)
const rejectTarget = ref<any>(null)
const rejectReason = ref('')
const rejecting = ref(false)

function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待审核', paid: '已打款', rejected: '已拒绝' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', paid: 'success', rejected: 'danger' }
  return map[s] || 'info'
}
function formatTime(t: string | null): string {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '--'
}
function maskBankCard(card: string): string {
  if (!card) return '--'
  return card.replace(/(\d{4})\d+(\d{4})/, '$1 **** **** $2')
}

function handleSelectionChange(rows: any[]) {
  selectedIds.value = rows.map(r => r.id)
}

async function approveWithdrawal(row: any) {
  try {
    await ElMessageBox.confirm(`确认为 ${row.distributor_name} 打款 ¥${(row.amount / 100).toFixed(2)}？`, '打款确认')
    await adminApi.put(`/admin/distribution/withdrawals/${row.id}/approve`)
    ElMessage.success('已打款')
    loadWithdrawals()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function batchApprove() {
  try {
    await ElMessageBox.confirm(`确认批量打款 ${selectedIds.value.length} 笔提现申请？`, '批量打款确认')
    await adminApi.put('/admin/distribution/withdrawals/batch-approve', { ids: selectedIds.value })
    ElMessage.success('批量打款成功')
    selectedIds.value = []
    loadWithdrawals()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

function showRejectDialog(row: any) {
  rejectTarget.value = row
  rejectReason.value = ''
  showReject.value = true
}

async function confirmReject() {
  if (!rejectReason.value.trim()) {
    ElMessage.warning('请输入拒绝原因')
    return
  }
  rejecting.value = true
  try {
    await adminApi.put(`/admin/distribution/withdrawals/${rejectTarget.value.id}/reject`, { reason: rejectReason.value })
    ElMessage.success('已拒绝')
    showReject.value = false
    loadWithdrawals()
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    rejecting.value = false
  }
}

async function loadWithdrawals() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.distributor_name) params.distributor_name = filters.distributor_name
    if (filters.status) params.status = filters.status
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/distribution/withdrawals', { params })
    withdrawals.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load withdrawals:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadWithdrawals)
</script>

<style scoped>
.commission-audit { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.header-actions { display: flex; gap: 12px; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
.reject-reason { font-size: 12px; color: #909399; cursor: help; }
</style>
