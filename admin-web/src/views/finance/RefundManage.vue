<template>
  <div class="refund-manage">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>退款管理</span>
          <el-button @click="loadRefunds" :loading="isLoading">刷新</el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-input v-model="filters.order_no" placeholder="订单号" clearable style="width: 180px" @clear="loadRefunds" @keyup.enter="loadRefunds" />
        <el-select v-model="filters.status" placeholder="退款状态" clearable style="width: 140px" @change="loadRefunds">
          <el-option label="待审核" value="pending" />
          <el-option label="审核通过" value="approved" />
          <el-option label="已驳回" value="rejected" />
          <el-option label="退款中" value="processing" />
          <el-option label="已退款" value="completed" />
        </el-select>
        <el-select v-model="filters.amount_range" placeholder="金额区间" clearable style="width: 160px" @change="loadRefunds">
          <el-option label="≤1000元" value="0-1000" />
          <el-option label="1000-5000元" value="1000-5000" />
          <el-option label=">5000元" value="5000-999999" />
        </el-select>
        <el-button type="primary" @click="loadRefunds">搜索</el-button>
      </div>

      <el-table :data="refunds" v-loading="isLoading" stripe>
        <el-table-column prop="refund_no" label="退款单号" width="200" />
        <el-table-column prop="order_no" label="关联订单" width="180" />
        <el-table-column label="应退金额" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.refund_amount / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="已发生费用" width="120" align="right">
          <template #default="{ row }">
            <span class="fee">¥{{ ((row.incurred_fee || 0) / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="实际退款" width="120" align="right">
          <template #default="{ row }">
            <span class="amount">¥{{ (row.actual_refund / 100).toFixed(2) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="refund_reason" label="退款原因" min-width="150" show-overflow-tooltip />
        <el-table-column label="审批级别" width="100">
          <template #default="{ row }">
            <el-tag :type="levelTagType(row.approval_level)">{{ levelLabel(row.approval_level) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewDetail(row)">详情</el-button>
            <template v-if="row.status === 'pending'">
              <el-button size="small" type="success" @click="handleApprove(row)">通过</el-button>
              <el-button size="small" type="danger" @click="showRejectDialog(row)">驳回</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadRefunds" @size-change="loadRefunds" />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetail" title="退款详情" width="700px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="退款单号">{{ detail.refund_no }}</el-descriptions-item>
          <el-descriptions-item label="关联订单">{{ detail.order_no }}</el-descriptions-item>
          <el-descriptions-item label="应退金额"><span class="amount">¥{{ (detail.refund_amount / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="已发生费用">¥{{ ((detail.incurred_fee || 0) / 100).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="实际退款"><span class="amount">¥{{ (detail.actual_refund / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="退款渠道">{{ channelLabel(detail.refund_channel) }}</el-descriptions-item>
          <el-descriptions-item label="退款原因" :span="2">{{ detail.refund_reason }}</el-descriptions-item>
          <el-descriptions-item label="审批级别"><el-tag :type="levelTagType(detail.approval_level)">{{ levelLabel(detail.approval_level) }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="当前状态"><el-tag :type="statusTagType(detail.status)">{{ statusLabel(detail.status) }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="退改规则匹配" :span="2">{{ detail.cancellation_rule_match || '按退改阶梯费率计算' }}</el-descriptions-item>
        </el-descriptions>
      </template>
      <template #footer>
        <el-button @click="showDetail = false">关闭</el-button>
        <template v-if="detail?.status === 'pending'">
          <el-button type="success" @click="handleApprove(detail)">通过</el-button>
          <el-button type="danger" @click="showRejectDialog(detail)">驳回</el-button>
        </template>
      </template>
    </el-dialog>

    <!-- Reject Dialog -->
    <el-dialog v-model="showReject" title="驳回退款" width="500px">
      <el-form label-width="80px">
        <el-form-item label="驳回原因" required>
          <el-input v-model="rejectReason" type="textarea" :rows="4" maxlength="500" show-word-limit placeholder="请输入驳回原因" />
        </el-form-item>
        <el-alert v-if="rejectTarget?.approval_level === 'senior'" type="warning" show-icon :closable="false">
          <template #title>该退款金额超过5000元，需总监审批</template>
        </el-alert>
      </el-form>
      <template #footer>
        <el-button @click="showReject = false">取消</el-button>
        <el-button type="danger" :loading="rejecting" @click="confirmReject">确认驳回</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api/request'
import dayjs from 'dayjs'

const isLoading = ref(false)
const refunds = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ order_no: '', status: '', amount_range: '' })
const showDetail = ref(false)
const detail = ref<any>(null)
const showReject = ref(false)
const rejectTarget = ref<any>(null)
const rejectReason = ref('')
const rejecting = ref(false)

function levelLabel(l: string): string {
  const map: Record<string, string> = { operator: '运营审批', finance_lead: '财务主管', director: '总监审批' }
  return map[l] || l || '运营审批'
}
function levelTagType(l: string): string {
  const map: Record<string, string> = { operator: 'info', finance_lead: 'warning', director: 'danger' }
  return map[l] || 'info'
}
function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待审核', approved: '审核通过', rejected: '已驳回', processing: '退款中', completed: '已退款' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', approved: 'success', rejected: 'danger', processing: 'primary', completed: 'success' }
  return map[s] || 'info'
}
function channelLabel(ch: string): string {
  const map: Record<string, string> = { alipay: '支付宝', wechat: '微信支付', unionpay: '银联' }
  return map[ch] || ch
}
function formatTime(t: string | null): string {
  return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '--'
}

function viewDetail(row: any) {
  detail.value = row
  showDetail.value = true
}

function showRejectDialog(row: any) {
  rejectTarget.value = row
  rejectReason.value = ''
  showReject.value = true
}

async function handleApprove(row: any) {
  const amount = (row.actual_refund / 100).toFixed(2)
  try {
    await ElMessageBox.confirm(`确认通过退款 ¥${amount}？`, '审核确认', { type: 'warning' })
    await adminApi.put(`/admin/finance/refunds/${row.id}/approve`)
    ElMessage.success('审核通过')
    showDetail.value = false
    loadRefunds()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function confirmReject() {
  if (!rejectReason.value.trim()) {
    ElMessage.warning('请输入驳回原因')
    return
  }
  rejecting.value = true
  try {
    await adminApi.put(`/admin/finance/refunds/${rejectTarget.value.id}/reject`, { reason: rejectReason.value })
    ElMessage.success('已驳回')
    showReject.value = false
    showDetail.value = false
    loadRefunds()
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    rejecting.value = false
  }
}

async function loadRefunds() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.order_no) params.order_no = filters.order_no
    if (filters.status) params.status = filters.status
    if (filters.amount_range) params.amount_range = filters.amount_range
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/finance/refunds', { params })
    refunds.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load refunds:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadRefunds)
</script>

<style scoped>
.refund-manage { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
.fee { color: #909399; }
</style>
