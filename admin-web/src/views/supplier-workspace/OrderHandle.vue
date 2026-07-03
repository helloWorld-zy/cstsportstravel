<template>
  <div class="order-handle">
    <div class="page-header">
      <h2>订单处理</h2>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-select v-model="filters.status" placeholder="订单状态" clearable @change="loadOrders">
        <el-option label="全部" value="" />
        <el-option label="待确认" value="pending_confirm" />
        <el-option label="已确认" value="confirmed" />
        <el-option label="已取消" value="cancelled" />
        <el-option label="退款中" value="refunding" />
        <el-option label="已完成" value="completed" />
      </el-select>
      <el-date-picker
        v-model="filters.dateRange"
        type="daterange"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        @change="loadOrders"
      />
      <el-input
        v-model="filters.keyword"
        placeholder="订单号/产品名称"
        clearable
        @keyup.enter="loadOrders"
        style="width: 240px"
      />
      <el-button type="primary" @click="loadOrders">搜索</el-button>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="state-container">
      <el-skeleton :rows="6" animated />
    </div>

    <!-- Empty -->
    <div v-else-if="orders.length === 0" class="state-container">
      <el-empty description="暂无订单" />
    </div>

    <!-- Order table -->
    <el-table v-else :data="orders" stripe>
      <el-table-column prop="order_no" label="订单编号" width="200" />
      <el-table-column prop="product_name" label="产品名称" min-width="200" />
      <el-table-column prop="customer_name" label="客户姓名" width="100" />
      <el-table-column prop="travel_date" label="出行日期" width="120">
        <template #default="{ row }">{{ row.travel_date || '-' }}</template>
      </el-table-column>
      <el-table-column prop="quantity" label="人数" width="80" align="center" />
      <el-table-column prop="total_amount" label="订单金额" width="120" align="right">
        <template #default="{ row }">
          <span class="price">¥{{ row.total_amount?.toFixed(2) }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="120">
        <template #default="{ row }">
          <el-tag :type="orderStatusType(row.status)" size="small">
            {{ orderStatusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="下单时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="viewDetail(row)">详情</el-button>
          <el-button
            v-if="row.status === 'pending_confirm'"
            size="small"
            type="success"
            @click="handleConfirm(row)"
          >
            确认
          </el-button>
          <el-button
            v-if="row.status === 'pending_confirm'"
            size="small"
            type="danger"
            @click="handleReject(row)"
          >
            拒绝
          </el-button>
          <el-button
            v-if="row.status === 'refunding'"
            size="small"
            type="warning"
            @click="handleRefund(row)"
          >
            处理退改
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <el-pagination
      v-if="pagination.total > 0"
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.pageSize"
      :total="pagination.total"
      layout="total, prev, pager, next"
      @current-change="loadOrders"
      class="pagination"
    />

    <!-- Order detail drawer -->
    <el-drawer v-model="detailVisible" title="订单详情" size="600px">
      <div v-if="currentOrder" class="order-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="订单编号">{{ currentOrder.order_no }}</el-descriptions-item>
          <el-descriptions-item label="产品名称">{{ currentOrder.product_name }}</el-descriptions-item>
          <el-descriptions-item label="客户姓名">{{ currentOrder.customer_name }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ currentOrder.customer_phone }}</el-descriptions-item>
          <el-descriptions-item label="出行日期">{{ currentOrder.travel_date }}</el-descriptions-item>
          <el-descriptions-item label="人数">{{ currentOrder.quantity }}人</el-descriptions-item>
          <el-descriptions-item label="订单金额">
            <span class="price">¥{{ currentOrder.total_amount?.toFixed(2) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="订单状态">
            <el-tag :type="orderStatusType(currentOrder.status)">
              {{ orderStatusLabel(currentOrder.status) }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>
      </div>
    </el-drawer>

    <!-- Reject dialog -->
    <el-dialog v-model="rejectDialogVisible" title="拒绝订单" width="480px">
      <el-form label-width="80px">
        <el-form-item label="拒绝原因">
          <el-input v-model="rejectReason" type="textarea" :rows="3" placeholder="请填写拒绝原因" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rejectDialogVisible = false">取消</el-button>
        <el-button type="danger" :loading="actionLoading" @click="confirmReject">确认拒绝</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { supplierApi } from '@/api/supplier/request'

interface Order {
  id: number
  order_no: string
  product_name: string
  customer_name: string
  customer_phone: string
  travel_date: string
  quantity: number
  total_amount: number
  status: string
  created_at: string
}

const loading = ref(false)
const actionLoading = ref(false)
const orders = ref<Order[]>([])
const detailVisible = ref(false)
const rejectDialogVisible = ref(false)
const currentOrder = ref<Order | null>(null)
const rejectReason = ref('')

const filters = reactive({
  status: '',
  keyword: '',
  dateRange: null as [Date, Date] | null,
})

const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

/**
 * Load orders — backend filters by supplier_id via RLS.
 */
const loadOrders = async () => {
  loading.value = true
  try {
    const params: any = {
      status: filters.status || undefined,
      keyword: filters.keyword || undefined,
      page: pagination.page,
      pageSize: pagination.pageSize,
    }
    if (filters.dateRange) {
      params.startDate = filters.dateRange[0].toISOString().split('T')[0]
      params.endDate = filters.dateRange[1].toISOString().split('T')[0]
    }
    const res = await supplierApi.get<{ items: Order[]; total: number }>('/orders', { params })
    orders.value = res.items || []
    pagination.total = res.total || 0
  } catch (err: any) {
    ElMessage.error(err.message || '加载订单失败')
  } finally {
    loading.value = false
  }
}

const viewDetail = (row: Order) => {
  currentOrder.value = row
  detailVisible.value = true
}

const handleConfirm = async (row: Order) => {
  await ElMessageBox.confirm(`确认接单「${row.order_no}」？`, '确认订单')
  try {
    await supplierApi.post(`/orders/${row.id}/confirm`, { action: 'confirm' })
    ElMessage.success('订单已确认')
    loadOrders()
  } catch (err: any) {
    ElMessage.error(err.message || '确认失败')
  }
}

let rejectTarget: Order | null = null
const handleReject = (row: Order) => {
  rejectTarget = row
  rejectReason.value = ''
  rejectDialogVisible.value = true
}

const confirmReject = async () => {
  if (!rejectTarget) return
  actionLoading.value = true
  try {
    await supplierApi.post(`/orders/${rejectTarget.id}/confirm`, {
      action: 'reject',
      reason: rejectReason.value,
    })
    ElMessage.success('订单已拒绝')
    rejectDialogVisible.value = false
    loadOrders()
  } catch (err: any) {
    ElMessage.error(err.message || '拒绝失败')
  } finally {
    actionLoading.value = false
  }
}

const handleRefund = async (_row: Order) => {
  // Navigate to refund handling or open dialog
  ElMessage.info('退改处理功能开发中')
}

const orderStatusType = (status: string) => {
  const map: Record<string, string> = {
    pending_confirm: 'warning', confirmed: 'success', cancelled: 'info',
    refunding: 'danger', completed: '',
  }
  return map[status] || 'info'
}

const orderStatusLabel = (status: string) => {
  const map: Record<string, string> = {
    pending_confirm: '待确认', confirmed: '已确认', cancelled: '已取消',
    refunding: '退款中', completed: '已完成',
  }
  return map[status] || status
}

const formatTime = (s: string) => s ? new Date(s).toLocaleString() : '-'

onMounted(loadOrders)
</script>

<style scoped>
.order-handle { padding: 0; }
.page-header { margin-bottom: 20px; }
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.state-container { min-height: 300px; display: flex; align-items: center; justify-content: center; }
.price { color: #ef4444; font-weight: 600; }
.pagination { margin-top: 16px; justify-content: flex-end; }
.order-detail { padding: 8px; }
</style>
