<template>
  <div class="ship-ticket-management">
    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="航次">
          <el-select v-model="filterForm.sailing_id" placeholder="选择航次" clearable>
            <el-option
              v-for="s in sailingOptions"
              :key="s.id"
              :label="`${s.sailing_number} - ${s.route_name}`"
              :value="s.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchTickets">查询</el-button>
          <el-button type="warning" @click="fetchPending">查看待上传</el-button>
          <el-button type="success" @click="showSingleUpload">单条上传</el-button>
          <el-button type="info" @click="showBatchUpload">批量上传</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Pending orders section -->
    <el-card v-if="pendingOrders.length > 0" class="pending-card">
      <template #header>
        <span>待上传船票的订单 ({{ pendingOrders.length }})</span>
      </template>
      <el-tag v-for="orderId in pendingOrders" :key="orderId" class="pending-tag" @click="showSingleUploadForOrder(orderId)">
        订单 #{{ orderId }}
      </el-tag>
    </el-card>

    <el-card class="table-card">
      <el-table :data="tickets" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="order_id" label="订单ID" width="100" />
        <el-table-column prop="cabin_room_id" label="舱房ID" width="100" />
        <el-table-column prop="version" label="版本" width="80" />
        <el-table-column label="文件大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.file_size_bytes) }}
          </template>
        </el-table-column>
        <el-table-column prop="is_current" label="当前版本" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_current ? 'success' : 'info'">
              {{ row.is_current ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="下载状态" width="120">
          <template #default="{ row }">
            <el-tag :type="row.download_time ? 'success' : 'warning'">
              {{ row.download_time ? '已下载' : '未下载' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="download_time" label="下载时间" width="180">
          <template #default="{ row }">
            {{ row.download_time ? formatDate(row.download_time) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="上传时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        layout="total, prev, pager, next"
        @current-change="fetchTickets"
      />
    </el-card>

    <!-- Single Upload Dialog -->
    <el-dialog v-model="singleUploadVisible" title="上传船票" width="500px">
      <el-form :model="singleForm" label-width="100px">
        <el-form-item label="订单ID" required>
          <el-input v-model.number="singleForm.order_id" placeholder="输入订单ID" />
        </el-form-item>
        <el-form-item label="舱房ID">
          <el-input v-model.number="singleForm.cabin_room_id" placeholder="输入舱房ID（可选）" />
        </el-form-item>
        <el-form-item label="船票文件" required>
          <el-upload
            :auto-upload="false"
            :limit="1"
            accept=".pdf"
            :on-change="handleSingleFileChange"
          >
            <el-button type="primary">选择PDF文件</el-button>
            <template #tip>
              <div class="el-upload__tip">支持 PDF 格式，最大 10MB</div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="singleUploadVisible = false">取消</el-button>
        <el-button type="primary" @click="submitSingleUpload" :loading="uploading">上传</el-button>
      </template>
    </el-dialog>

    <!-- Batch Upload Dialog -->
    <el-dialog v-model="batchUploadVisible" title="批量上传船票" width="500px">
      <el-alert type="info" :closable="false" style="margin-bottom: 16px">
        <p>ZIP文件须包含：</p>
        <ul>
          <li>Excel模板（.xlsx）：含 order_id, cabin_room_id, file_name 列</li>
          <li>船票PDF文件：文件名与模板中 file_name 列对应</li>
        </ul>
      </el-alert>
      <el-form label-width="100px">
        <el-form-item label="ZIP文件" required>
          <el-upload
            :auto-upload="false"
            :limit="1"
            accept=".zip"
            :on-change="handleBatchFileChange"
          >
            <el-button type="primary">选择ZIP文件</el-button>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchUploadVisible = false">取消</el-button>
        <el-button type="primary" @click="submitBatchUpload" :loading="uploading">上传</el-button>
      </template>
    </el-dialog>

    <!-- Batch Result Dialog -->
    <el-dialog v-model="batchResultVisible" title="批量上传结果" width="600px">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="总文件数">{{ batchResult?.total_files }}</el-descriptions-item>
        <el-descriptions-item label="成功">{{ batchResult?.success }}</el-descriptions-item>
        <el-descriptions-item label="失败">{{ batchResult?.failed }}</el-descriptions-item>
      </el-descriptions>
      <el-table v-if="batchResult?.results?.length" :data="batchResult.results" style="margin-top: 16px">
        <el-table-column prop="order_id" label="订单ID" width="100" />
        <el-table-column prop="success" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.success ? 'success' : 'danger'">
              {{ row.success ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="error" label="错误信息" />
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'

interface ShipTicket {
  id: number
  order_id: number
  cabin_room_id: number | null
  file_url: string
  file_size_bytes: number
  version: number
  is_current: boolean
  download_time: string | null
  created_at: string
}

interface BatchResult {
  total_files: number
  success: number
  failed: number
  results: Array<{ order_id: number; success: boolean; error?: string }>
}

const loading = ref(false)
const uploading = ref(false)
const tickets = ref<ShipTicket[]>([])
const pendingOrders = ref<number[]>([])
const sailingOptions = ref<any[]>([])
const singleUploadVisible = ref(false)
const batchUploadVisible = ref(false)
const batchResultVisible = ref(false)
const batchResult = ref<BatchResult | null>(null)

const filterForm = ref({ sailing_id: undefined as number | undefined })
const singleForm = ref({ order_id: 0, cabin_room_id: undefined as number | undefined, file: null as File | null })
const batchFile = ref<File | null>(null)

const pagination = ref({ page: 1, pageSize: 20, total: 0 })

const fetchTickets = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(pagination.value.page))
    params.append('page_size', String(pagination.value.pageSize))
    const res = await fetch(`/api/v1/admin/ship-tickets?${params}`)
    const data = await res.json()
    if (data.code === 0) {
      tickets.value = data.data.items || []
      pagination.value.total = data.data.total || 0
    }
  } catch (e) {
    ElMessage.error('获取船票列表失败')
  } finally {
    loading.value = false
  }
}

const fetchPending = async () => {
  if (!filterForm.value.sailing_id) {
    ElMessage.warning('请先选择航次')
    return
  }
  try {
    const res = await fetch(`/api/v1/admin/ship-tickets/pending?sailing_id=${filterForm.value.sailing_id}`)
    const data = await res.json()
    if (data.code === 0) {
      pendingOrders.value = data.data.order_ids || []
      ElMessage.info(`共 ${pendingOrders.value.length} 个订单待上传船票`)
    }
  } catch (e) {
    ElMessage.error('获取待上传列表失败')
  }
}

const showSingleUpload = () => {
  singleForm.value = { order_id: 0, cabin_room_id: undefined, file: null }
  singleUploadVisible.value = true
}

const showSingleUploadForOrder = (orderId: number) => {
  singleForm.value = { order_id: orderId, cabin_room_id: undefined, file: null }
  singleUploadVisible.value = true
}

const handleSingleFileChange = (file: any) => {
  singleForm.value.file = file.raw
}

const submitSingleUpload = async () => {
  if (!singleForm.value.order_id || !singleForm.value.file) {
    ElMessage.warning('请填写订单ID并选择文件')
    return
  }
  uploading.value = true
  try {
    const fileURL = `tickets/${singleForm.value.order_id}/${singleForm.value.file.name}`
    const res = await fetch('/api/v1/admin/ship-tickets', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        order_id: singleForm.value.order_id,
        cabin_room_id: singleForm.value.cabin_room_id,
        file_url: fileURL,
        file_size_bytes: singleForm.value.file.size,
      }),
    })
    const data = await res.json()
    if (data.code === 0) {
      ElMessage.success('船票上传成功')
      singleUploadVisible.value = false
      fetchTickets()
    } else {
      ElMessage.error(data.message || '上传失败')
    }
  } catch (e) {
    ElMessage.error('上传失败')
  } finally {
    uploading.value = false
  }
}

const showBatchUpload = () => {
  batchFile.value = null
  batchUploadVisible.value = true
}

const handleBatchFileChange = (file: any) => {
  batchFile.value = file.raw
}

const submitBatchUpload = async () => {
  if (!batchFile.value) {
    ElMessage.warning('请选择ZIP文件')
    return
  }
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('file', batchFile.value)
    const res = await fetch('/api/v1/admin/ship-tickets/batch', {
      method: 'POST',
      body: formData,
    })
    const data = await res.json()
    if (data.code === 0) {
      batchResult.value = data.data
      batchUploadVisible.value = false
      batchResultVisible.value = true
      fetchTickets()
    } else {
      ElMessage.error(data.message || '批量上传失败')
    }
  } catch (e) {
    ElMessage.error('批量上传失败')
  } finally {
    uploading.value = false
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

onMounted(() => {
  fetchTickets()
  fetch('/api/v1/admin/sailings?page_size=100')
    .then(res => res.json())
    .then(data => {
      if (data.code === 0) {
        sailingOptions.value = data.data.items || []
      }
    })
})
</script>

<style scoped>
.ship-ticket-management {
  padding: 20px;
}
.filter-card, .pending-card, .table-card {
  margin-bottom: 20px;
}
.pending-tag {
  margin: 4px;
  cursor: pointer;
}
</style>
