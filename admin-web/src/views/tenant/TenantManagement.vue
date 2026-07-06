<template>
  <div class="tenant-management">
    <!-- Header -->
    <div class="page-header">
      <h2>租户管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon> 创建租户
      </el-button>
    </div>

    <!-- Filters -->
    <div class="filters">
      <el-input v-model="filters.keyword" placeholder="搜索租户名称/编码" clearable style="width: 240px" @clear="fetchTenants" @keyup.enter="fetchTenants" />
      <el-select v-model="filters.status" placeholder="状态" clearable style="width: 140px" @change="fetchTenants">
        <el-option label="初始化中" value="initializing" />
        <el-option label="正常运行" value="active" />
        <el-option label="已过期" value="expired" />
        <el-option label="已停用" value="suspended" />
        <el-option label="已注销" value="cancelled" />
      </el-select>
      <el-select v-model="filters.plan_type" placeholder="套餐" clearable style="width: 140px" @change="fetchTenants">
        <el-option label="基础版" value="basic" />
        <el-option label="标准版" value="standard" />
        <el-option label="旗舰版" value="enterprise" />
      </el-select>
    </div>

    <!-- Tenant List -->
    <el-table :data="tenants" v-loading="loading" stripe style="width: 100%">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="租户名称" min-width="150" />
      <el-table-column prop="code" label="编码" width="140" />
      <el-table-column prop="plan_type" label="套餐" width="100">
        <template #default="{ row }">
          <el-tag :type="planTypeTag(row.plan_type)">{{ planTypeLabel(row.plan_type) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusTag(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="domain" label="域名" min-width="180" />
      <el-table-column prop="effective_from" label="生效日期" width="120" />
      <el-table-column prop="effective_until" label="到期日期" width="120" />
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="viewDetail(row)">详情</el-button>
          <el-button size="small" @click="viewQuotas(row)">配额</el-button>
          <el-button size="small" @click="viewAuditLogs(row)">审计</el-button>
          <el-dropdown v-if="row.status === 'active'" @command="(cmd) => handleStatusAction(row, cmd)">
            <el-button size="small" type="warning">
              状态 <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="suspend">停用</el-dropdown-item>
                <el-dropdown-item command="cancel" divided>注销</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <div class="pagination">
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="fetchTenants"
        @current-change="fetchTenants"
      />
    </div>

    <!-- Create Tenant Dialog -->
    <el-dialog v-model="showCreateDialog" title="创建租户" width="640px">
      <el-form :model="createForm" label-width="120px">
        <el-form-item label="租户名称" required>
          <el-input v-model="createForm.name" placeholder="如：星辰旅行社" />
        </el-form-item>
        <el-form-item label="租户编码" required>
          <el-input v-model="createForm.code" placeholder="如：STAR_TRAVEL" />
        </el-form-item>
        <el-form-item label="所属行业">
          <el-input v-model="createForm.industry" />
        </el-form-item>
        <el-form-item label="联系人" required>
          <el-input v-model="createForm.contact_name" />
        </el-form-item>
        <el-form-item label="联系电话" required>
          <el-input v-model="createForm.contact_phone" />
        </el-form-item>
        <el-form-item label="联系邮箱">
          <el-input v-model="createForm.contact_email" />
        </el-form-item>
        <el-form-item label="服务套餐" required>
          <el-radio-group v-model="createForm.plan_type">
            <el-radio-button value="basic">基础版</el-radio-button>
            <el-radio-button value="standard">标准版</el-radio-button>
            <el-radio-button value="enterprise">旗舰版</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="独立域名">
          <el-input v-model="createForm.domain" placeholder="如：star.travel-platform.com" />
        </el-form-item>
        <el-form-item label="生效日期" required>
          <el-date-picker v-model="createForm.effective_from" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="到期日期">
          <el-date-picker v-model="createForm.effective_until" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createTenant" :loading="creating">创建</el-button>
      </template>
    </el-dialog>

    <!-- Status Change Dialog -->
    <el-dialog v-model="showStatusDialog" :title="statusDialogTitle" width="480px">
      <el-form :model="statusForm" label-width="80px">
        <el-form-item label="原因" required>
          <el-input v-model="statusForm.reason" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showStatusDialog = false">取消</el-button>
        <el-button type="primary" @click="submitStatusChange">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()
const loading = ref(false)
const creating = ref(false)
const showCreateDialog = ref(false)
const showStatusDialog = ref(false)
const tenants = ref<any[]>([])

const filters = reactive({ keyword: '', status: '', plan_type: '' })
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const createForm = reactive({
  name: '', code: '', industry: '', contact_name: '', contact_phone: '',
  contact_email: '', plan_type: 'basic', domain: '', effective_from: '', effective_until: ''
})

const statusForm = reactive({ tenantId: 0, action: '', reason: '' })
const statusDialogTitle = ref('')

const statusLabel = (s: string) => ({ initializing: '初始化中', active: '正常运行', expired: '已过期', suspended: '已停用', cancelled: '已注销' }[s] || s)
const statusTag = (s: string) => ({ initializing: 'info', active: 'success', expired: 'warning', suspended: 'danger', cancelled: 'info' }[s] as any)
const planTypeLabel = (p: string) => ({ basic: '基础版', standard: '标准版', enterprise: '旗舰版' }[p] || p)
const planTypeTag = (p: string) => ({ basic: 'info', standard: '', enterprise: 'success' }[p] as any)

const fetchTenants = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    if (filters.keyword) params.set('keyword', filters.keyword)
    if (filters.status) params.set('status', filters.status)
    if (filters.plan_type) params.set('plan_type', filters.plan_type)
    params.set('page', String(pagination.page))
    params.set('page_size', String(pagination.pageSize))

    const res = await fetch(`/api/v1/platform/tenants?${params}`)
    const data = await res.json()
    tenants.value = data.data?.tenants || []
    pagination.total = data.data?.total || 0
  } finally { loading.value = false }
}

const createTenant = async () => {
  creating.value = true
  try {
    const res = await fetch('/api/v1/platform/tenants', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(createForm)
    })
    if (res.ok) { showCreateDialog.value = false; fetchTenants() }
  } finally { creating.value = false }
}

const handleStatusAction = (tenant: any, action: string) => {
  statusForm.tenantId = tenant.id
  statusForm.action = action
  statusForm.reason = ''
  statusDialogTitle.value = action === 'suspend' ? '停用租户' : '注销租户'
  showStatusDialog.value = true
}

const submitStatusChange = async () => {
  await fetch(`/api/v1/platform/tenants/${statusForm.tenantId}/status`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ action: statusForm.action, reason: statusForm.reason })
  })
  showStatusDialog.value = false
  fetchTenants()
}

const viewDetail = (row: any) => router.push(`/tenant/${row.id}`)
const viewQuotas = (row: any) => router.push(`/tenant/${row.id}/quotas`)
const viewAuditLogs = (row: any) => router.push(`/tenant/${row.id}/audit-logs`)

onMounted(fetchTenants)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.filters { display: flex; gap: 12px; margin-bottom: 16px; }
.pagination { margin-top: 16px; display: flex; justify-content: flex-end; }
</style>
