<template>
  <div class="team-page">
    <!-- Team summary -->
    <div class="summary-cards">
      <div class="summary-card">
        <div class="summary-value">{{ summary.totalMembers }}</div>
        <div class="summary-label">团队人数</div>
      </div>
      <div class="summary-card">
        <div class="summary-value">{{ summary.todayOrders }}</div>
        <div class="summary-label">今日订单</div>
      </div>
      <div class="summary-card">
        <div class="summary-value">¥{{ formatMoney(summary.monthlyAmount) }}</div>
        <div class="summary-label">本月成交</div>
      </div>
      <div class="summary-card">
        <div class="summary-value">¥{{ formatMoney(summary.totalSecondaryCommission) }}</div>
        <div class="summary-label">累计二级佣金</div>
      </div>
    </div>

    <!-- Invite section -->
    <div class="invite-section">
      <h3 class="section-title">邀请新成员</h3>
      <div class="invite-row">
        <div class="invite-item">
          <div class="invite-label">邀请码</div>
          <div class="invite-value-row">
            <span class="invite-value">{{ inviteInfo.inviteCode }}</span>
            <button class="copy-btn" @click="copyText(inviteInfo.inviteCode)">复制</button>
          </div>
        </div>
        <div class="invite-item">
          <div class="invite-label">邀请链接</div>
          <div class="invite-value-row">
            <span class="invite-value link">{{ inviteInfo.inviteLink }}</span>
            <button class="copy-btn" @click="copyText(inviteInfo.inviteLink)">复制</button>
          </div>
        </div>
      </div>
      <div class="invite-stats">
        点击 {{ inviteInfo.clickCount }} 次 · 转化 {{ inviteInfo.conversionCount }} 人
      </div>
    </div>

    <!-- Team members -->
    <div class="member-section">
      <h3 class="section-title">团队成员</h3>
      <div class="member-table" v-if="members.length">
        <div class="table-header">
          <span class="col-name">昵称</span>
          <span class="col-time">注册时间</span>
          <span class="col-orders">近30天订单</span>
          <span class="col-amount">成交金额</span>
          <span class="col-commission">贡献二级佣金</span>
        </div>
        <div v-for="member in members" :key="member.nickname" class="table-row">
          <span class="col-name">{{ member.nickname }}</span>
          <span class="col-time">{{ formatDate(member.registeredAt) }}</span>
          <span class="col-orders">{{ member.last30DaysOrders }} 单</span>
          <span class="col-amount">¥{{ formatMoney(member.last30DaysAmount) }}</span>
          <span class="col-commission">¥{{ formatMoney(member.contributedCommission) }}</span>
        </div>
      </div>
      <div v-else class="empty-state">暂无团队成员</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

definePageMeta({ layout: 'distributor' })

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
  navigator.clipboard.writeText(text).then(() => {
    alert('已复制到剪贴板')
  })
}

onMounted(async () => {
  try {
    const data = await $fetch<any>('/api/v2/distributor/team')
    members.value = data.members || []
    if (data.teamSummary) summary.value = data.teamSummary
  } catch (err) {
    console.error('Failed to load team:', err)
  }

  try {
    const data = await $fetch<any>('/api/v2/distributor/team/invite')
    inviteInfo.value = data
  } catch (err) {
    console.error('Failed to load invite info:', err)
  }
})
</script>

<style scoped>
.team-page { display: flex; flex-direction: column; gap: 20px; }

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

.invite-section {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 16px;
}

.invite-row { display: flex; gap: 24px; margin-bottom: 12px; }

.invite-item { flex: 1; }

.invite-label { font-size: 13px; color: #94a3b8; margin-bottom: 6px; }

.invite-value-row { display: flex; align-items: center; gap: 8px; }

.invite-value {
  flex: 1;
  font-size: 14px;
  color: #334155;
  font-family: monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.invite-value.link { font-family: inherit; color: #3b82f6; }

.copy-btn {
  padding: 6px 16px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  border-radius: 6px;
  font-size: 13px;
  color: #3b82f6;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s;
}

.copy-btn:hover { background: #dbeafe; }

.invite-stats { font-size: 13px; color: #94a3b8; }

.member-section {
  background: #fff;
  border-radius: 12px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.member-table { border: 1px solid #e2e8f0; border-radius: 8px; overflow: hidden; }

.table-header {
  display: flex;
  padding: 12px 16px;
  background: #f8fafc;
  font-size: 13px;
  font-weight: 600;
  color: #64748b;
  border-bottom: 1px solid #e2e8f0;
}

.table-row {
  display: flex;
  padding: 14px 16px;
  font-size: 14px;
  color: #334155;
  border-bottom: 1px solid #f1f5f9;
  transition: background 0.2s;
}

.table-row:last-child { border-bottom: none; }
.table-row:hover { background: #f8fafc; }

.col-name { flex: 2; font-weight: 600; }
.col-time { flex: 2; color: #64748b; }
.col-orders { flex: 1; text-align: center; }
.col-amount { flex: 2; text-align: right; font-weight: 600; }
.col-commission { flex: 2; text-align: right; color: #059669; font-weight: 700; }

.empty-state { text-align: center; padding: 60px; color: #94a3b8; font-size: 15px; }
</style>
