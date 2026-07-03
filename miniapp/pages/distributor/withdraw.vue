<template>
  <view class="distributor-withdraw">
    <!-- Balance card -->
    <view class="balance-card">
      <text class="balance-label">可提现余额</text>
      <text class="balance-value">¥{{ formatMoney(balance) }}</text>
      <text class="balance-tip">最低提现 ¥100.00</text>
      <view
        class="withdraw-btn"
        :class="{ disabled: balance < 100 }"
        @tap="balance >= 100 && (showDialog = true)"
      >
        <text>申请提现</text>
      </view>
    </view>

    <!-- Withdraw dialog -->
    <view v-if="showDialog" class="dialog-mask" @tap.self="showDialog = false">
      <view class="dialog-content">
        <view class="dialog-header">
          <text class="dialog-title">申请提现</text>
          <view class="dialog-close" @tap="showDialog = false">
            <text>✕</text>
          </view>
        </view>

        <view class="dialog-body">
          <view class="form-group">
            <text class="form-label">提现金额</text>
            <input
              v-model="withdrawAmount"
              type="digit"
              placeholder="请输入提现金额（≥100）"
              class="form-input"
            />
          </view>

          <view class="form-group">
            <text class="form-label">收款银行卡</text>
            <picker
              :range="bankCardOptions"
              :value="selectedBankIndex"
              @change="onBankChange"
            >
              <view class="form-picker">
                <text>{{ selectedBankLabel || '请选择银行卡' }}</text>
                <text class="picker-arrow">▼</text>
              </view>
            </picker>
          </view>

          <view class="form-tip">
            <text>提现申请将在工作日24小时内审核</text>
          </view>
        </view>

        <view class="dialog-footer">
          <view class="cancel-btn" @tap="showDialog = false">
            <text>取消</text>
          </view>
          <view class="confirm-btn" @tap="handleWithdraw">
            <text>确认提现</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Withdrawal history -->
    <view class="history-section">
      <view class="section-title">提现记录</view>
      <view
        v-for="record in withdrawals"
        :key="record.id"
        class="history-card"
      >
        <view class="history-header">
          <text class="history-no">{{ record.withdrawalNo }}</text>
          <text class="history-status" :class="record.status">
            {{ withdrawStatusName(record.status) }}
          </text>
        </view>
        <view class="history-body">
          <view class="history-row">
            <text class="history-label">提现金额</text>
            <text class="history-amount">¥{{ formatMoney(record.amount) }}</text>
          </view>
          <view class="history-row">
            <text class="history-label">银行卡</text>
            <text class="history-value">{{ record.bankName }} ****{{ record.bankCardLastFour }}</text>
          </view>
          <view class="history-row">
            <text class="history-label">申请时间</text>
            <text class="history-value">{{ formatDate(record.createdAt) }}</text>
          </view>
          <view v-if="record.rejectReason" class="history-row">
            <text class="history-label">拒绝原因</text>
            <text class="history-value reject">{{ record.rejectReason }}</text>
          </view>
        </view>
      </view>

      <view v-if="!withdrawals.length" class="empty-state">
        <text>暂无提现记录</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

const balance = ref(0)
const showDialog = ref(false)
const withdrawAmount = ref('')
const selectedBankIndex = ref(0)
const bankCards = ref<any[]>([])
const withdrawals = ref<any[]>([])

const bankCardOptions = computed(() =>
  bankCards.value.map(c => `${c.bankName} (${c.lastFour})`)
)
const selectedBankLabel = computed(() => bankCardOptions.value[selectedBankIndex.value] || '')

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function withdrawStatusName(status: string): string {
  const map: Record<string, string> = { pending: '待审核', approved: '已打款', rejected: '已拒绝' }
  return map[status] || status
}

function onBankChange(e: any) {
  selectedBankIndex.value = e.detail.value
}

async function handleWithdraw() {
  const amount = parseFloat(withdrawAmount.value)
  if (!amount || amount < 100) {
    uni.showToast({ title: '最低提现100元', icon: 'none' })
    return
  }
  if (amount > balance.value) {
    uni.showToast({ title: '余额不足', icon: 'none' })
    return
  }
  if (!bankCards.value[selectedBankIndex.value]) {
    uni.showToast({ title: '请选择银行卡', icon: 'none' })
    return
  }

  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/withdrawals',
      method: 'POST',
      data: {
        amount,
        bankAccountId: bankCards.value[selectedBankIndex.value].id,
      },
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      uni.showToast({ title: '申请已提交', icon: 'success' })
      showDialog.value = false
      withdrawAmount.value = ''
      loadHistory()
      loadBalance()
    } else {
      uni.showToast({ title: res.data?.message || '申请失败', icon: 'none' })
    }
  } catch (err) {
    uni.showToast({ title: '网络错误', icon: 'none' })
  }
}

async function loadBalance() {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/overview',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      balance.value = res.data.data.withdrawableAmount || 0
    }
  } catch (err) {
    console.error('Failed to load balance:', err)
  }
}

async function loadBankCards() {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/bank-cards',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      bankCards.value = res.data.data.items || res.data.data || []
    }
  } catch (err) {
    console.error('Failed to load bank cards:', err)
  }
}

async function loadHistory() {
  try {
    const token = uni.getStorageSync('distributor_token')
    const res = await uni.request({
      url: '/api/v2/distributor/withdrawals',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      withdrawals.value = res.data.data.items || []
    }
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
.distributor-withdraw {
  padding: 16px;
  background: #f5f5f5;
  min-height: 100vh;
}

.balance-card {
  background: linear-gradient(135deg, #1e3a5f 0%, #1e293b 100%);
  border-radius: 16px;
  padding: 24px;
  text-align: center;
  margin-bottom: 16px;
}

.balance-label {
  font-size: 14px;
  color: #94a3b8;
  display: block;
  margin-bottom: 8px;
}

.balance-value {
  font-size: 36px;
  font-weight: bold;
  color: #fff;
  display: block;
  margin-bottom: 4px;
}

.balance-tip {
  font-size: 12px;
  color: #64748b;
  display: block;
  margin-bottom: 20px;
}

.withdraw-btn {
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  border-radius: 8px;
  padding: 12px;
  color: #fff;
  font-size: 15px;
  font-weight: 600;
}

.withdraw-btn.disabled {
  opacity: 0.5;
}

/* Dialog */
.dialog-mask {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 999;
}

.dialog-content {
  width: 85%;
  background: #fff;
  border-radius: 16px;
  overflow: hidden;
}

.dialog-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
}

.dialog-title {
  font-size: 16px;
  font-weight: bold;
  color: #1e293b;
}

.dialog-close {
  font-size: 18px;
  color: #999;
  padding: 4px;
}

.dialog-body {
  padding: 20px;
}

.form-group {
  margin-bottom: 16px;
}

.form-label {
  font-size: 13px;
  color: #666;
  display: block;
  margin-bottom: 8px;
}

.form-input {
  width: 100%;
  padding: 12px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  box-sizing: border-box;
}

.form-picker {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  color: #333;
}

.picker-arrow {
  font-size: 12px;
  color: #999;
}

.form-tip {
  font-size: 12px;
  color: #999;
  text-align: center;
}

.dialog-footer {
  display: flex;
  border-top: 1px solid #f0f0f0;
}

.cancel-btn,
.confirm-btn {
  flex: 1;
  text-align: center;
  padding: 14px;
  font-size: 15px;
  font-weight: 600;
}

.cancel-btn {
  color: #666;
  border-right: 1px solid #f0f0f0;
}

.confirm-btn {
  color: #3b82f6;
}

/* History */
.history-section {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #1e293b;
  margin-bottom: 12px;
  display: block;
}

.history-card {
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.history-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.history-no {
  font-size: 13px;
  color: #666;
  font-family: monospace;
}

.history-status {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.history-status.pending {
  background: #fef3c7;
  color: #d97706;
}

.history-status.approved {
  background: #d1fae5;
  color: #059669;
}

.history-status.rejected {
  background: #fee2e2;
  color: #ef4444;
}

.history-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}

.history-label {
  font-size: 13px;
  color: #999;
}

.history-value {
  font-size: 13px;
  color: #333;
}

.history-value.reject {
  color: #ef4444;
}

.history-amount {
  font-size: 15px;
  font-weight: bold;
  color: #1e293b;
}

.empty-state {
  text-align: center;
  padding: 24px;
  color: #999;
  font-size: 14px;
}
</style>
