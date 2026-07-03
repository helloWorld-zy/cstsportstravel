<template>
  <view class="distributor-commission">
    <!-- Summary -->
    <view class="summary-cards">
      <view class="summary-card">
        <text class="summary-label">累计佣金</text>
        <text class="summary-value">¥{{ formatMoney(summary.totalAmount) }}</text>
      </view>
      <view class="summary-card frozen">
        <text class="summary-label">冻结中</text>
        <text class="summary-value">¥{{ formatMoney(summary.frozenAmount) }}</text>
      </view>
      <view class="summary-card withdrawable">
        <text class="summary-label">可提现</text>
        <text class="summary-value">¥{{ formatMoney(summary.withdrawableAmount) }}</text>
      </view>
    </view>

    <!-- Filters -->
    <view class="filter-bar">
      <view
        v-for="status in statusOptions"
        :key="status.value"
        class="filter-tag"
        :class="{ active: selectedStatus === status.value }"
        @tap="selectedStatus = status.value; loadCommissions()"
      >
        <text>{{ status.label }}</text>
      </view>
    </view>

    <!-- L1 tag filter -->
    <view v-if="isLevel1" class="type-filter">
      <view
        v-for="type in typeOptions"
        :key="type.value"
        class="type-tag"
        :class="{ active: selectedType === type.value }"
        @tap="selectedType = type.value; loadCommissions()"
      >
        <text>{{ type.label }}</text>
      </view>
    </view>

    <!-- Commission list -->
    <view class="commission-list">
      <view
        v-for="item in commissions"
        :key="item.id"
        class="commission-card"
      >
        <view class="card-header">
          <text class="order-no">{{ item.orderNo }}</text>
          <text class="status" :class="item.status">{{ statusName(item.status) }}</text>
        </view>
        <text class="product-name">{{ item.productName }}</text>
        <view class="card-body">
          <view class="info-row">
            <text class="info-label">实付金额</text>
            <text class="info-value">¥{{ formatMoney(item.orderActualAmount) }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">佣金比例</text>
            <text class="info-value">{{ item.commissionRate }}%</text>
          </view>
          <view class="info-row">
            <text class="info-label">佣金金额</text>
            <text class="info-value commission">¥{{ formatMoney(item.commissionAmount) }}</text>
          </view>
        </view>
        <view v-if="isLevel1" class="card-footer">
          <text class="commission-type" :class="item.commissionLevel === 1 ? 'self' : 'team'">
            {{ item.commissionLevel === 1 ? '自营佣金' : '团队佣金' }}
          </text>
        </view>
      </view>

      <view v-if="!commissions.length" class="empty-state">
        <text>暂无佣金记录</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const commissions = ref<any[]>([])
const selectedStatus = ref('')
const selectedType = ref('all')
const isLevel1 = ref(true)
const summary = ref({
  totalAmount: 0,
  frozenAmount: 0,
  withdrawableAmount: 0,
})

const statusOptions = [
  { label: '全部', value: '' },
  { label: '待结算', value: 'pending' },
  { label: '已冻结', value: 'frozen' },
  { label: '可提现', value: 'withdrawable' },
  { label: '已提现', value: 'withdrawn' },
]

const typeOptions = [
  { label: '全部', value: 'all' },
  { label: '自营佣金', value: 'self' },
  { label: '团队佣金', value: 'team' },
]

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function statusName(status: string): string {
  const map: Record<string, string> = {
    pending: '待结算', frozen: '已冻结', withdrawable: '可提现', withdrawn: '已提现', recovered: '已追回',
  }
  return map[status] || status
}

async function loadCommissions() {
  try {
    const token = uni.getStorageSync('distributor_token')
    const params: any = {}
    if (selectedStatus.value) params.status = selectedStatus.value
    if (isLevel1.value && selectedType.value !== 'all') {
      params.commissionLevel = selectedType.value === 'self' ? 1 : 2
    }

    const res = await uni.request({
      url: '/api/v2/distributor/commissions',
      method: 'GET',
      data: params,
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      commissions.value = res.data.data.items || []
      if (res.data.data.summary) {
        summary.value = res.data.data.summary
      }
    }
  } catch (err) {
    console.error('Failed to load commissions:', err)
  }
}

onMounted(() => {
  const info = uni.getStorageSync('distributor_info')
  if (info) {
    const parsed = typeof info === 'string' ? JSON.parse(info) : info
    isLevel1.value = parsed.distributor_level === 1
  }
  loadCommissions()
})
</script>

<style scoped>
.distributor-commission {
  padding: 16px;
  background: #f5f5f5;
  min-height: 100vh;
}

.summary-cards {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}

.summary-card {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  text-align: center;
}

.summary-label {
  font-size: 12px;
  color: #999;
  display: block;
  margin-bottom: 8px;
}

.summary-value {
  font-size: 18px;
  font-weight: bold;
  color: #1e293b;
  display: block;
}

.summary-card.withdrawable .summary-value {
  color: #059669;
}

.summary-card.frozen .summary-value {
  color: #d97706;
}

.filter-bar {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}

.filter-tag {
  padding: 6px 12px;
  background: #fff;
  border-radius: 20px;
  font-size: 12px;
  color: #666;
}

.filter-tag.active {
  background: #3b82f6;
  color: #fff;
}

.type-filter {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.type-tag {
  padding: 6px 12px;
  background: #fff;
  border-radius: 20px;
  font-size: 12px;
  color: #666;
}

.type-tag.active {
  background: #6366f1;
  color: #fff;
}

.commission-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.commission-card {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.order-no {
  font-size: 13px;
  color: #666;
  font-family: monospace;
}

.status {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.status.pending {
  background: #fef3c7;
  color: #d97706;
}

.status.frozen {
  background: #fef3c7;
  color: #d97706;
}

.status.withdrawable {
  background: #d1fae5;
  color: #059669;
}

.status.withdrawn {
  background: #e0e7ff;
  color: #4f46e5;
}

.product-name {
  font-size: 14px;
  font-weight: 600;
  color: #1e293b;
  display: block;
  margin-bottom: 12px;
}

.info-row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}

.info-label {
  font-size: 13px;
  color: #999;
}

.info-value {
  font-size: 13px;
  color: #333;
}

.info-value.commission {
  color: #059669;
  font-weight: 700;
}

.card-footer {
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid #f0f0f0;
}

.commission-type {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.commission-type.self {
  background: #eff6ff;
  color: #3b82f6;
}

.commission-type.team {
  background: #fef3c7;
  color: #d97706;
}

.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
  font-size: 14px;
}
</style>
