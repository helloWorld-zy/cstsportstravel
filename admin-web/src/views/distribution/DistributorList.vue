<template>
  <div class="distributor-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>分销商管理</span>
        </div>
      </template>

      <div class="filter-bar">
        <el-select v-model="filters.type" placeholder="分销商类型" clearable style="width: 140px" @change="loadDistributors">
          <el-option label="个人" value="personal" />
          <el-option label="企业" value="enterprise" />
        </el-select>
        <el-select v-model="filters.grade" placeholder="等级" clearable style="width: 120px" @change="loadDistributors">
          <el-option label="普通" value="normal" />
          <el-option label="高级" value="senior" />
        </el-select>
        <el-select v-model="filters.status" placeholder="状态" clearable style="width: 120px" @change="loadDistributors">
          <el-option label="正常" value="active" />
          <el-option label="冻结" value="frozen" />
          <el-option label="注销" value="cancelled" />
          <el-option label="待激活" value="pending" />
        </el-select>
        <el-input v-model="filters.keyword" placeholder="昵称/手机号/分销编码" clearable style="width: 220px" @clear="loadDistributors" @keyup.enter="loadDistributors" />
        <el-button type="primary" @click="loadDistributors">搜索</el-button>
      </div>

      <el-table :data="distributors" v-loading="isLoading" stripe>
        <el-table-column prop="distributor_no" label="分销编码" width="120" />
        <el-table-column prop="nickname" label="昵称" width="120" />
        <el-table-column prop="type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.type === 'enterprise' ? 'primary' : 'info'">{{ row.type === 'enterprise' ? '企业' : '个人' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="phone" label="手机号" width="130" />
        <el-table-column prop="grade" label="等级" width="80">
          <template #default="{ row }">
            <el-tag :type="row.grade === 'senior' ? 'warning' : 'info'">{{ row.grade === 'senior' ? '高级' : '普通' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="累计佣金" width="120" align="right">
          <template #default="{ row }"><span class="amount">¥{{ ((row.total_commission || 0) / 100).toFixed(2) }}</span></template>
        </el-table-column>
        <el-table-column prop="order_count" label="推广订单" width="100" align="right" />
        <el-table-column prop="created_at" label="注册时间" width="120">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewDetail(row)">详情</el-button>
            <el-button v-if="row.status === 'active'" size="small" type="warning" @click="freezeDistributor(row)">冻结</el-button>
            <el-button v-if="row.status === 'frozen'" size="small" type="success" @click="unfreezeDistributor(row)">解冻</el-button>
            <el-button v-if="row.status !== 'cancelled'" size="small" type="danger" @click="cancelDistributor(row)">注销</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadDistributors" @size-change="loadDistributors" />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetailDialog" title="分销商详情" width="800px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="分销编码">{{ detail.distributor_no }}</el-descriptions-item>
          <el-descriptions-item label="昵称">{{ detail.nickname }}</el-descriptions-item>
          <el-descriptions-item label="类型">{{ detail.type === 'enterprise' ? '企业' : '个人' }}</el-descriptions-item>
          <el-descriptions-item label="等级"><el-tag :type="detail.grade === 'senior' ? 'warning' : 'info'">{{ detail.grade === 'senior' ? '高级' : '普通' }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="手机号">{{ detail.phone }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ detail.email || '--' }}</el-descriptions-item>
          <el-descriptions-item label="状态"><el-tag :type="statusTagType(detail.status)">{{ statusLabel(detail.status) }}</el-tag></el-descriptions-item>
          <el-descriptions-item label="注册时间">{{ formatDate(detail.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="累计佣金"><span class="amount">¥{{ ((detail.total_commission || 0) / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="可提现金额"><span class="amount">¥{{ ((detail.withdrawable || 0) / 100).toFixed(2) }}</span></el-descriptions-item>
          <el-descriptions-item label="推广订单数">{{ detail.order_count || 0 }}</el-descriptions-item>
          <el-descriptions-item label="上级分销商">{{ detail.parent_nickname || '无' }}</el-descriptions-item>
        </el-descriptions>

        <!-- Grade Adjustment -->
        <div style="margin-top: 20px;">
          <h4>等级调整</h4>
          <el-form inline style="margin-top: 12px;">
            <el-form-item label="调整等级">
              <el-select v-model="gradeForm.grade" style="width: 160px;">
                <el-option label="普通" value="normal" />
                <el-option label="高级" value="senior" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="adjustGrade" :loading="adjusting">保存</el-button>
            </el-form-item>
          </el-form>
        </div>
      </template>
      <template #footer>
        <el-button @click="showDetailDialog = false">关闭</el-button>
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
const distributors = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ type: '', grade: '', status: '', keyword: '' })
const showDetailDialog = ref(false)
const detail = ref<any>(null)
const gradeForm = reactive({ grade: '' })
const adjusting = ref(false)

function statusLabel(s: string): string {
  const map: Record<string, string> = { active: '正常', frozen: '冻结', cancelled: '注销', pending: '待激活' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { active: 'success', frozen: 'warning', cancelled: 'danger', pending: 'info' }
  return map[s] || 'info'
}
function formatDate(d: string | null): string {
  return d ? dayjs(d).format('YYYY-MM-DD') : '--'
}

async function viewDetail(row: any) {
  try {
    detail.value = await adminApi.get<any>(`/admin/distributors/${row.id}`)
    gradeForm.grade = detail.value.grade || 'normal'
    showDetailDialog.value = true
  } catch (err: any) {
    ElMessage.error(err.message || '加载失败')
  }
}

async function adjustGrade() {
  adjusting.value = true
  try {
    await adminApi.put(`/admin/distributors/${detail.value.id}/grade`, { grade: gradeForm.grade })
    ElMessage.success('等级已调整')
    showDetailDialog.value = false
    loadDistributors()
  } catch (err: any) {
    ElMessage.error(err.message || '调整失败')
  } finally {
    adjusting.value = false
  }
}

async function freezeDistributor(row: any) {
  try {
    await ElMessageBox.confirm(`确认冻结分销商 ${row.nickname}？冻结后推广链接失效。`, '冻结确认', { type: 'warning' })
    await adminApi.put(`/admin/distributors/${row.id}/freeze`)
    ElMessage.success('已冻结')
    loadDistributors()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function unfreezeDistributor(row: any) {
  try {
    await adminApi.put(`/admin/distributors/${row.id}/unfreeze`)
    ElMessage.success('已解冻')
    loadDistributors()
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  }
}

async function cancelDistributor(row: any) {
  try {
    await ElMessageBox.confirm(`确认注销分销商 ${row.nickname}？已入账佣金可正常提现，未结算佣金将清除。`, '注销确认', { type: 'error' })
    await adminApi.put(`/admin/distributors/${row.id}/cancel`)
    ElMessage.success('已注销')
    loadDistributors()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '操作失败')
  }
}

async function loadDistributors() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.type) params.type = filters.type
    if (filters.grade) params.grade = filters.grade
    if (filters.status) params.status = filters.status
    if (filters.keyword) params.keyword = filters.keyword
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/distributors', { params })
    distributors.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load distributors:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadDistributors)
</script>

<style scoped>
.distributor-list { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.amount { color: #f56c6c; font-weight: 600; }
</style>
