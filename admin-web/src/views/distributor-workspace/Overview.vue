<template>
  <div class="distributor-overview">
    <!-- Core asset cards -->
    <div class="asset-cards">
      <el-card class="asset-card total" shadow="hover">
        <div class="asset-label">累计佣金</div>
        <div class="asset-value">¥{{ formatMoney(overview.totalCommission) }}</div>
        <div class="asset-sub">历史佣金总额</div>
      </el-card>
      <el-card class="asset-card withdrawable" shadow="hover">
        <div class="asset-label">可提现金额</div>
        <div class="asset-value">¥{{ formatMoney(overview.withdrawableAmount) }}</div>
        <div class="asset-sub">当前可申请提现</div>
      </el-card>
      <el-card class="asset-card frozen" shadow="hover">
        <div class="asset-label">冻结中金额</div>
        <div class="asset-value">¥{{ formatMoney(overview.frozenAmount) }}</div>
        <div class="asset-sub">冻结期结束后可提现</div>
      </el-card>
    </div>

    <!-- Today stats -->
    <div class="today-stats">
      <el-card shadow="hover">
        <template #header>
          <span class="card-title">今日数据</span>
        </template>
        <div class="stats-row">
          <div class="stat-item">
            <span class="stat-value">{{ overview.todayOrders }}</span>
            <span class="stat-label">今日订单</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">¥{{ formatMoney(overview.todayCommission) }}</span>
            <span class="stat-label">今日佣金</span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Quick actions -->
    <div class="quick-actions">
      <el-card shadow="hover">
        <template #header>
          <span class="card-title">快捷操作</span>
        </template>
        <div class="action-grid">
          <div class="action-item" @click="$router.push('/distributor/promote')">
            <el-icon class="action-icon promote"><Link /></el-icon>
            <span>生成推广链接</span>
          </div>
          <div class="action-item" @click="$router.push('/distributor/commission')">
            <el-icon class="action-icon commission"><Money /></el-icon>
            <span>查看佣金明细</span>
          </div>
          <div class="action-item" @click="$router.push('/distributor/withdraw')">
            <el-icon class="action-icon withdraw"><Wallet /></el-icon>
            <span>申请提现</span>
          </div>
          <div
            v-if="isLevel1"
            class="action-item"
            @click="$router.push('/distributor/team')"
          >
            <el-icon class="action-icon team"><UserFilled /></el-icon>
            <span>我的团队</span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Announcements -->
    <div class="announcements">
      <el-card shadow="hover">
        <template #header>
          <span class="card-title">最新公告</span>
        </template>
        <div v-if="overview.announcements?.length" class="announcement-list">
          <div
            v-for="item in overview.announcements"
            :key="item.title"
            class="announcement-item"
          >
            <div class="announcement-title">{{ item.title }}</div>
            <div class="announcement-content">{{ item.content }}</div>
            <div class="announcement-time">{{ formatTime(item.createdAt) }}</div>
          </div>
        </div>
        <el-empty v-else description="暂无公告" :image-size="80" />
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Link, Money, Wallet, UserFilled } from '@element-plus/icons-vue'
import { useDistributorStore } from '@/stores/distributor'
import { distributorApi } from '@/api/distributor/request'

const distributorStore = useDistributorStore()
const isLevel1 = computed(() => distributorStore.isLevel1)

interface OverviewData {
  totalCommission: number
  withdrawableAmount: number
  frozenAmount: number
  todayOrders: number
  todayCommission: number
  announcements: Array<{
    title: string
    content: string
    createdAt: string
  }>
}

const overview = ref<OverviewData>({
  totalCommission: 0,
  withdrawableAmount: 0,
  frozenAmount: 0,
  todayOrders: 0,
  todayCommission: 0,
  announcements: [],
})

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatTime(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onMounted(async () => {
  try {
    const data = await distributorApi.get<OverviewData>('/overview')
    overview.value = data
  } catch (err) {
    console.error('Failed to load overview:', err)
  }
})
</script>

<style scoped>
.distributor-overview {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.asset-cards {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}

.asset-card {
  border-radius: 12px !important;
  transition: transform 0.2s, box-shadow 0.2s;
}

.asset-card:hover {
  transform: translateY(-2px);
}

.asset-label {
  font-size: 14px;
  color: #64748b;
  margin-bottom: 8px;
}

.asset-value {
  font-size: 28px;
  font-weight: 800;
  margin-bottom: 4px;
}

.asset-sub {
  font-size: 12px;
  color: #94a3b8;
}

.asset-card.total .asset-value {
  color: #1e40af;
}

.asset-card.withdrawable .asset-value {
  color: #059669;
}

.asset-card.frozen .asset-value {
  color: #d97706;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
}

.stats-row {
  display: flex;
  gap: 48px;
}

.stat-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.stat-value {
  font-size: 24px;
  font-weight: 800;
  color: #1e293b;
}

.stat-label {
  font-size: 13px;
  color: #64748b;
}

.action-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.action-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 24px 16px;
  border-radius: 12px;
  background: #f8fafc;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 14px;
  font-weight: 600;
  color: #334155;
}

.action-item:hover {
  background: #eff6ff;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.1);
}

.action-icon {
  font-size: 28px;
  padding: 12px;
  border-radius: 12px;
}

.action-icon.promote {
  color: #3b82f6;
  background: rgba(59, 130, 246, 0.1);
}

.action-icon.commission {
  color: #059669;
  background: rgba(5, 150, 105, 0.1);
}

.action-icon.withdraw {
  color: #d97706;
  background: rgba(217, 119, 6, 0.1);
}

.action-icon.team {
  color: #6366f1;
  background: rgba(99, 102, 241, 0.1);
}

.announcement-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.announcement-item {
  padding: 16px;
  border-radius: 8px;
  background: #f8fafc;
  border-left: 3px solid #3b82f6;
}

.announcement-title {
  font-size: 14px;
  font-weight: 700;
  color: #1e293b;
  margin-bottom: 4px;
}

.announcement-content {
  font-size: 13px;
  color: #475569;
  line-height: 1.5;
  margin-bottom: 4px;
}

.announcement-time {
  font-size: 12px;
  color: #94a3b8;
}

@media (max-width: 768px) {
  .asset-cards {
    grid-template-columns: 1fr;
  }

  .action-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
