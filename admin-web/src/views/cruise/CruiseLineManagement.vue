<template>
  <div class="cruise-line-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>邮轮公司管理</span>
          <el-button type="primary" @click="showCreateDialog = true">新建邮轮公司</el-button>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable placeholder="全部" @change="loadData">
            <el-option label="启用" value="enabled" />
            <el-option label="停用" value="disabled" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="公司名称" clearable @keyup.enter="loadData" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadData">查询</el-button>
        </el-form-item>
      </el-form>

      <!-- Data Table -->
      <el-table :data="cruiseLines" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name_cn" label="中文名称" min-width="150" />
        <el-table-column prop="name_en" label="英文名称" min-width="150" />
        <el-table-column label="品牌色" width="100">
          <template #default="{ row }">
            <div v-if="row.brand_color" class="color-preview">
              <span class="color-block" :style="{ backgroundColor: row.brand_color }"></span>
              {{ row.brand_color }}
            </div>
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="Logo" width="80">
          <template #default="{ row }">
            <el-image v-if="row.logo_url" :src="row.logo_url" style="width: 40px; height: 40px" fit="contain" />
            <span v-else class="text-muted">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="imo_number" label="IMO编号" width="120" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 'enabled' ? 'success' : 'danger'" size="small">
              {{ row.status === 'enabled' ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button
              size="small"
              :type="row.status === 'enabled' ? 'danger' : 'success'"
              @click="handleToggleStatus(row)"
            >
              {{ row.status === 'enabled' ? '停用' : '启用' }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        layout="total, prev, pager, next"
        style="margin-top: 16px; justify-content: flex-end"
        @current-change="loadData"
      />
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog
      v-model="showCreateDialog"
      :title="editingId ? '编辑邮轮公司' : '新建邮轮公司'"
      width="600px"
    >
      <el-form :model="formData" label-width="100px" :rules="rules" ref="formRef">
        <el-form-item label="中文名称" prop="name_cn">
          <el-input v-model="formData.name_cn" placeholder="如：皇家加勒比国际邮轮" />
        </el-form-item>
        <el-form-item label="英文名称" prop="name_en">
          <el-input v-model="formData.name_en" placeholder="如：Royal Caribbean International" />
        </el-form-item>
        <el-form-item label="品牌色">
          <el-color-picker v-model="formData.brand_color" />
        </el-form-item>
        <el-form-item label="Logo URL">
          <el-input v-model="formData.logo_url" placeholder="https://..." />
        </el-form-item>
        <el-form-item label="母公司">
          <el-select v-model="formData.parent_id" clearable placeholder="无（顶级公司）" filterable>
            <el-option
              v-for="cl in allCruiseLines"
              :key="cl.id"
              :label="cl.name_cn"
              :value="cl.id"
              :disabled="cl.id === editingId"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="IMO编号">
          <el-input v-model="formData.imo_number" placeholder="IMO 1234567" />
        </el-form-item>
        <el-form-item label="客服电话">
          <el-input v-model="formData.customer_service_phone" placeholder="400-xxx-xxxx" />
        </el-form-item>
        <el-form-item label="客服邮箱">
          <el-input v-model="formData.customer_service_email" placeholder="service@example.com" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance } from 'element-plus'
import request from '@/utils/request'

interface CruiseLine {
  id: number
  name_cn: string
  name_en: string
  brand_color?: string
  logo_url?: string
  parent_id?: number
  imo_number?: string
  customer_service_phone?: string
  customer_service_email?: string
  status: string
}

const loading = ref(false)
const submitting = ref(false)
const showCreateDialog = ref(false)
const editingId = ref<number | null>(null)
const cruiseLines = ref<CruiseLine[]>([])
const allCruiseLines = ref<CruiseLine[]>([])
const formRef = ref<FormInstance>()

const filters = reactive({
  status: '',
  keyword: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const formData = reactive({
  name_cn: '',
  name_en: '',
  brand_color: '',
  logo_url: '',
  parent_id: null as number | null,
  imo_number: '',
  customer_service_phone: '',
  customer_service_email: '',
})

const rules = {
  name_cn: [{ required: true, message: '请输入中文名称', trigger: 'blur' }],
  name_en: [{ required: true, message: '请输入英文名称', trigger: 'blur' }],
}

async function loadData() {
  loading.value = true
  try {
    const { data } = await request.get('/api/v1/admin/cruise-lines', {
      params: {
        page: pagination.page,
        page_size: pagination.pageSize,
        status: filters.status || undefined,
        keyword: filters.keyword || undefined,
      },
    })
    cruiseLines.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch (e: any) {
    ElMessage.error('加载失败: ' + (e.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

async function loadAllCruiseLines() {
  try {
    const { data } = await request.get('/api/v1/admin/cruise-lines', {
      params: { page: 1, page_size: 1000 },
    })
    allCruiseLines.value = data.data.items || []
  } catch {
    // ignore
  }
}

function handleEdit(row: CruiseLine) {
  editingId.value = row.id
  Object.assign(formData, {
    name_cn: row.name_cn,
    name_en: row.name_en,
    brand_color: row.brand_color || '',
    logo_url: row.logo_url || '',
    parent_id: row.parent_id || null,
    imo_number: row.imo_number || '',
    customer_service_phone: row.customer_service_phone || '',
    customer_service_email: row.customer_service_email || '',
  })
  showCreateDialog.value = true
}

async function handleToggleStatus(row: CruiseLine) {
  const action = row.status === 'enabled' ? '停用' : '启用'
  try {
    await ElMessageBox.confirm(`确定要${action}「${row.name_cn}」吗？`, '确认操作')
    if (row.status === 'enabled') {
      await request.delete(`/api/v1/admin/cruise-lines/${row.id}`)
    } else {
      await request.put(`/api/v1/admin/cruise-lines/${row.id}`, { status: 'enabled' })
    }
    ElMessage.success(`${action}成功`)
    loadData()
  } catch {
    // cancelled
  }
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate()

  submitting.value = true
  try {
    const payload = { ...formData }
    if (!payload.parent_id) delete (payload as any).parent_id
    if (!payload.brand_color) delete (payload as any).brand_color
    if (!payload.logo_url) delete (payload as any).logo_url
    if (!payload.imo_number) delete (payload as any).imo_number
    if (!payload.customer_service_phone) delete (payload as any).customer_service_phone
    if (!payload.customer_service_email) delete (payload as any).customer_service_email

    if (editingId.value) {
      await request.put(`/api/v1/admin/cruise-lines/${editingId.value}`, payload)
      ElMessage.success('更新成功')
    } else {
      await request.post('/api/v1/admin/cruise-lines', payload)
      ElMessage.success('创建成功')
    }
    showCreateDialog.value = false
    resetForm()
    loadData()
  } catch (e: any) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

function resetForm() {
  editingId.value = null
  Object.assign(formData, {
    name_cn: '',
    name_en: '',
    brand_color: '',
    logo_url: '',
    parent_id: null,
    imo_number: '',
    customer_service_phone: '',
    customer_service_email: '',
  })
}

onMounted(() => {
  loadData()
  loadAllCruiseLines()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.color-preview {
  display: flex;
  align-items: center;
  gap: 6px;
}
.color-block {
  display: inline-block;
  width: 16px;
  height: 16px;
  border-radius: 3px;
  border: 1px solid #dcdfe6;
}
.text-muted {
  color: #c0c4cc;
}
</style>
