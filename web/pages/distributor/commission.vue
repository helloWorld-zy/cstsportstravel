<template>
  <div class="commission-page">
    <!-- Summary -->
    <div class="summary-cards">
      <div class="summary-card">
        <div class="summary-value">¥{{ formatMoney(summary.totalAmount) }}</div>
        <div class="summary-label">累计佣金</div>
      </div>
      <div class="summary-card frozen">
        <div class="summary-value">¥{{ formatMoney(summary.frozenAmount) }}</div>
        <div class="summary-label">冻结中</div>
      </div>
      <div class="summary-card withdrawable">
        <div class="summary-value">¥{{ formatMoney(summary.withdrawableAmount) }}</div>
        <div class="summary-label">可提现</div>
      </div>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <div class="filter-group">
        <button
          v-for="status in statusOptions"
          :key="status.value"
          class="filter-tag"
          :class="{ active: selectedStatus === status.value }"
          @click="selectedStatus = status.value; loadCommissions()"
        >
          {{ status.label }}
        </button>
      </div>
      <div v-if="isLevel1" class="filter-group">
        <button
          v-for="type in typeOptions"
          :key="type.value"
          class="filter-tag type"
          :class="{ active: selectedType === type.value }"
          @click="selectedType = type.value; loadCommissions()"
        >
          {{ type.label }}
        </button>
      </div>
    </div>

    <!-- Commission list -->
    <div class="commission-list">
      <div v-for="item in commissions" :key="item.id" class="commission-card">
        <div class="card-header">
          <span class="order-no">{{ item.orderNo }}</span>
          <span class="status-badge" :class="item.status">{{ statusName(item.status) }}</span>
        </div>
        <div class="product-name">{{ item.productName }}</div>
        <div class="card-body">
          <div class="info-row">
            <span class="info-label">实付金额</span>
            <span class="info-value">¥{{ formatMoney(item.orderActualAmount) }}</span>
          </div>
          <div class="info-row">
            <span class="info-label">佣金比例</span>
            <span class="info-value">{{ item.commissionRate }}%</span>
          </div>
          <div class="info-row">
            <span class="info-label">佣金金额</span>
            <span class="info-value commission">¥{{ formatMoney(item.commissionAmount) }}</span>
          </div>
          <div class="info-row" v-if="item.settledAt">
            <span class="info-label">结算时间</span>
            <span class="info-value">{{ formatDate(item.settledAt) }}</span>
          </div>
        </div>
        <div v-if="isLevel1" class="card-footer">
          <span class="commission-type" :class="item.commissionLevel === 1 ? 'self' : 'team'">
            {{ item.commissionLevel === 1 ? '自营佣金' : '团队佣金' }}
          </span>
        </div>
      </div>

      <div v-if="!commissions.length" class="empty-state">暂无佣金记录</div>
    </div>

    <!-- Export -->
    <div class="export-bar" v-if="commissions.length">
      <button class="export-btn" @click="exportExcel">📥 导出 Excel</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

definePageMeta({ layout: 'distributor' })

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

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function statusName(status: string): string {
  const map: Record<string, string> = {
    pending: '待结算', frozen: '已冻结', withdrawable: '可提现', withdrawn: '已提现', recovered: '已追回',
  }
  return map[status] || status
}

async function loadCommissions() {
  try {
    const params: any = {}
    if (selectedStatus.value) params.status = selectedStatus.value
    if (isLevel1.value && selectedType.value !== 'all') {
      params.commissionLevel = selectedType.value === 'self' ? 1 : 2
    }

    const data = await $fetch<any>('/api/v2/distributor/commissions', { params })
    commissions.value = data.items || []
    if (data.summary) summary.value = data.summary
  } catch (err) {
    console.error('Failed to load commissions:', err)
  }
}

function exportExcel() {
  alert('导出功能开发中')
}

onMounted(() => {
  const info = localStorage.getItem('distributor_info')
  if (info) {
    try {
      const parsed = JSON.parse(info)
      isLevel1.value = parsed.distributor_level === 1
    } catch {}
  }
  loadCommissions()
})
</script>

<style scoped>
.commission-page { display: flex; flex-direction: column; gap: 20px; }

.summary-cards { display: flex; gap: 16px; }

.summary-card {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  text-align: center;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.summary-value { font-size: 24px; font-weight: 800; color: #1e293b; margin-bottom: 4px; }
.summary-label { font-size: 13px; color: #94a3b8; }
.summary-card.withdrawable .summary-value { color: #059669; }
.summary-card.frozen .summary-value { color: #d97706; }

.filter-bar { display: flex; flex-wrap: wrap; gap: 12px; }

.filter-group { display: flex; gap: 6px; }

.filter-tag {
  padding: 8px 16px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  font-size: 13px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.filter-tag:hover { border-color: #93c5fd; }
.filter-tag.active { background: #3b82f6; color: #fff; border-color: #3b82f6; }
.filter-tag.type.active { background: #6366f1; border-color: #6366f1; }

.commission-list { display: flex; flex-direction: column; gap: 16px; }

.commission-card {
  background: #fff;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.card-header { display: flex; justify-content: space-between; margin-bottom: 8px; }
.order-no { font-size: 13px; color: #64748b; font-family: monospace; }

.status-badge {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 20px;
  font-weight: 600;
}

.status-badge.pending { background: #fef3c7; color: #d97706; }
.status-badge.frozen { background: #fef3c7; color: #d97706; }
.status-badge.withdrawable { background: #d1fae5; color: #059669; }
.status-badge.withdrawn { background: #e0e7ff; color: #4f46e5; }
.status-badge.recovered { background: #fee2e2; color: #ef4444; }

.product-name { font-size: 15px; font-weight: 700; color: #1e293b; margin-bottom: 12px; }

.card-body { margin-bottom: 8px; }

.info-row {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
}

.info-label { font-size: 14px; color: #94a3b8; }
.info-value { font-size: 14px; color: #334155; }
.info-value.commission { color: #059669; font-weight: 700; font-size: 16px; }

.card-footer {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f1f5f9;
}

.commission-type {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 20px;
  font-weight: 600;
}

.commission-type.self { background: #eff6ff; color: #3b82f6; }
.commission-type.team { background: #fef3c7; color: #d97706; }

.export-bar { display: flex; justify-content: flex-end; }

.export-btn {
  padding: 10px 24px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  color: #334155;
  cursor: pointer;
  transition: all 0.2s;
}

.export-btn:hover { border-color: #3b82f6; color: #3b82f6; }

.empty-state { text-align: center; padding: 60px; color: #94a3b8; font-size: 15px; }
</style>
