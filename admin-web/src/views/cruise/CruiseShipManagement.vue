<template>
  <div class="cruise-ship-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>船只管理</span>
          <el-button type="primary" @click="showCreateDialog = true">新建船只</el-button>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="邮轮公司">
          <el-select v-model="filters.cruise_line_id" clearable placeholder="全部" @change="loadData" filterable>
            <el-option v-for="cl in cruiseLines" :key="cl.id" :label="cl.name_cn" :value="cl.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable placeholder="全部" @change="loadData">
            <el-option label="运营中" value="active" />
            <el-option label="干船坞" value="dry_dock" />
            <el-option label="停用" value="decommissioned" />
            <el-option label="建造中" value="building" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="船名" clearable @keyup.enter="loadData" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadData">查询</el-button>
        </el-form-item>
      </el-form>

      <!-- Data Table -->
      <el-table :data="ships" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="name_cn" label="船名(中)" min-width="120" />
        <el-table-column prop="name_en" label="船名(英)" min-width="150" />
        <el-table-column prop="gross_tonnage" label="总吨位" width="100">
          <template #default="{ row }">{{ row.gross_tonnage?.toLocaleString() }} GRT</template>
        </el-table-column>
        <el-table-column prop="passenger_capacity" label="载客量" width="80" />
        <el-table-column prop="cabin_count" label="舱房数" width="80" />
        <el-table-column prop="maiden_year" label="首航年" width="80" />
        <el-table-column prop="deck_count" label="甲板层" width="70" />
        <el-table-column prop="status" label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="值船配置" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.need_online_checkin" size="small" type="success" style="margin-right:4px">在线值船</el-tag>
            <el-tag v-if="row.need_manual_ticket" size="small" type="warning">手动船票</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="success" @click="handleProfile(row)">Profile</el-button>
            <el-button size="small" type="warning" @click="handleCheckinConfig(row)">值船配置</el-button>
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
    <el-dialog v-model="showCreateDialog" :title="editingId ? '编辑船只' : '新建船只'" width="700px">
      <el-form :model="formData" label-width="100px" :rules="rules" ref="formRef">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="邮轮公司" prop="cruise_line_id">
              <el-select v-model="formData.cruise_line_id" placeholder="选择邮轮公司" filterable>
                <el-option v-for="cl in cruiseLines" :key="cl.id" :label="cl.name_cn" :value="cl.id" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status">
                <el-option label="运营中" value="active" />
                <el-option label="干船坞" value="dry_dock" />
                <el-option label="建造中" value="building" />
                <el-option label="停用" value="decommissioned" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="中文船名" prop="name_cn">
              <el-input v-model="formData.name_cn" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="英文船名" prop="name_en">
              <el-input v-model="formData.name_en" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="总吨位" prop="gross_tonnage">
              <el-input-number v-model="formData.gross_tonnage" :min="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="载客量" prop="passenger_capacity">
              <el-input-number v-model="formData.passenger_capacity" :min="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="船员数" prop="crew_count">
              <el-input-number v-model="formData.crew_count" :min="1" style="width:100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="舱房总数" prop="cabin_count">
              <el-input-number v-model="formData.cabin_count" :min="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="首航年份" prop="maiden_year">
              <el-input-number v-model="formData.maiden_year" :min="1900" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="甲板层数" prop="deck_count">
              <el-input-number v-model="formData.deck_count" :min="1" style="width:100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="船长(米)">
              <el-input-number v-model="formData.length_meters" :min="0" :precision="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="航速(节)">
              <el-input-number v-model="formData.speed_knots" :min="0" :precision="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="船籍港">
              <el-input v-model="formData.port_of_registry" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- Checkin Config Dialog -->
    <el-dialog v-model="showCheckinDialog" title="值船配置" width="400px">
      <el-form :model="checkinForm" label-width="120px">
        <el-form-item label="在线值船">
          <el-switch v-model="checkinForm.need_online_checkin" />
        </el-form-item>
        <el-form-item label="手动上传船票">
          <el-switch v-model="checkinForm.need_manual_ticket" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCheckinDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleCheckinSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance } from 'element-plus'
import request from '@/utils/request'

interface CruiseShip {
  id: number
  cruise_line_id: number
  name_cn: string
  name_en: string
  gross_tonnage: number
  passenger_capacity: number
  crew_count: number
  cabin_count: number
  maiden_year: number
  deck_count: number
  length_meters?: number
  speed_knots?: number
  port_of_registry?: string
  status: string
  need_online_checkin: boolean
  need_manual_ticket: boolean
}

const router = useRouter()
const loading = ref(false)
const submitting = ref(false)
const showCreateDialog = ref(false)
const showCheckinDialog = ref(false)
const editingId = ref<number | null>(null)
const checkinShipId = ref<number | null>(null)
const ships = ref<CruiseShip[]>([])
const cruiseLines = ref<any[]>([])
const formRef = ref<FormInstance>()

const filters = reactive({
  cruise_line_id: null as number | null,
  status: '',
  keyword: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const formData = reactive({
  cruise_line_id: null as number | null,
  name_cn: '',
  name_en: '',
  gross_tonnage: 0,
  passenger_capacity: 0,
  crew_count: 0,
  cabin_count: 0,
  maiden_year: 2020,
  deck_count: 1,
  length_meters: 0,
  speed_knots: 0,
  port_of_registry: '',
  status: 'active',
})

const checkinForm = reactive({
  need_online_checkin: false,
  need_manual_ticket: false,
})

const rules = {
  cruise_line_id: [{ required: true, message: '请选择邮轮公司', trigger: 'change' }],
  name_cn: [{ required: true, message: '请输入中文船名', trigger: 'blur' }],
  name_en: [{ required: true, message: '请输入英文船名', trigger: 'blur' }],
  gross_tonnage: [{ required: true, message: '请输入总吨位', trigger: 'blur' }],
  passenger_capacity: [{ required: true, message: '请输入载客量', trigger: 'blur' }],
  crew_count: [{ required: true, message: '请输入船员数', trigger: 'blur' }],
  cabin_count: [{ required: true, message: '请输入舱房总数', trigger: 'blur' }],
  maiden_year: [{ required: true, message: '请输入首航年份', trigger: 'blur' }],
  deck_count: [{ required: true, message: '请输入甲板层数', trigger: 'blur' }],
}

function statusTagType(status: string) {
  const map: Record<string, string> = { active: 'success', dry_dock: 'warning', building: 'info', decommissioned: 'danger' }
  return map[status] || 'info'
}

function statusLabel(status: string) {
  const map: Record<string, string> = { active: '运营中', dry_dock: '干船坞', building: '建造中', decommissioned: '停用' }
  return map[status] || status
}

async function loadData() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      page_size: pagination.pageSize,
    }
    if (filters.cruise_line_id) params.cruise_line_id = filters.cruise_line_id
    if (filters.status) params.status = filters.status
    if (filters.keyword) params.keyword = filters.keyword

    const { data } = await request.get('/api/v1/admin/cruise-ships', { params })
    ships.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch (e: any) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

async function loadCruiseLines() {
  try {
    const { data } = await request.get('/api/v1/admin/cruise-lines', { params: { page: 1, page_size: 1000 } })
    cruiseLines.value = data.data.items || []
  } catch { /* ignore */ }
}

function handleEdit(row: CruiseShip) {
  editingId.value = row.id
  Object.assign(formData, {
    cruise_line_id: row.cruise_line_id,
    name_cn: row.name_cn,
    name_en: row.name_en,
    gross_tonnage: row.gross_tonnage,
    passenger_capacity: row.passenger_capacity,
    crew_count: row.crew_count,
    cabin_count: row.cabin_count,
    maiden_year: row.maiden_year,
    deck_count: row.deck_count,
    length_meters: row.length_meters || 0,
    speed_knots: row.speed_knots || 0,
    port_of_registry: row.port_of_registry || '',
    status: row.status,
  })
  showCreateDialog.value = true
}

function handleProfile(row: CruiseShip) {
  router.push({ name: 'ShipProfileEditor', params: { id: row.id } })
}

function handleCheckinConfig(row: CruiseShip) {
  checkinShipId.value = row.id
  checkinForm.need_online_checkin = row.need_online_checkin
  checkinForm.need_manual_ticket = row.need_manual_ticket
  showCheckinDialog.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate()

  submitting.value = true
  try {
    const payload = { ...formData }
    if (!payload.length_meters) delete (payload as any).length_meters
    if (!payload.speed_knots) delete (payload as any).speed_knots
    if (!payload.port_of_registry) delete (payload as any).port_of_registry

    if (editingId.value) {
      await request.put(`/api/v1/admin/cruise-ships/${editingId.value}`, payload)
      ElMessage.success('更新成功')
    } else {
      await request.post('/api/v1/admin/cruise-ships', payload)
      ElMessage.success('创建成功')
    }
    showCreateDialog.value = false
    editingId.value = null
    loadData()
  } catch (e: any) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

async function handleCheckinSubmit() {
  if (!checkinShipId.value) return
  submitting.value = true
  try {
    await request.put(`/api/v1/admin/cruise-ships/${checkinShipId.value}/checkin-config`, checkinForm)
    ElMessage.success('值船配置更新成功')
    showCheckinDialog.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('更新失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadData()
  loadCruiseLines()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
