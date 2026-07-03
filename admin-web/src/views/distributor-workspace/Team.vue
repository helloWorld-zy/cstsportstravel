<template>
  <div class="distributor-team">
    <!-- Team summary cards -->
    <div class="summary-cards">
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">团队总人数</div>
        <div class="summary-value">{{ summary.totalMembers }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">今日团队订单</div>
        <div class="summary-value">{{ summary.todayOrders }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">本月成交额</div>
        <div class="summary-value">¥{{ formatMoney(summary.monthlyAmount) }}</div>
      </el-card>
      <el-card shadow="hover" class="summary-card">
        <div class="summary-label">累计二级佣金</div>
        <div class="summary-value">¥{{ formatMoney(summary.totalSecondaryCommission) }}</div>
      </el-card>
    </div>

    <!-- Invite section -->
    <el-card shadow="hover" class="invite-card">
      <template #header>
        <div class="card-header">
          <span class="card-title">邀请新成员</span>
          <el-tag type="success" size="small">一级分销商专属</el-tag>
        </div>
      </template>
      <div class="invite-content">
        <div class="invite-row">
          <div class="invite-item">
            <span class="invite-label">邀请链接</span>
            <div class="invite-value-row">
              <el-input :model-value="inviteInfo.inviteLink" readonly class="invite-input" />
              <el-button @click="copyText(inviteInfo.inviteLink)">复制</el-button>
            </div>
          </div>
          <div class="invite-item">
            <span class="invite-label">邀请码</span>
            <div class="invite-value-row">
              <el-input :model-value="inviteInfo.inviteCode" readonly class="invite-input" />
              <el-button @click="copyText(inviteInfo.inviteCode)">复制</el-button>
            </div>
          </div>
        </div>
        <div class="invite-stats">
          <span>链接点击: {{ inviteInfo.clickCount }} 次</span>
          <span>成功转化: {{ inviteInfo.conversionCount }} 人</span>
        </div>
      </div>
    </el-card>

    <!-- Team members table -->
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span class="card-title">团队成员</span>
          <el-input
            v-model="searchKeyword"
            placeholder="搜索昵称"
            prefix-icon="Search"
            clearable
            style="width: 200px"
          />
        </div>
      </template>

      <el-table :data="filteredMembers" stripe class="member-table">
        <el-table-column prop="nickname" label="昵称" min-width="120" />
        <el-table-column prop="registeredAt" label="注册时间" width="120">
          <template #default="{ row }">
            {{ formatDate(row.registeredAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="last30DaysOrders" label="近30天订单" width="120" align="center" />
        <el-table-column prop="last30DaysAmount" label="近30天成交额" width="140" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.last30DaysAmount) }}
          </template>
        </el-table-column>
        <el-table-column prop="contributedCommission" label="贡献二级佣金" width="140" align="right">
          <template #default="{ row }">
            <span class="commission-val">¥{{ formatMoney(row.contributedCommission) }}</span>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination" v-if="total > pageSize">
        <el-pagination
          v-model:current-page="currentPage"
          :page-size="pageSize"
          :total="total"
          layout="prev, pager, next"
          @current-change="loadTeam"
        />
      </div>
    </el-card>

    <!-- Leaderboard (L1 only) -->
    <el-card shadow="hover">
      <template #header>
        <span class="card-title">团队排行榜（近30天成交额 TOP10）</span>
      </template>
      <el-table :data="leaderboard" stripe>
        <el-table-column label="排名" width="80" align="center">
          <template #default="{ $index }">
            <el-tag :type="rankTag($index)" effect="dark" size="small">
              {{ $index + 1 }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="nickname" label="昵称" min-width="120" />
        <el-table-column prop="last30DaysOrders" label="订单数" width="100" align="center" />
        <el-table-column prop="last30DaysAmount" label="成交额" width="140" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.last30DaysAmount) }}
          </template>
        </el-table-column>
        <el-table-column prop="contributedCommission" label="贡献佣金" width="140" align="right">
          <template #default="{ row }">
            ¥{{ formatMoney(row.contributedCommission) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { distributorApi } from '@/api/distributor/request'

interface TeamMember {
  nickname: string
  registeredAt: string
  last30DaysOrders: number
  last30DaysAmount: number
  contributedCommission: number
}

interface TeamSummary {
  totalMembers: number
  todayOrders: number
  monthlyAmount: number
  totalSecondaryCommission: number
}

interface InviteData {
  inviteLink: string
  inviteCode: string
  clickCount: number
  conversionCount: number
}

const members = ref<TeamMember[]>([])
const leaderboard = ref<TeamMember[]>([])
const searchKeyword = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)

const summary = ref<TeamSummary>({
  totalMembers: 0,
  todayOrders: 0,
  monthlyAmount: 0,
  totalSecondaryCommission: 0,
})

const inviteInfo = ref<InviteData>({
  inviteLink: '',
  inviteCode: '',
  clickCount: 0,
  conversionCount: 0,
})

const filteredMembers = computed(() => {
  if (!searchKeyword.value) return members.value
  const kw = searchKeyword.value.toLowerCase()
  return members.value.filter(m => m.nickname.toLowerCase().includes(kw))
})

function formatMoney(amount: number): string {
  return (amount || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function formatDate(dateStr: string): string {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

function rankTag(index: number): string {
  if (index === 0) return 'danger'
  if (index === 1) return 'warning'
  if (index === 2) return 'success'
  return 'info'
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch {
    const textarea = document.createElement('textarea')
    textarea.value = text
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
    ElMessage.success('已复制到剪贴板')
  }
}

async function loadTeam() {
  try {
    const res = await distributorApi.get<any>('/team', {
      params: { page: currentPage.value, pageSize: pageSize.value },
    })
    members.value = res.members || []
    total.value = res.members?.length || 0

    if (res.teamSummary) {
      summary.value = res.teamSummary
    }
  } catch (err) {
    console.error('Failed to load team:', err)
  }
}

async function loadInviteInfo() {
  try {
    const res = await distributorApi.get<InviteData>('/team/invite')
    inviteInfo.value = res
  } catch (err) {
    console.error('Failed to load invite info:', err)
  }
}

async function loadLeaderboard() {
  try {
    // Leaderboard is derived from team members sorted by amount
    const res = await distributorApi.get<any>('/team', {
      params: { page: 1, pageSize: 10, sort: 'amount_desc' },
    })
    leaderboard.value = (res.members || []).slice(0, 10)
  } catch (err) {
    console.error('Failed to load leaderboard:', err)
  }
}

onMounted(() => {
  loadTeam()
  loadInviteInfo()
  loadLeaderboard()
})
</script>

<style scoped>
.distributor-team {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.summary-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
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

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
}

.invite-content {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.invite-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.invite-label {
  font-size: 13px;
  color: #64748b;
  margin-bottom: 8px;
  display: block;
}

.invite-value-row {
  display: flex;
  gap: 8px;
}

.invite-input {
  flex: 1;
}

.invite-stats {
  display: flex;
  gap: 24px;
  font-size: 13px;
  color: #64748b;
}

.member-table {
  width: 100%;
}

.commission-val {
  color: #059669;
  font-weight: 600;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 16px;
}

@media (max-width: 768px) {
  .summary-cards {
    grid-template-columns: repeat(2, 1fr);
  }

  .invite-row {
    grid-template-columns: 1fr;
  }
}
</style>
