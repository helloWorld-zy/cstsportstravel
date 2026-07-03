<template>
  <div class="payment-flow">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>支付流水</span>
          <el-button @click="loadFlows" :loading="isLoading">刷新</el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-input v-model="filters.order_no" placeholder="订单号" clearable style="width: 180px" @clear="loadFlows" @keyup.enter="loadFlows" />
        <el-select v-model="filters.channel" placeholder="支付渠道" clearable style="width: 140px" @change="loadFlows">
          <el-option label="支付宝" value="alipay" />
          <el-option label="微信支付" value="wechat" />
          <el-option label="银联" value="unionpay" />
        </el-select>
        <el-select v-model="filters.status" placeholder="支付状态" clearable style="width: 140px" @change="loadFlows">
          <el-option label="待支付" value="pending" />
          <el-option label="已支付" value="paid" />
          <el-option label="已退款" value="refunded" />
          <el-option label="已关闭" value="closed" />
        </el-select>
        <el-date-picker v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" style="width: 260px" @change="loadFlows" />
        <el-button type="primary" @click="loadFlows">搜索</el-button>
      </div>

      <el-table :data="flows" v-loading="isLoading" stripe>
        <el-table-column prop="payment_no" label="支付单号" width="200" />
        <el-table-column prop="order_no" label="关联订单" width="180" />
        <el-table-column prop="channel" label="支付渠道" width="100">
          <template #default="{ row }">
            <el-tag :type="channelTagType(row.channel)">{{ channelLabel(row.channel) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="支付金额" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.amount / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="手续费" width="100" align="right">
          <template #default="{ row }">
            <span class="fee">¥{{ ((row.fee || 0) / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="channel_trade_no" label="渠道交易号" width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="paid_at" label="支付时间" width="180">
          <template #default="{ row }">{{ formatTime(row.paid_at) }}</template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadFlows" @size-change="loadFlows" />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { adminApi } from '@/api/request'
import dayjs from 'dayjs'

const isLoading = ref(false)
const flows = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const dateRange = ref<[string, string] | null>(null)
const filters = reactive({ order_no: '', channel: '', status: '' })

function channelLabel(ch: string): string {
  const map: Record<string, string> = { alipay: '支付宝', wechat: '微信支付', unionpay: '银联' }
  return map[ch] || ch
}
function channelTagType(ch: string): string {
  const map: Record<string, string> = { alipay: 'primary', wechat: 'success', unionpay: 'warning' }
  return map[ch] || 'info'
}
function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待支付', paid: '已支付', refunded: '已退款', closed: '已关闭' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', paid: 'success', refunded: 'info', closed: 'danger' }
  return map[s] || 'info'
}
function formatTime(t: string | null): string {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '--'
}

async function loadFlows() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.order_no) params.order_no = filters.order_no
    if (filters.channel) params.channel = filters.channel
    if (filters.status) params.status = filters.status
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/finance/payment-flows', { params })
    flows.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load payment flows:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadFlows)
</script>

<style scoped>
.payment-flow { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
.fee { color: #909399; }
</style>
