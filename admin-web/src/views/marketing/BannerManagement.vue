<template>
  <div class="banner-management">
    <div class="page-header">
      <h2>Banner管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon> 创建Banner
      </el-button>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-select v-model="filters.position" placeholder="位置" clearable @change="loadBanners">
        <el-option label="首页顶部" value="home_top" />
        <el-option label="分类页" value="category" />
        <el-option label="频道页" value="channel" />
      </el-select>
      <el-select v-model="filters.status" placeholder="状态" clearable @change="loadBanners">
        <el-option label="启用" value="active" />
        <el-option label="停用" value="inactive" />
      </el-select>
    </div>

    <!-- Banner Table with Drag Sort -->
    <el-table :data="banners" v-loading="loading" stripe row-key="id">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column label="图片" width="120">
        <template #default="{ row }">
          <el-image :src="row.image_url" :preview-src-list="[row.image_url]" fit="cover" style="width: 80px; height: 45px; border-radius: 4px;" />
        </template>
      </el-table-column>
      <el-table-column prop="title" label="标题" min-width="150" />
      <el-table-column prop="position" label="位置" width="100">
        <template #default="{ row }">
          <el-tag>{{ positionLabel(row.position) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="展示时间" min-width="200">
        <template #default="{ row }">
          <span v-if="row.start_time || row.end_time">
            {{ row.start_time ? formatDate(row.start_time) : '不限' }} ~ {{ row.end_time ? formatDate(row.end_time) : '不限' }}
          </span>
          <span v-else class="text-muted">不限</span>
        </template>
      </el-table-column>
      <el-table-column prop="sort_order" label="排序" width="80" />
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 'active' ? 'success' : 'info'">
            {{ row.status === 'active' ? '启用' : '停用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="editBanner(row)">编辑</el-button>
          <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" @click="toggleStatus(row)">
            {{ row.status === 'active' ? '停用' : '启用' }}
          </el-button>
          <el-popconfirm title="确定删除此Banner？" @confirm="deleteBanner(row.id)">
            <template #reference>
              <el-button size="small" type="danger">删除</el-button>
            </template>
          </el-popconfirm>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <el-pagination
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.pageSize"
      :total="pagination.total"
      layout="total, prev, pager, next"
      @current-change="loadBanners"
    />

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="showCreateDialog" :title="editingBanner ? '编辑Banner' : '创建Banner'" width="600px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="位置" prop="position">
          <el-select v-model="form.position" placeholder="选择展示位置">
            <el-option label="首页顶部" value="home_top" />
            <el-option label="分类页" value="category" />
            <el-option label="频道页" value="channel" />
          </el-select>
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="Banner标题" maxlength="200" />
        </el-form-item>
        <el-form-item label="图片" prop="image_url">
          <el-upload
            class="banner-uploader"
            :action="uploadUrl"
            :headers="uploadHeaders"
            :show-file-list="false"
            :on-success="handleUploadSuccess"
            :before-upload="beforeUpload"
          >
            <el-image v-if="form.image_url" :src="form.image_url" fit="cover" style="width: 300px; height: 120px;" />
            <el-icon v-else class="upload-icon"><Plus /></el-icon>
          </el-upload>
          <div class="upload-tip">建议尺寸: 1920x480, 支持 JPG/PNG, 最大 2MB</div>
        </el-form-item>
        <el-form-item label="跳转链接">
          <el-input v-model="form.link_url" placeholder="点击跳转的URL" />
        </el-form-item>
        <el-form-item label="展示时间">
          <el-date-picker
            v-model="form.timeRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ss+08:00"
          />
        </el-form-item>
        <el-form-item label="排序号">
          <el-input-number v-model="form.sort_order" :min="0" :max="9999" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="closeDialog">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const showCreateDialog = ref(false)
const editingBanner = ref(null)
const banners = ref([])
const formRef = ref(null)

const filters = reactive({
  position: '',
  status: ''
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

const form = reactive({
  position: 'home_top',
  title: '',
  image_url: '',
  link_url: '',
  timeRange: null,
  sort_order: 0
})

const rules = {
  position: [{ required: true, message: '请选择位置', trigger: 'change' }],
  image_url: [{ required: true, message: '请上传图片', trigger: 'change' }]
}

const uploadUrl = '/api/v1/upload/image'
const uploadHeaders = computed(() => ({
  Authorization: `Bearer ${localStorage.getItem('token')}`
}))

const positionLabel = (pos) => {
  const map = { home_top: '首页顶部', category: '分类页', channel: '频道页' }
  return map[pos] || pos
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

const loadBanners = async () => {
  loading.value = true
  try {
    const params = { page: pagination.page, page_size: pagination.pageSize }
    if (filters.position) params.position = filters.position
    if (filters.status) params.status = filters.status
    const { data } = await axios.get('/api/v1/marketing/banners', { params })
    banners.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch (e) {
    ElMessage.error('加载Banner列表失败')
  } finally {
    loading.value = false
  }
}

const editBanner = (banner) => {
  editingBanner.value = banner
  form.position = banner.position
  form.title = banner.title
  form.image_url = banner.image_url
  form.link_url = banner.link_url
  form.sort_order = banner.sort_order
  form.timeRange = banner.start_time && banner.end_time ? [banner.start_time, banner.end_time] : null
  showCreateDialog.value = true
}

const closeDialog = () => {
  showCreateDialog.value = false
  editingBanner.value = null
  form.position = 'home_top'
  form.title = ''
  form.image_url = ''
  form.link_url = ''
  form.timeRange = null
  form.sort_order = 0
}

const submitForm = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    const payload = {
      position: form.position,
      title: form.title,
      image_url: form.image_url,
      link_url: form.link_url,
      sort_order: form.sort_order,
      start_time: form.timeRange?.[0] || null,
      end_time: form.timeRange?.[1] || null
    }

    if (editingBanner.value) {
      await axios.put(`/api/v1/marketing/banners/${editingBanner.value.id}`, payload)
      ElMessage.success('Banner更新成功')
    } else {
      await axios.post('/api/v1/marketing/banners', payload)
      ElMessage.success('Banner创建成功')
    }
    closeDialog()
    loadBanners()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

const toggleStatus = async (banner) => {
  try {
    const newStatus = banner.status === 'active' ? 'inactive' : 'active'
    await axios.put(`/api/v1/marketing/banners/${banner.id}`, { ...banner, status: newStatus })
    ElMessage.success('状态更新成功')
    loadBanners()
  } catch (e) {
    ElMessage.error('状态更新失败')
  }
}

const deleteBanner = async (id) => {
  try {
    await axios.delete(`/api/v1/marketing/banners/${id}`)
    ElMessage.success('Banner已删除')
    loadBanners()
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

const handleUploadSuccess = (response) => {
  form.image_url = response.data?.url || ''
  ElMessage.success('图片上传成功')
}

const beforeUpload = (file) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2
  if (!isImage) ElMessage.error('只能上传图片文件')
  if (!isLt2M) ElMessage.error('图片大小不能超过 2MB')
  return isImage && isLt2M
}

onMounted(loadBanners)
</script>

<style scoped>
.banner-management {
  padding: 20px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}
.banner-uploader {
  width: 300px;
}
.upload-icon {
  width: 300px;
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  font-size: 28px;
  color: #999;
}
.upload-tip {
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}
.text-muted {
  color: #999;
}
</style>
