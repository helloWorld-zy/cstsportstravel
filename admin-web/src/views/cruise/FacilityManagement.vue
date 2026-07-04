<template>
  <div class="facility-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>设施管理</span>
          <div>
            <el-select v-model="selectedShipId" placeholder="选择船只" filterable @change="loadData" style="margin-right: 12px">
              <el-option v-for="ship in ships" :key="ship.id" :label="ship.name_cn" :value="ship.id" />
            </el-select>
            <el-button type="primary" :disabled="!selectedShipId" @click="openCreateDialog">新建设施</el-button>
          </div>
        </div>
      </template>

      <!-- Category Tabs -->
      <el-tabs v-model="activeCategory" @tab-change="loadData">
        <el-tab-pane label="全部" name="" />
        <el-tab-pane v-for="cat in facilityCategories" :key="cat.code" :label="cat.label" :name="cat.code" />
      </el-tabs>

      <!-- Data Table -->
      <el-table :data="facilities" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name_cn" label="中文名称" min-width="120" />
        <el-table-column prop="name_en" label="英文名称" min-width="150" />
        <el-table-column prop="category_code" label="分类" width="80">
          <template #default="{ row }">
            <el-tag size="small">{{ categoryLabel(row.category_code) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="deck_location" label="位置" width="100">
          <template #default="{ row }">{{ row.deck_location || '-' }}</template>
        </el-table-column>
        <el-table-column prop="charge_type" label="收费" width="80">
          <template #default="{ row }">
            <el-tag :type="row.charge_type === 'free' ? 'success' : 'warning'" size="small">
              {{ chargeLabel(row.charge_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="max_capacity" label="容量" width="70">
          <template #default="{ row }">{{ row.max_capacity || '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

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
    <el-dialog v-model="showDialog" :title="editingId ? '编辑设施' : '新建设施'" width="700px">
      <el-form :model="formData" label-width="100px" :rules="rules" ref="formRef">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="分类" prop="category_code">
              <el-select v-model="formData.category_code" placeholder="选择分类">
                <el-option v-for="cat in facilityCategories" :key="cat.code" :label="cat.label" :value="cat.code" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="收费类型" prop="charge_type">
              <el-select v-model="formData.charge_type">
                <el-option label="免费" value="free" />
                <el-option label="付费" value="paid" />
                <el-option label="含在票价中" value="included" />
                <el-option label="会员专属" value="members_only" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="中文名称" prop="name_cn">
              <el-input v-model="formData.name_cn" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="英文名称" prop="name_en">
              <el-input v-model="formData.name_en" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="所在甲板">
              <el-input v-model="formData.deck_location" placeholder="如 3-4层" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最大容量">
              <el-input-number v-model="formData.max_capacity" :min="0" style="width:100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="需预约">
              <el-switch v-model="formData.reservation_required" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="年龄限制">
              <el-select v-model="formData.age_restriction" clearable>
                <el-option label="不限" value="all" />
                <el-option label="18+" value="adult_18+" />
                <el-option label="仅儿童" value="children_only" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="无障碍">
              <el-switch v-model="formData.is_accessible" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="中文描述">
          <el-input v-model="formData.description_cn" type="textarea" :rows="3" />
        </el-form-item>
        <el-form-item label="英文描述">
          <el-input v-model="formData.description_en" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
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

const facilityCategories = [
  { code: 'DIN', label: '餐饮(DIN)' },
  { code: 'BAR', label: '酒吧(BAR)' },
  { code: 'ENT', label: '娱乐(ENT)' },
  { code: 'WEL', label: '健身(WEL)' },
  { code: 'POL', label: '泳池(POL)' },
  { code: 'SHO', label: '购物(SHO)' },
  { code: 'KID', label: '儿童(KID)' },
  { code: 'OUT', label: '户外(OUT)' },
  { code: 'PUB', label: '公共(PUB)' },
  { code: 'MED', label: '医疗(MED)' },
  { code: 'SVC', label: '服务(SVC)' },
]

const loading = ref(false)
const submitting = ref(false)
const showDialog = ref(false)
const editingId = ref<number | null>(null)
const selectedShipId = ref<number | null>(null)
const activeCategory = ref('')
const facilities = ref<any[]>([])
const ships = ref<any[]>([])
const formRef = ref<FormInstance>()

const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const formData = reactive({
  category_code: 'DIN',
  name_cn: '',
  name_en: '',
  deck_location: '',
  max_capacity: null as number | null,
  charge_type: 'free',
  reservation_required: false,
  age_restriction: 'all',
  is_accessible: false,
  description_cn: '',
  description_en: '',
})

const rules = {
  category_code: [{ required: true, message: '请选择分类', trigger: 'change' }],
  name_cn: [{ required: true, message: '请输入中文名称', trigger: 'blur' }],
  name_en: [{ required: true, message: '请输入英文名称', trigger: 'blur' }],
  charge_type: [{ required: true, message: '请选择收费类型', trigger: 'change' }],
}

function categoryLabel(code: string) {
  return facilityCategories.find(c => c.code === code)?.label || code
}

function chargeLabel(type: string) {
  const map: Record<string, string> = { free: '免费', paid: '付费', included: '含票价', members_only: '会员' }
  return map[type] || type
}

async function loadData() {
  if (!selectedShipId.value) return
  loading.value = true
  try {
    const params: any = { page: pagination.page, page_size: pagination.pageSize }
    params.cruise_ship_id = selectedShipId.value
    if (activeCategory.value) params.category_code = activeCategory.value

    const { data } = await request.get('/api/v1/admin/facilities', { params })
    facilities.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadShips() {
  try {
    const { data } = await request.get('/api/v1/admin/cruise-ships', { params: { page: 1, page_size: 1000 } })
    ships.value = data.data.items || []
  } catch { /* ignore */ }
}

function openCreateDialog() {
  editingId.value = null
  Object.assign(formData, {
    category_code: activeCategory.value || 'DIN',
    name_cn: '', name_en: '', deck_location: '', max_capacity: null,
    charge_type: 'free', reservation_required: false, age_restriction: 'all',
    is_accessible: false, description_cn: '', description_en: '',
  })
  showDialog.value = true
}

function handleEdit(row: any) {
  editingId.value = row.id
  Object.assign(formData, {
    category_code: row.category_code,
    name_cn: row.name_cn,
    name_en: row.name_en,
    deck_location: row.deck_location || '',
    max_capacity: row.max_capacity,
    charge_type: row.charge_type,
    reservation_required: row.reservation_required || false,
    age_restriction: row.age_restriction || 'all',
    is_accessible: row.is_accessible || false,
    description_cn: row.description_cn || '',
    description_en: row.description_en || '',
  })
  showDialog.value = true
}

async function handleDelete(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除「${row.name_cn}」？`, '确认删除')
    await request.delete(`/api/v1/admin/facilities/${row.id}`)
    ElMessage.success('删除成功')
    loadData()
  } catch { /* cancelled */ }
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate()

  submitting.value = true
  try {
    const payload: any = { ...formData, cruise_ship_id: selectedShipId.value }
    if (!payload.deck_location) delete payload.deck_location
    if (!payload.max_capacity) delete payload.max_capacity
    if (!payload.reservation_required) delete payload.reservation_required
    if (!payload.description_cn) delete payload.description_cn
    if (!payload.description_en) delete payload.description_en

    if (editingId.value) {
      await request.put(`/api/v1/admin/facilities/${editingId.value}`, payload)
      ElMessage.success('更新成功')
    } else {
      await request.post('/api/v1/admin/facilities', payload)
      ElMessage.success('创建成功')
    }
    showDialog.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

onMounted(() => { loadShips() })
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
