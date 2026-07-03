<template>
  <div class="distributor-commission">
    <!-- Summary cards -->
    <div class="summary-cards">
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">累计佣金</div>
        <div class="summary-value">¥{{ formatMoney(summary.totalAmount) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card frozen">
        <div class="summary-label">冻结中</div>
        <div class="summary-value">¥{{ formatMoney(summary.frozenAmount) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card withdrawable">
        <div class="summary-label">可提现</div>
        <div class="summary-value">¥{{ formatMoney(summary.withdrawableAmount) }}</div>
      </el-card>
    </div>

    <!-- Filters -->
    <el-card shadow="hover" class="filter-card">
      <div class="filter-bar">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          @change="loadCommissions"
        />
        <el-select v-model="statusFilter" placeholder="佣金状态" clearable @change="loadCommissions">
          <el-option label="待结算" value="pending" />
          <el-option label="已冻结" value="frozen" />
          <el-option label="可提现" value="withdrawable" />
          <el-option label="已提现" value="withdrawn" />
          <el-option label="已追回" value="recovered" />
        </el-select>
        <el-select v-model="categoryFilter" placeholder="品类" clearable @change="loadCommissions">
          <el-option label="境内游" value="domestic" />
          <el-option label="出境游" value="outbound" />
          <el-option label="邮轮游" value="cruise" />
        </el-select>
        <el-button type="primary" @click="exportExcel" :loading="exporting">
          <el-icon><Download /></el-icon>
          导出Excel
        </el-button>
      </div>

      <!-- L1 tag toggle -->
      <div v-if="isLevel1" class="tag-filter">
        <el-radio-group v-model="commissionTypeFilter" @change="loadCommissions">
          <el-radio-button value="all">全部</el-radio-button>
          <el-radio-button value="self">自营佣金</el-radio-button>
          <el-radio-button value="team">团队佣金</el-radio-button>
        </el-radio-group>
      </div>
    </el-card>

    <!-- Commission table -->
    <el-card shadow="hover">
      <el-table :data="commissions" stripe v-loading="loading">
        <el-table-column prop="orderNo" label="来源订单号" width="160" />
        <el-table-column prop="productName" label="产品名称" min-width="180" show-overflow-tooltip />
        <el-table-column prop="category" label="品类" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="categoryTag(row.category)" size="small">
              {{ categoryName(row.category) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="orderActualAmount" label="实付金额" width="120" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.orderActualAmount) }}
          </template>
        </el-table-column>
        <el-table-column prop="commissionRate" label="佣金比例" width="100" align="center">
          <template #default="{ row }">
            {{ row.commissionRate }}%
          </template>
        </el-table-column>
        <el-table-column prop="commissionAmount" label="佣金金额" width="120" align="right">
          <template #default="{ row }">
            <span class="commission-amount">¥{{ formatMoney(row.commissionAmount) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="佣金类型" width="100" align="center">
          <template #default="{ row }">
            <el-tag
              v-if="isLevel1"
              :type="row.commissionLevel === 1 ? 'primary' : 'warning'"
              size="small"
            >
              {{ row.commissionLevel === 1 ? '自营佣金' : '团队佣金' }}
            </el-tag>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="statusTag(row.status)" size="small">
              {{ statusName(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="settledAt" label="结算时间" width="120">
          <template #default="{ row }">
            {{ row.settledAt ? formatDate(row.settledAt) : '—' }}
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="total, prev, pager, next"
          @current-change="loadCommissions"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useDistributorStore } from '@/stores/distributor'
import { distributorApi } from '@/api/distributor/request'

const distributorStore = useDistributorStore()
const isLevel1 = computed(() => distributorStore.isLevel1)

interface CommissionItem {
  id: number
  orderNo: string
  productName: string
  category: string
  orderActualAmount: number
  commissionRate: number
  commissionAmount: number
  commissionLevel: 1 | 2
  status: string
  settledAt: string | null
}

const commissions = ref<CommissionItem[]>([])
const loading = ref(false)
const exporting = ref(false)
const dateRange = ref<[string, string] | null>(null)
const statusFilter = ref('')
const categoryFilter = ref('')
const commissionTypeFilter = ref('all')
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)

const summary = ref({
  totalAmount: 0,
  frozenAmount: 0,
  withdrawableAmount: 0,
})

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function categoryTag(cat: string): string {
  const map: Record<string, string> = { domestic: 'success', outbound: 'primary', cruise: 'warning' }
  return map[cat] || 'info'
}

function categoryName(cat: string): string {
  const map: Record<string, string> = { domestic: '境内游', outbound: '出境游', cruise: '邮轮游' }
  return map[cat] || cat
}

function statusTag(status: string): string {
  const map: Record<string, string> = {
    pending: 'info', frozen: 'warning', withdrawable: 'success', withdrawn: '', recovered: 'danger',
  }
  return map[status] || 'info'
}

function statusName(status: string): string {
  const map: Record<string, string> = {
    pending: '待结算', frozen: '已冻结', withdrawable: '可提现', withdrawn: '已提现', recovered: '已追回',
  }
  return map[status] || status
}

async function loadCommissions() {
  loading.value = true
  try {
    const params: any = {
      page: currentPage.value,
      pageSize: pageSize.value,
    }
    if (statusFilter.value) params.status = statusFilter.value
    if (categoryFilter.value) params.category = categoryFilter.value
    if (dateRange.value) {
      params.startDate = dateRange.value[0]
      params.endDate = dateRange.value[1]
    }
    // L1 tag filter
    if (isLevel1.value && commissionTypeFilter.value !== 'all') {
      params.commissionLevel = commissionTypeFilter.value === 'self' ? 1 : 2
    }

    const res = await distributorApi.get<any>('/commissions', { params })
    commissions.value = res.items || []
    total.value = res.total || 0

    if (res.summary) {
      summary.value = res.summary
    }
  } catch (err) {
    console.error('Failed to load commissions:', err)
  } finally {
    loading.value = false
  }
}

async function exportExcel() {
  exporting.value = true
  try {
    const params: any = {}
    if (dateRange.value) {
      params.startDate = dateRange.value[0]
      params.endDate = dateRange.value[1]
    }
    const blob = await distributorApi.download('/commissions/export', params)
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `佣金明细_${new Date().toISOString().slice(0, 10)}.xlsx`
    link.click()
    window.URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch (err: any) {
    ElMessage.error(err.message || '导出失败')
  } finally {
    exporting.value = false
  }
}

onMounted(() => {
  loadCommissions()
})
</script>

<style scoped>
.distributor-commission {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.summary-cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}

.summary-card {
  border-radius: 12px !important;
}

.summary-label {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 8px;
}

.summary-value {
  font-size: 24px;
  font-weight: 800;
  color: #1e293b;
}

.summary-card.withdrawable .summary-value {
  color: #059669;
}

.summary-card.frozen .summary-value {
  color: #d97706;
}

.filter-bar {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.tag-filter {
  margin-top: 12px;
}

.commission-amount {
  color: #059669;
  font-weight: 700;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}
</style>
