<template>
  <div class="withdraw-page">
    <!-- Balance card -->
    <div class="balance-card">
      <div class="balance-label">可提现余额</div>
      <div class="balance-value">¥{{ formatMoney(balance) }}</div>
      <div class="balance-tip">最低提现 ¥100.00</div>
      <button
        class="withdraw-btn"
        :class="{ disabled: balance < 100 }"
        :disabled="balance < 100"
        @click="balance >= 100 && (showDialog = true)"
      >
        申请提现
      </button>
    </div>

    <!-- Withdraw dialog -->
    <div v-if="showDialog" class="modal-overlay" @click.self="showDialog = false">
      <div class="dialog-content">
        <div class="dialog-header">
          <h3 class="dialog-title">申请提现</h3>
          <button class="dialog-close" @click="showDialog = false">✕</button>
        </div>

        <div class="dialog-body">
          <div class="form-group">
            <label class="form-label">提现金额</label>
            <input
              v-model="withdrawAmount"
              type="number"
              min="100"
              :max="balance"
              placeholder="请输入提现金额（≥100）"
              class="form-input"
            />
          </div>

          <div class="form-group">
            <label class="form-label">收款银行卡</label>
            <select v-model="selectedBankId" class="form-select">
              <option value="" disabled>请选择银行卡</option>
              <option v-for="card in bankCards" :key="card.id" :value="card.id">
                {{ card.bankName }} ****{{ card.lastFour }}
              </option>
            </select>
          </div>

          <div class="form-tip">提现申请将在工作日24小时内审核</div>
        </div>

        <div class="dialog-footer">
          <button class="cancel-btn" @click="showDialog = false">取消</button>
          <button class="confirm-btn" :disabled="submitting" @click="handleWithdraw">
            {{ submitting ? '提交中...' : '确认提现' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Withdrawal history -->
    <div class="history-section">
      <h3 class="section-title">提现记录</h3>
      <div v-if="withdrawals.length" class="history-list">
        <div v-for="record in withdrawals" :key="record.id" class="history-card">
          <div class="history-header">
            <span class="history-no">{{ record.withdrawalNo }}</span>
            <span class="history-status" :class="record.status">
              {{ withdrawStatusName(record.status) }}
            </span>
          </div>
          <div class="history-body">
            <div class="history-row">
              <span class="history-label">提现金额</span>
              <span class="history-amount">¥{{ formatMoney(record.amount) }}</span>
            </div>
            <div class="history-row">
              <span class="history-label">银行卡</span>
              <span class="history-value">{{ record.bankName }} ****{{ record.bankCardLastFour }}</span>
            </div>
            <div class="history-row">
              <span class="history-label">申请时间</span>
              <span class="history-value">{{ formatDate(record.createdAt) }}</span>
            </div>
            <div v-if="record.auditAt" class="history-row">
              <span class="history-label">审核时间</span>
              <span class="history-value">{{ formatDate(record.auditAt) }}</span>
            </div>
            <div v-if="record.rejectReason" class="history-row">
              <span class="history-label">拒绝原因</span>
              <span class="history-value reject">{{ record.rejectReason }}</span>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="empty-state">暂无提现记录</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

definePageMeta({ layout: 'distributor' })

const balance = ref(0)
const showDialog = ref(false)
const withdrawAmount = ref('')
const selectedBankId = ref('')
const bankCards = ref<any[]>([])
const withdrawals = ref<any[]>([])
const submitting = ref(false)

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function withdrawStatusName(status: string): string {
  const map: Record<string, string> = { pending: '待审核', approved: '已打款', rejected: '已拒绝' }
  return map[status] || status
}

async function handleWithdraw() {
  const amount = parseFloat(withdrawAmount.value)
  if (!amount || amount < 100) {
    alert('最低提现100元')
    return
  }
  if (amount > balance.value) {
    alert('余额不足')
    return
  }
  if (!selectedBankId.value) {
    alert('请选择银行卡')
    return
  }

  submitting.value = true
  try {
    await $fetch('/api/v2/distributor/withdrawals', {
      method: 'POST',
      body: { amount, bankAccountId: selectedBankId.value },
    })
    alert('申请已提交')
    showDialog.value = false
    withdrawAmount.value = ''
    selectedBankId.value = ''
    loadHistory()
    loadBalance()
  } catch (err: any) {
    alert(err.data?.message || '申请失败')
  } finally {
    submitting.value = false
  }
}

async function loadBalance() {
  try {
    const data = await $fetch<any>('/api/v2/distributor/overview')
    balance.value = data.withdrawableAmount || 0
  } catch (err) {
    console.error('Failed to load balance:', err)
  }
}

async function loadBankCards() {
  try {
    const data = await $fetch<any>('/api/v2/distributor/bank-cards')
    bankCards.value = data.items || data || []
  } catch (err) {
    console.error('Failed to load bank cards:', err)
  }
}

async function loadHistory() {
  try {
    const data = await $fetch<any>('/api/v2/distributor/withdrawals')
    withdrawals.value = data.items || []
  } catch (err) {
    console.error('Failed to load history:', err)
  }
}

onMounted(() => {
  loadBalance()
  loadBankCards()
  loadHistory()
})
</script>

<style scoped>
.withdraw-page { display: flex; flex-direction: column; gap: 24px; }

.balance-card {
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  border-radius: 16px;
  padding: 32px;
  text-align: center;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.balance-label { font-size: 15px; color: #94a3b8; margin-bottom: 8px; }
.balance-value { font-size: 42px; font-weight: 800; color: #fff; margin-bottom: 4px; }
.balance-tip { font-size: 13px; color: #64748b; margin-bottom: 24px; }

.withdraw-btn {
  padding: 14px 48px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  border: none;
  border-radius: 10px;
  color: #fff;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
}

.withdraw-btn:hover { transform: translateY(-1px); box-shadow: 0 4px 14px rgba(59, 130, 246, 0.3); }
.withdraw-btn.disabled { opacity: 0.5; cursor: not-allowed; transform: none; box-shadow: none; }

/* Modal */
.modal-overlay {
  position: fixed; top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex; align-items: center; justify-content: center;
  z-index: 1000;
}

.dialog-content {
  background: #fff;
  border-radius: 16px;
  width: 100%;
  max-width: 480px;
  overflow: hidden;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}

.dialog-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid #f1f5f9;
}

.dialog-title { font-size: 18px; font-weight: 700; color: #1e293b; margin: 0; }

.dialog-close {
  width: 32px; height: 32px;
  border: none; background: #f1f5f9;
  border-radius: 8px;
  font-size: 16px; color: #64748b;
  cursor: pointer;
  display: flex; align-items: center; justify-content: center;
}

.dialog-body { padding: 24px; }

.form-group { margin-bottom: 20px; }

.form-label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #334155;
  margin-bottom: 8px;
}

.form-input, .form-select {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  color: #1e293b;
  box-sizing: border-box;
  transition: border-color 0.2s;
  background: #fff;
}

.form-input:focus, .form-select:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.form-tip { font-size: 13px; color: #94a3b8; text-align: center; }

.dialog-footer {
  display: flex;
  border-top: 1px solid #f1f5f9;
}

.cancel-btn, .confirm-btn {
  flex: 1;
  padding: 16px;
  border: none;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
}

.cancel-btn { background: #f8fafc; color: #64748b; border-right: 1px solid #f1f5f9; }
.cancel-btn:hover { background: #f1f5f9; }
.confirm-btn { background: #3b82f6; color: #fff; }
.confirm-btn:hover { background: #2563eb; }
.confirm-btn:disabled { opacity: 0.5; cursor: not-allowed; }

/* History */
.history-section {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 20px;
}

.history-list { display: flex; flex-direction: column; gap: 16px; }

.history-card {
  padding: 16px;
  background: #f8fafc;
  border-radius: 10px;
}

.history-header { display: flex; justify-content: space-between; margin-bottom: 12px; }

.history-no { font-size: 13px; color: #64748b; font-family: monospace; }

.history-status {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 20px;
  font-weight: 600;
}

.history-status.pending { background: #fef3c7; color: #d97706; }
.history-status.approved { background: #d1fae5; color: #059669; }
.history-status.rejected { background: #fee2e2; color: #ef4444; }

.history-row { display: flex; justify-content: space-between; padding: 6px 0; }
.history-label { font-size: 14px; color: #94a3b8; }
.history-value { font-size: 14px; color: #334155; }
.history-value.reject { color: #ef4444; }
.history-amount { font-size: 16px; font-weight: 700; color: #1e293b; }

.empty-state { text-align: center; padding: 60px; color: #94a3b8; font-size: 15px; }
</style>
