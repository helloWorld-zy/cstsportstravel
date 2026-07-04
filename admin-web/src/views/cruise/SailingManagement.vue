<template>
  <div class="sailing-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>航次管理</span>
          <div>
            <el-button @click="showTemplateDialog = true">从模板生成</el-button>
            <el-button type="primary" @click="showCreateDialog = true">新建航次</el-button>
          </div>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="船只">
          <el-select v-model="filters.cruise_ship_id" clearable placeholder="全部船只" @change="loadData">
            <el-option v-for="ship in ships" :key="ship.id" :label="ship.name_cn" :value="ship.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable placeholder="全部" @change="loadData">
            <el-option label="计划中" value="planned" />
            <el-option label="销售中" value="on_sale" />
            <el-option label="即将出航" value="boarding" />
            <el-option label="已完成" value="completed" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="出发日期">
          <el-date-picker v-model="filters.dateRange" type="daterange" range-separator="至"
            start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
            @change="loadData" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadData">查询</el-button>
        </el-form-item>
      </el-form>

      <!-- Data Table -->
      <el-table :data="sailings" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="sailing_number" label="航次号" width="140" />
        <el-table-column prop="route_name" label="航线名称" min-width="180" />
        <el-table-column prop="departure_port" label="出发港" width="100" />
        <el-table-column label="出发日期" width="120">
          <template #default="{ row }">{{ formatDate(row.departure_date) }}</template>
        </el-table-column>
        <el-table-column label="返回日期" width="120">
          <template #default="{ row }">{{ formatDate(row.return_date) }}</template>
        </el-table-column>
        <el-table-column prop="duration_days" label="天数" width="80" />
        <el-table-column label="起价" width="120">
          <template #default="{ row }">¥{{ (row.min_price_cents / 100).toFixed(2) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sales_status" label="销售状态" width="100">
          <template #default="{ row }">
            <el-tag :type="salesTagType(row.sales_status)" size="small">{{ salesLabel(row.sales_status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" @click="handlePorts(row)">停靠港口</el-button>
            <el-dropdown trigger="click" @command="(cmd) => handleTransition(row, cmd)">
              <el-button size="small">状态变更<el-icon class="el-icon--right"><arrow-down /></el-icon></el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-for="s in validTransitions(row.status)" :key="s" :command="s">
                    {{ statusLabel(s) }}
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        style="margin-top: 16px; justify-content: flex-end"
        @size-change="loadData"
        @current-change="loadData"
      />
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="showCreateDialog" :title="editingSailing ? '编辑航次' : '新建航次'" width="700px">
      <el-form :model="form" label-width="100px" :rules="formRules" ref="formRef">
        <el-form-item label="船只" prop="cruise_ship_id">
          <el-select v-model="form.cruise_ship_id" placeholder="选择船只" :disabled="!!editingSailing">
            <el-option v-for="ship in ships" :key="ship.id" :label="ship.name_cn" :value="ship.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="航次号" prop="sailing_number">
          <el-input v-model="form.sailing_number" :disabled="!!editingSailing" />
        </el-form-item>
        <el-form-item label="航线名称" prop="route_name">
          <el-input v-model="form.route_name" />
        </el-form-item>
        <el-form-item label="出发日期" prop="departure_date">
          <el-date-picker v-model="form.departure_date" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="返回日期" prop="return_date">
          <el-date-picker v-model="form.return_date" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="出发港口" prop="departure_port">
          <el-input v-model="form.departure_port" />
        </el-form-item>
        <el-form-item label="目的港口" prop="arrival_port">
          <el-input v-model="form.arrival_port" />
        </el-form-item>
        <el-form-item label="航线地图URL">
          <el-input v-model="form.route_map_url" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- Ports of Call Dialog -->
    <el-dialog v-model="showPortsDialog" title="停靠港口管理" width="900px">
      <div style="margin-bottom: 12px">
        <el-button type="primary" size="small" @click="addPort">添加停靠港口</el-button>
      </div>
      <el-table :data="portsForm" border size="small">
        <el-table-column label="顺序" width="70">
          <template #default="{ row }">
            <el-input-number v-model="row.port_order" :min="1" size="small" controls-position="right" style="width: 60px" />
          </template>
        </el-table-column>
        <el-table-column label="港口名称" min-width="150">
          <template #default="{ row }">
            <el-input v-model="row.port_name" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="国家" width="100">
          <template #default="{ row }">
            <el-input v-model="row.country" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="到港时间" width="180">
          <template #default="{ row }">
            <el-date-picker v-model="row.arrival_time" type="datetime" size="small" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width: 160px" />
          </template>
        </el-table-column>
        <el-table-column label="离港时间" width="180">
          <template #default="{ row }">
            <el-date-picker v-model="row.departure_time" type="datetime" size="small" value-format="YYYY-MM-DDTHH:mm:ssZ" style="width: 160px" />
          </template>
        </el-table-column>
        <el-table-column label="类型" width="120">
          <template #default="{ row }">
            <el-select v-model="row.stop_type" size="small">
              <el-option label="停靠日" value="port_day" />
              <el-option label="海上日" value="sea_day" />
              <el-option label="半日停靠" value="half_day" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="时区" width="150">
          <template #default="{ row }">
            <el-input v-model="row.timezone" size="small" placeholder="Asia/Shanghai" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ $index }">
            <el-button size="small" type="danger" text @click="portsForm.splice($index, 1)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="showPortsDialog = false">取消</el-button>
        <el-button type="primary" @click="savePorts" :loading="submitting">保存</el-button>
      </template>
    </el-dialog>

    <!-- Template Dialog -->
    <el-dialog v-model="showTemplateDialog" title="从模板生成航次" width="500px">
      <el-form :model="templateForm" label-width="100px">
        <el-form-item label="模板航次">
          <el-select v-model="templateForm.template_sailing_id" placeholder="选择模板航次">
            <el-option v-for="s in sailings" :key="s.id" :label="`${s.sailing_number} - ${s.route_name}`" :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="开始日期">
          <el-date-picker v-model="templateForm.start_date" type="date" value-format="YYYY-MM-DD" />
        </el-form-item>
        <el-form-item label="生成数量">
          <el-input-number v-model="templateForm.count" :min="1" :max="52" />
        </el-form-item>
        <el-form-item label="间隔天数">
          <el-input-number v-model="templateForm.interval_days" :min="1" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTemplateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleFromTemplate" :loading="submitting">生成</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown } from '@element-plus/icons-vue'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const sailings = ref([])
const ships = ref([])
const showCreateDialog = ref(false)
const showPortsDialog = ref(false)
const showTemplateDialog = ref(false)
const editingSailing = ref(null)
const portsForm = ref([])
const currentSailingId = ref(null)
const formRef = ref(null)

const filters = reactive({
  cruise_ship_id: '',
  status: '',
  dateRange: null,
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

const form = reactive({
  cruise_ship_id: '',
  sailing_number: '',
  route_name: '',
  departure_date: '',
  return_date: '',
  departure_port: '',
  arrival_port: '',
  route_map_url: '',
})

const templateForm = reactive({
  template_sailing_id: '',
  start_date: '',
  count: 4,
  interval_days: 7,
})

const formRules = {
  cruise_ship_id: [{ required: true, message: '请选择船只', trigger: 'change' }],
  sailing_number: [{ required: true, message: '请输入航次号', trigger: 'blur' }],
  route_name: [{ required: true, message: '请输入航线名称', trigger: 'blur' }],
  departure_date: [{ required: true, message: '请选择出发日期', trigger: 'change' }],
  return_date: [{ required: true, message: '请选择返回日期', trigger: 'change' }],
  departure_port: [{ required: true, message: '请输入出发港口', trigger: 'blur' }],
  arrival_port: [{ required: true, message: '请输入目的港口', trigger: 'blur' }],
}

const statusMap = {
  planned: { label: '计划中', type: 'info' },
  on_sale: { label: '销售中', type: 'success' },
  boarding: { label: '即将出航', type: 'warning' },
  completed: { label: '已完成', type: '' },
  cancelled: { label: '已取消', type: 'danger' },
}

const salesMap = {
  open: { label: '开放', type: 'success' },
  closed: { label: '关闭', type: 'danger' },
  waitlist: { label: '候补', type: 'warning' },
}

const transitions = {
  planned: ['on_sale', 'cancelled'],
  on_sale: ['boarding', 'cancelled'],
  boarding: ['completed', 'cancelled'],
}

function statusLabel(s) { return statusMap[s]?.label || s }
function statusTagType(s) { return statusMap[s]?.type || '' }
function salesLabel(s) { return salesMap[s]?.label || s }
function salesTagType(s) { return salesMap[s]?.type || '' }
function validTransitions(s) { return transitions[s] || [] }
function formatDate(d) { return d ? d.substring(0, 10) : '-' }

async function loadData() {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize,
    }
    if (filters.cruise_ship_id) params.cruise_ship_id = filters.cruise_ship_id
    if (filters.status) params.status = filters.status
    if (filters.dateRange?.[0]) params.departure_date_from = filters.dateRange[0]
    if (filters.dateRange?.[1]) params.departure_date_to = filters.dateRange[1]

    const { data } = await axios.get('/api/v1/admin/sailings', { params })
    sailings.value = data.data?.items || []
    pagination.total = data.data?.total || 0
  } catch (e) {
    ElMessage.error('加载航次列表失败')
  } finally {
    loading.value = false
  }
}

async function loadShips() {
  try {
    const { data } = await axios.get('/api/v1/admin/cruise-ships', { params: { page_size: 100 } })
    ships.value = data.data?.items || []
  } catch (e) {
    console.error('load ships error', e)
  }
}

function handleEdit(row) {
  editingSailing.value = row
  Object.assign(form, {
    cruise_ship_id: row.cruise_ship_id,
    sailing_number: row.sailing_number,
    route_name: row.route_name,
    departure_date: row.departure_date?.substring(0, 10),
    return_date: row.return_date?.substring(0, 10),
    departure_port: row.departure_port,
    arrival_port: row.arrival_port,
    route_map_url: row.route_map_url || '',
  })
  showCreateDialog.value = true
}

async function handleSubmit() {
  submitting.value = true
  try {
    if (editingSailing.value) {
      await axios.put(`/api/v1/admin/sailings/${editingSailing.value.id}`, {
        route_name: form.route_name,
        departure_port: form.departure_port,
        arrival_port: form.arrival_port,
        route_map_url: form.route_map_url || null,
      })
      ElMessage.success('航次更新成功')
    } else {
      await axios.post('/api/v1/admin/sailings', form)
      ElMessage.success('航次创建成功')
    }
    showCreateDialog.value = false
    editingSailing.value = null
    resetForm()
    loadData()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

function resetForm() {
  Object.assign(form, {
    cruise_ship_id: '', sailing_number: '', route_name: '',
    departure_date: '', return_date: '', departure_port: '', arrival_port: '', route_map_url: '',
  })
}

async function handlePorts(row) {
  currentSailingId.value = row.id
  try {
    const { data } = await axios.get(`/api/v1/admin/sailings/${row.id}/ports`)
    portsForm.value = (data.data || []).map(p => ({
      ...p,
      arrival_time: p.arrival_time,
      departure_time: p.departure_time,
    }))
  } catch (e) {
    portsForm.value = []
  }
  showPortsDialog.value = true
}

function addPort() {
  const nextOrder = portsForm.value.length + 1
  portsForm.value.push({
    port_order: nextOrder,
    port_name: '',
    port_code: null,
    country: '',
    arrival_time: '',
    departure_time: '',
    stay_hours: null,
    stop_type: 'port_day',
    timezone: null,
  })
}

async function savePorts() {
  submitting.value = true
  try {
    await axios.put(`/api/v1/admin/sailings/${currentSailingId.value}/ports`, portsForm.value)
    ElMessage.success('停靠港口保存成功')
    showPortsDialog.value = false
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

async function handleTransition(row, newStatus) {
  try {
    await ElMessageBox.confirm(`确定将航次 ${row.sailing_number} 状态变更为"${statusLabel(newStatus)}"？`, '确认')
    await axios.post(`/api/v1/admin/sailings/${row.id}/transition`, { status: newStatus })
    ElMessage.success('状态变更成功')
    loadData()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(e.response?.data?.message || '状态变更失败')
    }
  }
}

async function handleFromTemplate() {
  submitting.value = true
  try {
    const { data } = await axios.post('/api/v1/admin/sailings/from-template', templateForm)
    ElMessage.success(`成功生成 ${data.data?.created || 0} 个航次`)
    showTemplateDialog.value = false
    loadData()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '生成失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadShips()
  loadData()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
