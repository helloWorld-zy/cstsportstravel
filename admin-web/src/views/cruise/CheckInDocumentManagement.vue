<template>
  <div class="checkin-doc-management">
    <el-card class="filter-card">
      <el-form :inline="true" :model="filterForm">
        <el-form-item label="邮轮船只">
          <el-select v-model="filterForm.cruise_ship_id" placeholder="选择船只" clearable>
            <el-option
              v-for="ship in shipOptions"
              :key="ship.id"
              :label="ship.name_cn"
              :value="ship.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchDocuments">查询</el-button>
          <el-button type="success" @click="showUploadDialog">上传新文档</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <el-table :data="documents" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="cruise_ship_id" label="船只ID" width="100" />
        <el-table-column label="船只名称" width="150">
          <template #default="{ row }">
            {{ getShipName(row.cruise_ship_id) }}
          </template>
        </el-table-column>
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
        <el-table-column prop="created_at" label="上传时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="previewDocument(row)">预览</el-button>
            <el-button size="small" @click="viewVersions(row)">版本历史</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        layout="total, prev, pager, next"
        @current-change="fetchDocuments"
      />
    </el-card>

    <!-- Upload Dialog -->
    <el-dialog v-model="uploadDialogVisible" title="上传值船文档" width="500px">
      <el-form :model="uploadForm" label-width="100px">
        <el-form-item label="邮轮船只" required>
          <el-select v-model="uploadForm.cruise_ship_id" placeholder="选择船只">
            <el-option
              v-for="ship in shipOptions"
              :key="ship.id"
              :label="ship.name_cn"
              :value="ship.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="文档文件" required>
          <el-upload
            :auto-upload="false"
            :limit="1"
            accept=".pdf,.txt"
            :on-change="handleFileChange"
          >
            <el-button type="primary">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">支持 PDF/TXT 格式，最大 20MB</div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="uploadDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitUpload" :loading="uploading">上传</el-button>
      </template>
    </el-dialog>

    <!-- Version History Dialog -->
    <el-dialog v-model="versionDialogVisible" title="版本历史" width="600px">
      <el-table :data="versions" stripe>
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
        <el-table-column prop="created_at" label="上传时间">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button size="small" @click="previewDocument(row)">预览</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'

interface CheckInDocument {
  id: number
  cruise_ship_id: number
  file_url: string
  file_size_bytes: number
  version: number
  is_current: boolean
  uploaded_by: number
  created_at: string
}

interface ShipOption {
  id: number
  name_cn: string
}

const loading = ref(false)
const uploading = ref(false)
const documents = ref<CheckInDocument[]>([])
const versions = ref<CheckInDocument[]>([])
const shipOptions = ref<ShipOption[]>([])
const uploadDialogVisible = ref(false)
const versionDialogVisible = ref(false)

const filterForm = ref({
  cruise_ship_id: undefined as number | undefined,
})

const uploadForm = ref({
  cruise_ship_id: undefined as number | undefined,
  file: null as File | null,
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

const fetchDocuments = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(pagination.value.page))
    params.append('page_size', String(pagination.value.pageSize))
    if (filterForm.value.cruise_ship_id) {
      params.append('cruise_ship_id', String(filterForm.value.cruise_ship_id))
    }
    const res = await fetch(`/api/v1/admin/checkin-documents?${params}`)
    const data = await res.json()
    if (data.code === 0) {
      documents.value = data.data.items || []
      pagination.value.total = data.data.total || 0
    }
  } catch (e) {
    ElMessage.error('获取文档列表失败')
  } finally {
    loading.value = false
  }
}

const showUploadDialog = () => {
  uploadForm.value = { cruise_ship_id: undefined, file: null }
  uploadDialogVisible.value = true
}

const handleFileChange = (file: any) => {
  uploadForm.value.file = file.raw
}

const submitUpload = async () => {
  if (!uploadForm.value.cruise_ship_id || !uploadForm.value.file) {
    ElMessage.warning('请选择船只和文件')
    return
  }
  uploading.value = true
  try {
    // In real implementation, upload file to storage first, then create document record
    const fileURL = `checkin-docs/${uploadForm.value.cruise_ship_id}/${uploadForm.value.file.name}`
    const res = await fetch('/api/v1/admin/checkin-documents', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        cruise_ship_id: uploadForm.value.cruise_ship_id,
        file_url: fileURL,
        file_size_bytes: uploadForm.value.file.size,
      }),
    })
    const data = await res.json()
    if (data.code === 0) {
      ElMessage.success('文档上传成功')
      uploadDialogVisible.value = false
      fetchDocuments()
    } else {
      ElMessage.error(data.message || '上传失败')
    }
  } catch (e) {
    ElMessage.error('上传失败')
  } finally {
    uploading.value = false
  }
}

const previewDocument = (doc: CheckInDocument) => {
  window.open(doc.file_url, '_blank')
}

const viewVersions = async (doc: CheckInDocument) => {
  try {
    const res = await fetch(`/api/v1/admin/checkin-documents/${doc.cruise_ship_id}/versions`)
    const data = await res.json()
    if (data.code === 0) {
      versions.value = data.data.items || []
      versionDialogVisible.value = true
    }
  } catch (e) {
    ElMessage.error('获取版本历史失败')
  }
}

const getShipName = (shipId: number) => {
  const ship = shipOptions.value.find(s => s.id === shipId)
  return ship?.name_cn || `船只#${shipId}`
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
  fetchDocuments()
  // Load ship options
  fetch('/api/v1/admin/cruise-ships?page_size=100')
    .then(res => res.json())
    .then(data => {
      if (data.code === 0) {
        shipOptions.value = data.data.items || []
      }
    })
})
</script>

<style scoped>
.checkin-doc-management {
  padding: 20px;
}
.filter-card {
  margin-bottom: 20px;
}
.table-card {
  margin-bottom: 20px;
}
</style>
