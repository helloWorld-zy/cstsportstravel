<template>
  <div class="cabin-room-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>舱房房号管理</span>
          <div>
            <el-button @click="handleExportTemplate" :disabled="!selectedShipId">下载模板</el-button>
            <el-button type="success" @click="showImportDialog = true" :disabled="!selectedShipId">批量导入</el-button>
            <el-button type="primary" @click="showCreateDialog = true" :disabled="!selectedShipId">单条录入</el-button>
          </div>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="船只">
          <el-select v-model="selectedShipId" placeholder="选择船只" filterable @change="loadData">
            <el-option v-for="ship in ships" :key="ship.id" :label="ship.name_cn" :value="ship.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="舱房类型">
          <el-select v-model="filters.cabin_category_id" clearable placeholder="全部" @change="loadData">
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.sub_type_name_cn || cat.name_cn" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="甲板层">
          <el-input-number v-model="filters.deck_level" :min="1" clearable @change="loadData" style="width: 100px" />
        </el-form-item>
      </el-form>

      <!-- Data Table -->
      <el-table :data="rooms" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="room_number" label="房号" width="100" />
        <el-table-column prop="deck_level" label="甲板层" width="80" />
        <el-table-column label="舱房类型" min-width="150">
          <template #default="{ row }">
            {{ getCategoryLabel(row.cabin_category_id) }}
          </template>
        </el-table-column>
        <el-table-column prop="position_fore_aft" label="前/中/后" width="90">
          <template #default="{ row }">{{ row.position_fore_aft || '-' }}</template>
        </el-table-column>
        <el-table-column prop="position_port_starboard" label="左/右舷" width="80">
          <template #default="{ row }">{{ row.position_port_starboard || '-' }}</template>
        </el-table-column>
        <el-table-column label="订单" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.order_id" type="success" size="small">#{{ row.order_id }}</el-tag>
            <span v-else class="text-muted">未分配</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="danger" :disabled="!!row.order_id" @click="handleDelete(row)">删除</el-button>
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

    <!-- Create Dialog -->
    <el-dialog v-model="showCreateDialog" title="录入舱房房号" width="500px">
      <el-form :model="formData" label-width="90px" :rules="rules" ref="formRef">
        <el-form-item label="舱房类型" prop="cabin_category_id">
          <el-select v-model="formData.cabin_category_id" placeholder="选择舱房类型" filterable>
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.sub_type_name_cn || cat.name_cn" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="房号" prop="room_number">
          <el-input v-model="formData.room_number" placeholder="如 8101" />
        </el-form-item>
        <el-form-item label="甲板层" prop="deck_level">
          <el-input-number v-model="formData.deck_level" :min="1" style="width:100%" />
        </el-form-item>
        <el-form-item label="前/中/后">
          <el-select v-model="formData.position_fore_aft" clearable>
            <el-option label="前部(fore)" value="fore" />
            <el-option label="中部(mid)" value="mid" />
            <el-option label="后部(aft)" value="aft" />
          </el-select>
        </el-form-item>
        <el-form-item label="左/右舷">
          <el-select v-model="formData.position_port_starboard" clearable>
            <el-option label="左舷(port)" value="port" />
            <el-option label="右舷(starboard)" value="starboard" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleCreate">确定</el-button>
      </template>
    </el-dialog>

    <!-- Import Dialog -->
    <el-dialog v-model="showImportDialog" title="批量导入舱房房号" width="600px">
      <el-alert title="请先下载模板，按格式填写后上传JSON数据" type="info" :closable="false" style="margin-bottom: 16px" />
      <el-input
        v-model="importData"
        type="textarea"
        :rows="12"
        placeholder='粘贴JSON数据，格式: [{"room_number":"8101","cabin_category_id":1,"deck_level":8}, ...]'
      />
      <div v-if="importResult" style="margin-top: 12px">
        <el-alert
          :title="`导入完成：成功 ${importResult.success_count}，失败 ${importResult.fail_count}`"
          :type="importResult.fail_count > 0 ? 'warning' : 'success'"
          :closable="false"
        />
        <div v-if="importResult.errors?.length" style="margin-top: 8px; max-height: 200px; overflow-y: auto">
          <div v-for="(err, i) in importResult.errors" :key="i" class="import-error">{{ err }}</div>
        </div>
      </div>
      <template #footer>
        <el-button @click="showImportDialog = false">关闭</el-button>
        <el-button type="primary" :loading="submitting" @click="handleImport">开始导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance } from 'element-plus'
import request from '@/utils/request'

interface CabinRoom {
  id: number
  cabin_category_id: number
  room_number: string
  deck_level: number
  position_fore_aft?: string
  position_port_starboard?: string
  order_id?: number
}

const loading = ref(false)
const submitting = ref(false)
const showCreateDialog = ref(false)
const showImportDialog = ref(false)
const selectedShipId = ref<number | null>(null)
const rooms = ref<CabinRoom[]>([])
const ships = ref<any[]>([])
const categories = ref<any[]>([])
const formRef = ref<FormInstance>()
const importData = ref('')
const importResult = ref<any>(null)

const filters = reactive({
  cabin_category_id: null as number | null,
  deck_level: null as number | null,
})

const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const formData = reactive({
  cabin_category_id: null as number | null,
  room_number: '',
  deck_level: 1,
  position_fore_aft: '',
  position_port_starboard: '',
})

const rules = {
  cabin_category_id: [{ required: true, message: '请选择舱房类型', trigger: 'change' }],
  room_number: [{ required: true, message: '请输入房号', trigger: 'blur' }],
  deck_level: [{ required: true, message: '请输入甲板层', trigger: 'blur' }],
}

function getCategoryLabel(id: number) {
  const cat = categories.value.find((c: any) => c.id === id)
  return cat ? (cat.sub_type_name_cn || cat.name_cn) : `#${id}`
}

async function loadData() {
  if (!selectedShipId.value) return
  loading.value = true
  try {
    const params: any = { page: pagination.page, page_size: pagination.pageSize }
    if (selectedShipId.value) params.cruise_ship_id = selectedShipId.value
    if (filters.cabin_category_id) params.cabin_category_id = filters.cabin_category_id
    if (filters.deck_level) params.deck_level = filters.deck_level

    const { data } = await request.get('/api/v1/admin/cabin-rooms', { params })
    rooms.value = data.data.items || []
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

async function loadCategories() {
  if (!selectedShipId.value) return
  try {
    const { data } = await request.get('/api/v1/admin/cabin-categories', {
      params: { cruise_ship_id: selectedShipId.value },
    })
    categories.value = data.data.items || []
  } catch { /* ignore */ }
}

watch(selectedShipId, () => {
  if (selectedShipId.value) {
    loadCategories()
    loadData()
  }
})

async function handleCreate() {
  if (!formRef.value) return
  await formRef.value.validate()

  submitting.value = true
  try {
    const payload: any = {
      cruise_ship_id: selectedShipId.value,
      cabin_category_id: formData.cabin_category_id,
      room_number: formData.room_number,
      deck_level: formData.deck_level,
    }
    if (formData.position_fore_aft) payload.position_fore_aft = formData.position_fore_aft
    if (formData.position_port_starboard) payload.position_port_starboard = formData.position_port_starboard

    await request.post('/api/v1/admin/cabin-rooms', payload)
    ElMessage.success('创建成功')
    showCreateDialog.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('创建失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

async function handleImport() {
  if (!importData.value.trim()) {
    ElMessage.warning('请输入JSON数据')
    return
  }
  submitting.value = true
  importResult.value = null
  try {
    const { data } = await request.post(
      `/api/v1/admin/cabin-rooms/import?cruise_ship_id=${selectedShipId.value}`,
      JSON.parse(importData.value),
    )
    importResult.value = data.data
    if (data.data.success_count > 0) {
      loadData()
    }
  } catch (e: any) {
    ElMessage.error('导入失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

async function handleExportTemplate() {
  if (!selectedShipId.value) return
  try {
    const { data } = await request.get('/api/v1/admin/cabin-rooms/export', {
      params: { cruise_ship_id: selectedShipId.value },
      responseType: 'blob',
    })
    const url = URL.createObjectURL(data)
    const a = document.createElement('a')
    a.href = url
    a.download = 'cabin_rooms_template.json'
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    ElMessage.error('下载模板失败')
  }
}

async function handleDelete(row: CabinRoom) {
  try {
    await ElMessageBox.confirm(`确定删除房号「${row.room_number}」？`, '确认删除')
    await request.delete(`/api/v1/admin/cabin-rooms/${row.id}`)
    ElMessage.success('删除成功')
    loadData()
  } catch { /* cancelled */ }
}

onMounted(() => {
  loadShips()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.text-muted { color: #c0c4cc; }
.import-error { font-size: 12px; color: #f56c6c; padding: 2px 0; }
</style>
