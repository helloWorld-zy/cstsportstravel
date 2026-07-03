<template>
  <view class="distributor-overview">
    <!-- Core asset cards -->
    <view class="asset-cards">
      <view class="asset-card">
        <text class="asset-label">累计佣金</text>
        <text class="asset-value">¥{{ formatMoney(overview.totalCommission) }}</text>
      </view>
      <view class="asset-card withdrawable">
        <text class="asset-label">可提现</text>
        <text class="asset-value">¥{{ formatMoney(overview.withdrawableAmount) }}</text>
      </view>
      <view class="asset-card frozen">
        <text class="asset-label">冻结中</text>
        <text class="asset-value">¥{{ formatMoney(overview.frozenAmount) }}</text>
      </view>
    </view>

    <!-- Today stats -->
    <view class="today-stats">
      <view class="stat-item">
        <text class="stat-value">{{ overview.todayOrders }}</text>
        <text class="stat-label">今日订单</text>
      </view>
      <view class="stat-item">
        <text class="stat-value">¥{{ formatMoney(overview.todayCommission) }}</text>
        <text class="stat-label">今日佣金</text>
      </view>
    </view>

    <!-- Quick actions -->
    <view class="quick-actions">
      <view class="action-item" @tap="goTo('/pages/distributor/promote')">
        <text class="action-icon">🔗</text>
        <text class="action-text">生成推广链接</text>
      </view>
      <view class="action-item" @tap="goTo('/pages/distributor/commission')">
        <text class="action-icon">💰</text>
        <text class="action-text">佣金明细</text>
      </view>
      <view class="action-item" @tap="goTo('/pages/distributor/withdraw')">
        <text class="action-icon">🏦</text>
        <text class="action-text">申请提现</text>
      </view>
      <view v-if="isLevel1" class="action-item" @tap="goTo('/pages/distributor/team')">
        <text class="action-icon">👥</text>
        <text class="action-text">我的团队</text>
      </view>
    </view>

    <!-- Announcements -->
    <view class="announcements">
      <view class="section-title">最新公告</view>
      <view v-if="overview.announcements?.length">
        <view
          v-for="item in overview.announcements"
          :key="item.title"
          class="announcement-item"
        >
          <text class="announcement-title">{{ item.title }}</text>
          <text class="announcement-content">{{ item.content }}</text>
        </view>
      </view>
      <view v-else class="empty-state">
        <text>暂无公告</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const overview = ref({
  totalCommission: 0,
  withdrawableAmount: 0,
  frozenAmount: 0,
  todayOrders: 0,
  todayCommission: 0,
  announcements: [] as Array<{ title: string; content: string }>,
})

const isLevel1 = ref(true)

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function goTo(url: string) {
  uni.navigateTo({ url })
}

onMounted(async () => {
  try {
    const token = uni.getStorageSync('distributor_token')
    if (!token) {
      uni.redirectTo({ url: '/pages/auth/login' })
      return
    }

    const res = await uni.request({
      url: '/api/v2/distributor/overview',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      overview.value = res.data.data
    }

    // Check distributor level
    const info = uni.getStorageSync('distributor_info')
    if (info) {
      const parsed = typeof info === 'string' ? JSON.parse(info) : info
      isLevel1.value = parsed.distributor_level === 1
    }
  } catch (err) {
    console.error('Failed to load overview:', err)
  }
})
</script>

<style scoped>
.distributor-overview {
  padding: 16px;
  background: #f5f5f5;
  min-height: 100vh;
}

.asset-cards {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.asset-card {
  flex: 1;
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  text-align: center;
}

.asset-label {
  font-size: 12px;
  color: #999;
  display: block;
  margin-bottom: 8px;
}

.asset-value {
  font-size: 20px;
  font-weight: bold;
  color: #1e3a5f;
  display: block;
}

.asset-card.withdrawable .asset-value {
  color: #059669;
}

.asset-card.frozen .asset-value {
  color: #d97706;
}

.today-stats {
  display: flex;
  gap: 12px;
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 16px;
}

.stat-item {
  flex: 1;
  text-align: center;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #1e293b;
  display: block;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  color: #999;
}

.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}

.action-item {
  width: calc(50% - 6px);
  background: #fff;
  border-radius: 12px;
  padding: 20px 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.action-icon {
  font-size: 28px;
}

.action-text {
  font-size: 14px;
  color: #333;
  font-weight: 600;
}

.announcements {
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

.announcement-item {
  padding: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.announcement-title {
  font-size: 14px;
  font-weight: 600;
  color: #333;
  display: block;
  margin-bottom: 4px;
}

.announcement-content {
  font-size: 12px;
  color: #666;
  display: block;
}

.empty-state {
  text-align: center;
  padding: 24px;
  color: #999;
  font-size: 14px;
}
</style>
