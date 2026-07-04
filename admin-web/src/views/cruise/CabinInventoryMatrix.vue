<template>
  <div class="cabin-inventory-matrix">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>库存矩阵视图</span>
          <el-button type="primary" @click="showCreateDialog = true">新建库存</el-button>
        </div>
      </template>

      <!-- Sailing Selection -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="航次">
          <el-select v-model="selectedSailing" placeholder="选择航次" filterable @change="loadInventory" style="width: 350px">
            <el-option v-for="s in sailings" :key="s.id"
              :label="`${s.sailing_number} - ${s.route_name} (${s.departure_date?.substring(0, 10)})`"
              :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button @click="loadInventory" :loading="loading">刷新</el-button>
        </el-form-item>
      </el-form>

      <!-- Inventory Matrix Table -->
      <el-table v-if="selectedSailing" :data="inventoryList" border style="width: 100%" v-loading="loading"
        :row-class-name="rowClassName">
        <el-table-column label="舱房类型" min-width="200">
          <template #default="{ row }">
            <div>
              <strong>{{ getCategoryName(row.cabin_category_id) }}</strong>
            </div>
            <div class="text-muted" style="font-size: 12px">
              {{ getCategoryCode(row.cabin_category_id) }}
            </div>
          </template>
        </el-table-column>
        <el-table-column label="总数" width="100" align="center">
          <template #default="{ row }">
            <span class="count-total">{{ row.total_count }}</span>
          </template>
        </el-table-column>
        <el-table-column label="已售" width="100" align="center">
          <template #default="{ row }">
            <span class="count-sold">{{ row.sold_count }}</span>
          </template>
        </el-table-column>
        <el-table-column label="预留" width="100" align="center">
          <template #default="{ row }">
            <span class="count-reserved">{{ row.reserved_count }}</span>
          </template>
        </el-table-column>
        <el-table-column label="维护" width="100" align="center">
          <template #default="{ row }">
            <span class="count-maintenance">{{ row.maintenance_count }}</span>
          </template>
        </el-table-column>
        <el-table-column label="可用" width="120" align="center">
          <template #default="{ row }">
            <el-tag :type="availableType(row)" size="large" effect="dark">
              {{ row.available_count }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="库存状态" width="120" align="center">
          <template #default="{ row }">
            <el-progress
              :percentage="soldPercentage(row)"
              :color="progressColor(row)"
              :stroke-width="16"
              :text-inside="true"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="warning" @click="handleMaintenance(row)">维护</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-empty v-else description="请先选择航次" />

      <!-- Summary -->
      <el-card v-if="inventoryList.length" shadow="never" style="margin-top: 16px">
        <el-descriptions title="库存汇总" :column="4" border size="small">
          <el-descriptions-item label="总舱房数">{{ summary.total }}</el-descriptions-item>
          <el-descriptions-item label="已售总数">
            <span class="count-sold">{{ summary.sold }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="预留总数">
            <span class="count-reserved">{{ summary.reserved }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="可用总数">
            <el-tag :type="summary.available > 0 ? 'success' : 'danger'" size="large">
              {{ summary.available }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </el-card>

    <!-- Create Inventory Dialog -->
    <el-dialog v-model="showCreateDialog" title="新建库存" width="500px">
      <el-form :model="createForm" label-width="100px">
        <el-form-item label="航次">
          <el-select v-model="createForm.sailing_id" placeholder="选择航次">
            <el-option v-for="s in sailings" :key="s.id" :label="`${s.sailing_number} - ${s.route_name}`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="舱房类型">
          <el-select v-model="createForm.cabin_category_id" placeholder="选择舱房类型">
            <el-option v-for="c in categories" :key="c.id"
              :label="`${c.name_cn}${c.sub_type_name_cn ? ' - ' + c.sub_type_name_cn : ''}`"
              :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="总舱房数">
          <el-input-number v-model="createForm.total_count" :min="1" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- Edit Inventory Dialog -->
    <el-dialog v-model="showEditDialog" title="编辑库存" width="500px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="总舱房数">
          <el-input-number v-model="editForm.total_count" :min="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- Maintenance Dialog -->
    <el-dialog v-model="showMaintenanceDialog" title="设置维护舱房" width="500px">
      <el-form :model="maintenanceForm" label-width="100px">
        <el-form-item label="维护数量">
          <el-input-number v-model="maintenanceForm.maintenance_count" :min="0" :max="maintenanceMax" />
          <div class="text-muted" style="margin-top: 4px">最多可设置 {{ maintenanceMax }} 间维护</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showMaintenanceDialog = false">取消</el-button>
        <el-button type="primary" @click="handleMaintenanceSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const sailings = ref([])
const categories = ref([])
const inventoryList = ref([])
const selectedSailing = ref('')
const showCreateDialog = ref(false)
const showEditDialog = ref(false)
const showMaintenanceDialog = ref(false)
const editingRow = ref(null)

const createForm = reactive({
  sailing_id: '',
  cabin_category_id: '',
  total_count: 10,
})

const editForm = reactive({
  total_count: 0,
})

const maintenanceForm = reactive({
  maintenance_count: 0,
})

const maintenanceMax = computed(() => {
  if (!editingRow.value) return 0
  const row = editingRow.value
  return row.total_count - row.sold_count - row.reserved_count
})

const summary = computed(() => {
  const total = inventoryList.value.reduce((s, r) => s + r.total_count, 0)
  const sold = inventoryList.value.reduce((s, r) => s + r.sold_count, 0)
  const reserved = inventoryList.value.reduce((s, r) => s + r.reserved_count, 0)
  const available = inventoryList.value.reduce((s, r) => s + r.available_count, 0)
  return { total, sold, reserved, available }
})

const categoryMap = ref({})

function getCategoryName(id) {
  return categoryMap.value[id]?.name_cn || `类型#${id}`
}

function getCategoryCode(id) {
  const c = categoryMap.value[id]
  if (!c) return ''
  return c.sub_type_code ? `${c.code}/${c.sub_type_code}` : c.code
}

function availableType(row) {
  if (row.available_count <= 0) return 'danger'
  if (row.available_count <= 3) return 'warning'
  return 'success'
}

function soldPercentage(row) {
  if (row.total_count === 0) return 0
  return Math.round((row.sold_count / row.total_count) * 100)
}

function progressColor(row) {
  const pct = soldPercentage(row)
  if (pct >= 90) return '#f56c6c'
  if (pct >= 70) return '#e6a23c'
  return '#67c23a'
}

function rowClassName({ row }) {
  if (row.available_count <= 0) return 'row-sold-out'
  if (row.available_count <= 3) return 'row-low-stock'
  return ''
}

async function loadSailings() {
  try {
    const { data } = await axios.get('/api/v1/admin/sailings', { params: { page_size: 100 } })
    sailings.value = data.data?.items || []
  } catch (e) {
    console.error('load sailings error', e)
  }
}

async function loadCategories() {
  try {
    const { data } = await axios.get('/api/v1/admin/cabin-categories', { params: { page_size: 200 } })
    categories.value = data.data?.items || []
    const map = {}
    for (const c of categories.value) {
      map[c.id] = c
    }
    categoryMap.value = map
  } catch (e) {
    console.error('load categories error', e)
  }
}

async function loadInventory() {
  if (!selectedSailing.value) return
  loading.value = true
  try {
    const { data } = await axios.get('/api/v1/admin/cabin-inventory', {
      params: { sailing_id: selectedSailing.value },
    })
    inventoryList.value = data.data || []
  } catch (e) {
    ElMessage.error('加载库存失败')
  } finally {
    loading.value = false
  }
}

async function handleCreate() {
  submitting.value = true
  try {
    await axios.post('/api/v1/admin/cabin-inventory', createForm)
    ElMessage.success('库存创建成功')
    showCreateDialog.value = false
    if (createForm.sailing_id === selectedSailing.value) {
      loadInventory()
    }
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '创建失败')
  } finally {
    submitting.value = false
  }
}

function handleEdit(row) {
  editingRow.value = row
  editForm.total_count = row.total_count
  showEditDialog.value = true
}

async function handleUpdate() {
  submitting.value = true
  try {
    await axios.put(
      `/api/v1/admin/cabin-inventory/${selectedSailing.value}/${editingRow.value.cabin_category_id}`,
      { total_count: editForm.total_count }
    )
    ElMessage.success('库存更新成功')
    showEditDialog.value = false
    loadInventory()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '更新失败')
  } finally {
    submitting.value = false
  }
}

function handleMaintenance(row) {
  editingRow.value = row
  maintenanceForm.maintenance_count = row.maintenance_count
  showMaintenanceDialog.value = true
}

async function handleMaintenanceSubmit() {
  submitting.value = true
  try {
    await axios.put(
      `/api/v1/admin/cabin-inventory/${selectedSailing.value}/${editingRow.value.cabin_category_id}`,
      { maintenance_count: maintenanceForm.maintenance_count }
    )
    ElMessage.success('维护数量更新成功')
    showMaintenanceDialog.value = false
    loadInventory()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '更新失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadSailings()
  loadCategories()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.count-total {
  font-weight: 600;
  font-size: 16px;
}
.count-sold {
  color: #f56c6c;
  font-weight: 600;
}
.count-reserved {
  color: #e6a23c;
  font-weight: 600;
}
.count-maintenance {
  color: #909399;
}
.text-muted {
  color: #909399;
}
:deep(.row-sold-out) {
  background-color: #fef0f0 !important;
}
:deep(.row-low-stock) {
  background-color: #fdf6ec !important;
}
</style>
