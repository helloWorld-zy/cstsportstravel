<template>
  <view class="distributor-team">
    <!-- Team summary -->
    <view class="summary-cards">
      <view class="summary-card">
        <text class="summary-label">团队人数</text>
        <text class="summary-value">{{ summary.totalMembers }}</text>
      </view>
      <view class="summary-card">
        <text class="summary-label">今日订单</text>
        <text class="summary-value">{{ summary.todayOrders }}</text>
      </view>
      <view class="summary-card">
        <text class="summary-label">本月成交</text>
        <text class="summary-value">¥{{ formatMoney(summary.monthlyAmount) }}</text>
      </view>
      <view class="summary-card">
        <text class="summary-label">二级佣金</text>
        <text class="summary-value">¥{{ formatMoney(summary.totalSecondaryCommission) }}</text>
      </view>
    </view>

    <!-- Invite section -->
    <view class="invite-section">
      <view class="section-title">邀请新成员</view>
      <view class="invite-row">
        <view class="invite-item">
          <text class="invite-label">邀请码</text>
          <view class="invite-value-row">
            <text class="invite-value">{{ inviteInfo.inviteCode }}</text>
            <view class="copy-btn" @tap="copyText(inviteInfo.inviteCode)">
              <text>复制</text>
            </view>
          </view>
        </view>
      </view>
      <view class="invite-stats">
        <text>点击 {{ inviteInfo.clickCount }} 次 · 转化 {{ inviteInfo.conversionCount }} 人</text>
      </view>
    </view>

    <!-- Team members -->
    <view class="member-list">
      <view class="section-title">团队成员</view>
      <view
        v-for="member in members"
        :key="member.nickname"
        class="member-card"
      >
        <view class="member-main">
          <text class="member-name">{{ member.nickname }}</text>
          <text class="member-time">{{ formatDate(member.registeredAt) }}</text>
        </view>
        <view class="member-stats">
          <text class="member-stat">{{ member.last30DaysOrders }} 单</text>
          <text class="member-amount">¥{{ formatMoney(member.last30DaysAmount) }}</text>
          <text class="member-commission">贡献 ¥{{ formatMoney(member.contributedCommission) }}</text>
        </view>
      </view>

      <view v-if="!members.length" class="empty-state">
        <text>暂无团队成员</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const members = ref<any[]>([])
const summary = ref({
  totalMembers: 0,
  todayOrders: 0,
  monthlyAmount: 0,
  totalSecondaryCommission: 0,
})
const inviteInfo = ref({
  inviteLink: '',
  inviteCode: '',
  clickCount: 0,
  conversionCount: 0,
})

function formatMoney(amount: number): string {
  return (amount || 0).toFixed(2)
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function copyText(text: string) {
  uni.setClipboardData({
    data: text,
    success: () => {
      uni.showToast({ title: '已复制', icon: 'success' })
    },
  })
}

onMounted(async () => {
  const token = uni.getStorageSync('distributor_token')

  try {
    const res = await uni.request({
      url: '/api/v2/distributor/team',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      members.value = res.data.data.members || []
      if (res.data.data.teamSummary) {
        summary.value = res.data.data.teamSummary
      }
    }
  } catch (err) {
    console.error('Failed to load team:', err)
  }

  try {
    const res = await uni.request({
      url: '/api/v2/distributor/team/invite',
      method: 'GET',
      header: { Authorization: `Bearer ${token}` },
    })
    if (res.data?.code === 200) {
      inviteInfo.value = res.data.data
    }
  } catch (err) {
    console.error('Failed to load invite info:', err)
  }
})
</script>

<style scoped>
.distributor-team {
  padding: 16px;
  background: #f5f5f5;
  min-height: 100vh;
}

.summary-cards {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}

.summary-card {
  width: calc(50% - 6px);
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
  font-size: 20px;
  font-weight: bold;
  color: #1e293b;
  display: block;
}

.invite-section {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 16px;
}

.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #1e293b;
  margin-bottom: 12px;
  display: block;
}

.invite-item {
  margin-bottom: 8px;
}

.invite-label {
  font-size: 12px;
  color: #999;
  display: block;
  margin-bottom: 4px;
}

.invite-value-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.invite-value {
  flex: 1;
  font-size: 14px;
  color: #333;
  font-family: monospace;
}

.copy-btn {
  padding: 4px 12px;
  background: #eff6ff;
  border-radius: 4px;
  font-size: 12px;
  color: #3b82f6;
}

.invite-stats {
  font-size: 12px;
  color: #999;
}

.member-list {
  background: #fff;
  border-radius: 12px;
  padding: 16px;
}

.member-card {
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.member-main {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
}

.member-name {
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.member-time {
  font-size: 12px;
  color: #999;
}

.member-stats {
  display: flex;
  gap: 12px;
}

.member-stat {
  font-size: 12px;
  color: #666;
}

.member-amount {
  font-size: 12px;
  color: #333;
  font-weight: 600;
}

.member-commission {
  font-size: 12px;
  color: #059669;
  font-weight: 600;
}

.empty-state {
  text-align: center;
  padding: 24px;
  color: #999;
  font-size: 14px;
}
</style>
