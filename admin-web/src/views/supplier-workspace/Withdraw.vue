<template>
  <div class="withdraw">
    <div class="page-header">
      <h2>提现管理</h2>
    </div>

    <!-- Balance summary card -->
    <el-card class="balance-card">
      <div class="balance-row">
        <div class="balance-item">
          <span class="label">可提现余额</span>
          <span class="value">¥{{ balance.withdrawable?.toFixed(2) || '0.00' }}</span>
        </div>
        <div class="balance-item">
          <span class="label">冻结中金额</span>
          <span class="value frozen">¥{{ balance.frozen?.toFixed(2) || '0.00' }}</span>
        </div>
        <div class="balance-item">
          <span class="label">已提现总额</span>
          <span class="value">¥{{ balance.withdrawn?.toFixed(2) || '0.00' }}</span>
        </div>
      </div>
      <el-button type="primary" @click="showWithdrawForm" :disabled="!balance.withdrawable">
        申请提现
      </el-button>
    </el-card>

    <!-- Withdrawal history -->
    <div class="section-header">
      <h3>提现记录</h3>
    </div>

    <div v-if="loading" class="state-container">
      <el-skeleton :rows="4" animated />
    </div>

    <div v-else-if="records.length === 0" class="state-container">
      <el-empty description="暂无提现记录" />
    </div>

    <el-table v-else :data="records" stripe>
      <el-table-column prop="withdrawal_no" label="提现单号" width="220" />
      <el-table-column prop="amount" label="提现金额" width="130" align="right">
        <template #default="{ row }">
          <span class="amount">¥{{ row.amount?.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="bank_name" label="收款银行" width="150" />
      <el-table-column prop="bank_account_name" label="账户名" width="120" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="withdrawStatusType(row.status)" size="small">
            {{ withdrawStatusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="申请时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column prop="reviewed_at" label="审核时间" width="180">
        <template #default="{ row }">{{ formatTime(row.reviewed_at) }}</template>
      </el-table-column>
      <el-table-column prop="reject_reason" label="拒绝原因" min-width="150">
        <template #default="{ row }">{{ row.reject_reason || '-' }}</template>
      </el-table-column>
    </el-table>

    <!-- Withdraw form dialog -->
    <el-dialog v-model="withdrawFormVisible" title="申请提现" width="500px">
      <el-form :model="withdrawForm" :rules="withdrawRules" ref="withdrawFormRef" label-width="100px">
        <el-form-item label="可提现余额">
          <span class="balance-display">¥{{ balance.withdrawable?.toFixed(2) || '0.00' }}</span>
        </el-form-item>
        <el-form-item label="提现金额" prop="amount">
          <el-input-number
            v-model="withdrawForm.amount"
            :min="100"
            :max="balance.withdrawable || 0"
            :precision="2"
            :step="100"
            style="width: 100%"
          />
          <div class="form-tip">最低提现金额 ¥100.00</div>
        </el-form-item>
        <el-form-item label="收款账户" prop="bankAccountId">
          <el-select v-model="withdrawForm.bankAccountId" placeholder="选择收款账户" style="width: 100%">
            <el-option
              v-for="bank in bankAccounts"
              :key="bank.id"
              :label="`${bank.bank_name} (${bank.account_tail})`"
              :value="bank.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="withdrawFormVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitWithdraw">确认提现</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { supplierApi } from '@/api/supplier/request'

interface WithdrawalRecord {
  id: number
  withdrawal_no: string
  amount: number
  bank_name: string
  bank_account_name: string
  status: string
  created_at: string
  reviewed_at: string
  reject_reason: string
}

interface BankAccount {
  id: number
  bank_name: string
  account_tail: string
}

const loading = ref(false)
const submitting = ref(false)
const records = ref<WithdrawalRecord[]>([])
const bankAccounts = ref<BankAccount[]>([])
const withdrawFormVisible = ref(false)
const withdrawFormRef = ref<FormInstance>()

const balance = reactive({
  withdrawable: 0,
  frozen: 0,
  withdrawn: 0,
})

const withdrawForm = reactive({
  amount: 100,
  bankAccountId: undefined as number | undefined,
})

const withdrawRules: FormRules = {
  amount: [
    { required: true, message: '请输入提现金额', trigger: 'change' },
  ],
  bankAccountId: [
    { required: true, message: '请选择收款账户', trigger: 'change' },
  ],
}

const loadBalance = async () => {
  try {
    const res = await supplierApi.get<{ withdrawable: number; frozen: number; withdrawn: number }>('/withdrawals/balance')
    Object.assign(balance, res)
  } catch {
    // Silent fail
  }
}

const loadRecords = async () => {
  loading.value = true
  try {
    const res = await supplierApi.get<{ items: WithdrawalRecord[] }>('/withdrawals')
    records.value = res.items || []
  } catch (err: any) {
    ElMessage.error(err.message || '加载提现记录失败')
  } finally {
    loading.value = false
  }
}

const showWithdrawForm = () => {
  withdrawForm.amount = Math.min(100, balance.withdrawable)
  withdrawForm.bankAccountId = undefined
  withdrawFormVisible.value = true
}

const submitWithdraw = async () => {
  if (!withdrawFormRef.value) return
  try {
    await withdrawFormRef.value.validate()
  } catch { return }

  submitting.value = true
  try {
    await supplierApi.post('/withdrawals', {
      amount: withdrawForm.amount,
      bankAccountId: withdrawForm.bankAccountId,
    })
    ElMessage.success('提现申请已提交')
    withdrawFormVisible.value = false
    loadBalance()
    loadRecords()
  } catch (err: any) {
    ElMessage.error(err.message || '提现申请失败')
  } finally {
    submitting.value = false
  }
}

const withdrawStatusType = (s: string) => {
  const map: Record<string, string> = { pending: 'warning', approved: 'success', rejected: 'danger', paid: '' }
  return map[s] || 'info'
}

const withdrawStatusLabel = (s: string) => {
  const map: Record<string, string> = { pending: '待审核', approved: '已通过', rejected: '已拒绝', paid: '已打款' }
  return map[s] || s
}

const formatTime = (s: string) => s ? new Date(s).toLocaleString() : '-'

onMounted(() => {
  loadBalance()
  loadRecords()
})
</script>

<style scoped>
.withdraw { padding: 0; }
.page-header { margin-bottom: 20px; }
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.balance-card { margin-bottom: 24px; }
.balance-row {
  display: flex;
  gap: 48px;
  margin-bottom: 16px;
}
.balance-item { display: flex; flex-direction: column; }
.balance-item .label { font-size: 13px; color: #64748b; margin-bottom: 4px; }
.balance-item .value { font-size: 24px; font-weight: 700; color: #059669; }
.balance-item .value.frozen { color: #f59e0b; }
.section-header { margin: 24px 0 12px; }
.section-header h3 { margin: 0; font-size: 16px; font-weight: 600; }
.state-container { min-height: 200px; display: flex; align-items: center; justify-content: center; }
.amount { font-weight: 600; color: #0891b2; }
.balance-display { font-size: 20px; font-weight: 700; color: #059669; }
.form-tip { font-size: 12px; color: #94a3b8; margin-top: 4px; }
</style>
