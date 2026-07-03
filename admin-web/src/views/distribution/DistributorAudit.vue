<template>
  <div class="distributor-audit">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>分销商审核</span>
          <el-button @click="loadApplications" :loading="isLoading">刷新</el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-select v-model="filters.type" placeholder="申请类型" clearable style="width: 120px" @change="loadApplications">
          <el-option label="个人" value="personal" />
          <el-option label="企业" value="enterprise" />
        </el-select>
        <el-select v-model="filters.status" placeholder="审核状态" clearable style="width: 120px" @change="loadApplications">
          <el-option label="待审核" value="pending" />
          <el-option label="已通过" value="approved" />
          <el-option label="已拒绝" value="rejected" />
          <el-option label="补充材料" value="supplement" />
        </el-select>
        <el-date-picker v-model="dateRange" type="daterange" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD" @change="loadApplications" />
        <el-button type="primary" @click="loadApplications">搜索</el-button>
      </div>

      <el-table :data="applications" v-loading="isLoading" stripe>
        <el-table-column prop="application_no" label="申请编号" width="180" />
        <el-table-column prop="type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.type === 'enterprise' ? 'primary' : 'info'">{{ row.type === 'enterprise' ? '企业' : '个人' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="name" label="申请人/企业" min-width="150" />
        <el-table-column prop="phone" label="联系电话" width="130" />
        <el-table-column prop="id_card_no" label="身份证/信用代码" width="200" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="120">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewDetail(row)">查看</el-button>
            <template v-if="row.status === 'pending'">
              <el-button size="small" type="success" @click="handleAudit(row, 'approve')">通过</el-button>
              <el-button size="small" type="warning" @click="handleAudit(row, 'supplement')">补充材料</el-button>
              <el-button size="small" type="danger" @click="handleAudit(row, 'reject')">拒绝</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination v-model:current-page="page" v-model:page-size="pageSize" :total="total" :page-sizes="[20, 50, 100]" layout="total, sizes, prev, pager, next" @current-change="loadApplications" @size-change="loadApplications" />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="showDetailDialog" title="申请详情" width="800px">
      <template v-if="detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="申请编号">{{ detail.application_no }}</el-descriptions-item>
          <el-descriptions-item label="申请类型">{{ detail.type === 'enterprise' ? '企业' : '个人' }}</el-descriptions-item>
          <el-descriptions-item label="申请人/企业">{{ detail.name }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ detail.phone }}</el-descriptions-item>
          <el-descriptions-item label="身份证/信用代码">{{ detail.id_card_no || detail.credit_code }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ detail.email || '--' }}</el-descriptions-item>
          <el-descriptions-item label="推广渠道" :span="2">{{ detail.promotion_channel || '--' }}</el-descriptions-item>
          <el-descriptions-item label="银行卡号">{{ detail.bank_card_no || '--' }}</el-descriptions-item>
          <el-descriptions-item label="开户银行">{{ detail.bank_name || '--' }}</el-descriptions-item>
        </el-descriptions>

        <!-- ID Card / Business License Images -->
        <h4 style="margin: 20px 0 12px;">资质文件</h4>
        <div class="image-gallery">
          <div v-for="(img, idx) in detail.qualification_images" :key="idx" class="image-item" @click="previewImage(img)">
            <el-image :src="img" fit="cover" style="width: 120px; height: 120px; border-radius: 8px;" />
          </div>
        </div>
      </template>
      <template #footer>
        <el-button @click="showDetailDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- Audit Reason Dialog -->
    <el-dialog v-model="showAuditDialog" :title="auditDialogTitle" width="500px">
      <el-form label-width="80px">
        <el-form-item label="审核意见" :required="auditAction !== 'approve'">
          <el-input v-model="auditReason" type="textarea" :rows="4" maxlength="500" show-word-limit :placeholder="auditAction === 'supplement' ? '请说明需要补充的材料' : '请输入拒绝原因'" />
        </el-form-item>
        <el-form-item v-if="auditAction === 'supplement'" label="补充期限">
          <el-tag>7天</el-tag>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAuditDialog = false">取消</el-button>
        <el-button type="primary" :loading="auditing" @click="confirmAudit">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { adminApi } from '@/api/request'
import dayjs from 'dayjs'

const isLoading = ref(false)
const applications = ref<any[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const filters = reactive({ type: '', status: '' })
const dateRange = ref<[string, string] | null>(null)
const showDetailDialog = ref(false)
const detail = ref<any>(null)
const showAuditDialog = ref(false)
const auditTarget = ref<any>(null)
const auditAction = ref('')
const auditReason = ref('')
const auditing = ref(false)

const auditDialogTitle = computed(() => {
  const map: Record<string, string> = { approve: '审核通过', reject: '拒绝申请', supplement: '退回补充材料' }
  return map[auditAction.value] || '审核'
})

function statusLabel(s: string): string {
  const map: Record<string, string> = { pending: '待审核', approved: '已通过', rejected: '已拒绝', supplement: '补充材料' }
  return map[s] || s
}
function statusTagType(s: string): string {
  const map: Record<string, string> = { pending: 'warning', approved: 'success', rejected: 'danger', supplement: 'primary' }
  return map[s] || 'info'
}
function formatDate(d: string | null): string {
  return d ? dayjs(d).format('YYYY-MM-DD') : '--'
}

async function viewDetail(row: any) {
  try {
    detail.value = await adminApi.get<any>(`/admin/distributors/applications/${row.id}`)
    showDetailDialog.value = true
  } catch (err: any) {
    ElMessage.error(err.message || '加载失败')
  }
}

function previewImage(url: string) {
  // Use el-image viewer or window.open
  window.open(url, '_blank')
}

function handleAudit(row: any, action: string) {
  auditTarget.value = row
  auditAction.value = action
  auditReason.value = ''
  showAuditDialog.value = true
}

async function confirmAudit() {
  if (auditAction.value !== 'approve' && !auditReason.value.trim()) {
    ElMessage.warning('请输入审核意见')
    return
  }
  auditing.value = true
  try {
    await adminApi.put(`/admin/distributors/applications/${auditTarget.value.id}/${auditAction.value}`, {
      reason: auditReason.value,
    })
    ElMessage.success('操作成功')
    showAuditDialog.value = false
    loadApplications()
  } catch (err: any) {
    ElMessage.error(err.message || '操作失败')
  } finally {
    auditing.value = false
  }
}

async function loadApplications() {
  isLoading.value = true
  try {
    const params: any = { page: page.value, page_size: pageSize.value }
    if (filters.type) params.type = filters.type
    if (filters.status) params.status = filters.status
    if (dateRange.value) {
      params.start_date = dateRange.value[0]
      params.end_date = dateRange.value[1]
    }
    const res = await adminApi.get<{ items: any[]; total: number }>('/admin/distributors/applications', { params })
    applications.value = res.items || []
    total.value = res.total || 0
  } catch (err) {
    console.error('Failed to load applications:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(loadApplications)
</script>

<style scoped>
.distributor-audit { padding: 16px; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; flex-wrap: wrap; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
.image-gallery { display: flex; gap: 12px; flex-wrap: wrap; }
.image-item { cursor: pointer; }
</style>
