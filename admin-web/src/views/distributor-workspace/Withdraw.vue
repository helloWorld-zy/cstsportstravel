<template>
  <div class="distributor-withdraw">
    <!-- Balance card -->
    <el-card shadow="hover" class="balance-card">
      <div class="balance-main">
        <div class="balance-info">
          <div class="balance-label">可提现余额</div>
          <div class="balance-value">¥{{ formatMoney(withdrawableBalance) }}</div>
          <div class="balance-tip">最低提现金额 ¥100.00</div>
        </div>
        <el-button
          type="primary"
          size="large"
          :disabled="withdrawableBalance < 100"
          @click="showWithdrawDialog = true"
        >
          申请提现
        </el-button>
      </div>
    </el-card>

    <!-- Withdraw dialog -->
    <el-dialog
      v-model="showWithdrawDialog"
      title="申请提现"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form
        :model="withdrawForm"
        :rules="withdrawRules"
        ref="withdrawFormRef"
        label-width="100px"
      >
        <el-form-item label="可提现余额">
          <span class="dialog-balance">¥{{ formatMoney(withdrawableBalance) }}</span>
        </el-form-item>
        <el-form-item label="提现金额" prop="amount">
          <el-input-number
            v-model="withdrawForm.amount"
            :min="100"
            :max="withdrawableBalance"
            :step="100"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="收款银行卡" prop="bankAccountId">
          <el-select v-model="withdrawForm.bankAccountId" placeholder="请选择银行卡" style="width: 100%">
            <el-option
              v-for="card in bankCards"
              :key="card.id"
              :label="`${card.bankName} (${card.lastFour})`"
              :value="card.id"
            />
          </el-select>
        </el-form-item>
        <el-alert type="info" show-icon :closable="false">
          <template #title>
            提现申请提交后将在工作日24小时内审核，审核通过后自动打款至银行卡。
          </template>
        </el-alert>
      </el-form>
      <template #footer>
        <el-button @click="showWithdrawDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleWithdraw">
          确认提现
        </el-button>
      </template>
    </el-dialog>

    <!-- Withdrawal history -->
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span class="card-title">提现记录</span>
          <el-select v-model="historyStatusFilter" placeholder="状态筛选" clearable style="width: 140px" @change="loadHistory">
            <el-option label="待审核" value="pending" />
            <el-option label="已打款" value="approved" />
            <el-option label="已拒绝" value="rejected" />
          </el-select>
        </div>
      </template>

      <el-table :data="withdrawals" stripe v-loading="loading">
        <el-table-column prop="withdrawalNo" label="提现单号" width="180" />
        <el-table-column prop="amount" label="提现金额" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ formatMoney(row.amount) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="withdrawStatusTag(row.status)" size="small">
              {{ withdrawStatusName(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="bankName" label="收款银行" width="140" />
        <el-table-column prop="bankCardLastFour" label="银行卡号" width="120">
          <template #default="{ row }">
            **** **** **** {{ row.bankCardLastFour }}
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="申请时间" width="120">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="reviewedAt" label="审核时间" width="120">
          <template #default="{ row }">
            {{ row.reviewedAt ? formatDate(row.reviewedAt) : '—' }}
          </template>
        </el-table-column>
        <el-table-column prop="rejectReason" label="拒绝原因" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.rejectReason || '—' }}
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="historyTotal > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="historyTotal"
          layout="total, prev, pager, next"
          @current-change="loadHistory"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { distributorApi } from '@/api/distributor/request'

interface WithdrawalRecord {
  id: number
  withdrawalNo: string
  amount: number
  status: string
  bankName: string
  bankCardLastFour: string
  createdAt: string
  reviewedAt: string | null
  rejectReason: string | null
}

interface BankCard {
  id: number
  bankName: string
  lastFour: string
}

const showWithdrawDialog = ref(false)
const submitting = ref(false)
const loading = ref(false)
const withdrawFormRef = ref<FormInstance>()
const withdrawals = ref<WithdrawalRecord[]>([])
const bankCards = ref<BankCard[]>([])
const withdrawableBalance = ref(0)
const historyStatusFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const historyTotal = ref(0)

const withdrawForm = ref({
  amount: 100,
  bankAccountId: undefined as number | undefined,
})

const withdrawRules: FormRules = {
  amount: [
    { required: true, message: '请输入提现金额', trigger: 'blur' },
    { type: 'number', min: 100, message: '最低提现金额为100元', trigger: 'blur' },
  ],
  bankAccountId: [
    { required: true, message: '请选择收款银行卡', trigger: 'change' },
  ],
}

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function withdrawStatusTag(status: string): string {
  const map: Record<string, string> = { pending: 'warning', approved: 'success', rejected: 'danger' }
  return map[status] || 'info'
}

function withdrawStatusName(status: string): string {
  const map: Record<string, string> = { pending: '待审核', approved: '已打款', rejected: '已拒绝' }
  return map[status] || status
}

async function handleWithdraw() {
  if (!withdrawFormRef.value) return
  try {
    await withdrawFormRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  try {
    await distributorApi.post('/withdrawals', {
      amount: withdrawForm.value.amount,
      bankAccountId: withdrawForm.value.bankAccountId,
    })
    ElMessage.success('提现申请已提交')
    showWithdrawDialog.value = false
    loadHistory()
    loadBalance()
  } catch (err: any) {
    ElMessage.error(err.message || '提现申请失败')
  } finally {
    submitting.value = false
  }
}

async function loadBalance() {
  try {
    const res = await distributorApi.get<any>('/overview')
    withdrawableBalance.value = res.withdrawableAmount || 0
  } catch (err) {
    console.error('Failed to load balance:', err)
  }
}

async function loadBankCards() {
  try {
    const res = await distributorApi.get<any>('/bank-cards')
    bankCards.value = res.items || res || []
  } catch (err) {
    console.error('Failed to load bank cards:', err)
  }
}

async function loadHistory() {
  loading.value = true
  try {
    const params: any = {
      page: currentPage.value,
      pageSize: pageSize.value,
    }
    if (historyStatusFilter.value) params.status = historyStatusFilter.value

    const res = await distributorApi.get<any>('/withdrawals', { params })
    withdrawals.value = res.items || []
    historyTotal.value = res.total || 0
  } catch (err) {
    console.error('Failed to load history:', err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadBalance()
  loadBankCards()
  loadHistory()
})
</script>

<style scoped>
.distributor-withdraw {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.balance-card {
  border-radius: 12px !important;
  background: linear-gradient(135deg, #1e3a5f 0%, #1e293b 100%) !important;
}

.balance-card :deep(.el-card__body) {
  padding: 32px;
}

.balance-main {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.balance-label {
  font-size: 14px;
  color: #94a3b8;
  margin-bottom: 8px;
}

.balance-value {
  font-size: 36px;
  font-weight: 800;
  color: #fff;
  margin-bottom: 4px;
}

.balance-tip {
  font-size: 12px;
  color: #64748b;
}

.dialog-balance {
  font-size: 20px;
  font-weight: 800;
  color: #059669;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
}

.amount {
  color: #1e293b;
  font-weight: 700;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}
</style>
