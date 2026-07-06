<template>
  <div class="campaign-management">
    <div class="page-header">
      <h2>专题活动页管理</h2>
      <el-button type="primary" @click="createPage">
        <el-icon><Plus /></el-icon> 创建专题页
      </el-button>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-select v-model="filters.status" placeholder="状态" clearable @change="loadPages">
        <el-option label="草稿" value="draft" />
        <el-option label="已发布" value="published" />
        <el-option label="已下线" value="offline" />
      </el-select>
    </div>

    <!-- Campaign Pages Table -->
    <el-table :data="pages" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="页面名称" min-width="180" />
      <el-table-column prop="slug" label="URL Slug" width="180">
        <template #default="{ row }">
          <span v-if="row.slug" class="slug-text">{{ row.slug }}</span>
          <span v-else class="text-muted">未设置</span>
        </template>
      </el-table-column>
      <el-table-column label="组件数" width="80">
        <template #default="{ row }">
          <el-tag>{{ row.components?.length || 0 }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="H5链接" width="200">
        <template #default="{ row }">
          <div v-if="row.h5_url" class="link-cell">
            <el-input :model-value="row.h5_url" size="small" readonly>
              <template #append>
                <el-button @click="copyLink(row.h5_url)">复制</el-button>
              </template>
            </el-input>
          </div>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="二维码" width="80">
        <template #default="{ row }">
          <el-image
            v-if="row.qr_code_url"
            :src="row.qr_code_url"
            :preview-src-list="[row.qr_code_url]"
            fit="cover"
            style="width: 40px; height: 40px;"
          />
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="发布时间" width="160">
        <template #default="{ row }">
          <span v-if="row.published_at">{{ formatDate(row.published_at) }}</span>
          <span v-else-if="row.publish_at" class="scheduled">定时: {{ formatDate(row.publish_at) }}</span>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="editPage(row)">
            <el-icon><Edit /></el-icon> 编辑
          </el-button>
          <el-button
            v-if="row.status === 'draft'"
            size="small"
            type="success"
            @click="publishPage(row)"
          >
            <el-icon><Promotion /></el-icon> 发布
          </el-button>
          <el-button
            v-if="row.status === 'published'"
            size="small"
            type="warning"
            @click="offlinePage(row)"
          >
            <el-icon><Download /></el-icon> 下线
          </el-button>
          <el-popconfirm title="确定删除此专题页？" @confirm="deletePage(row.id)">
            <template #reference>
              <el-button size="small" type="danger">
                <el-icon><Delete /></el-icon> 删除
              </el-button>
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
      @current-change="loadPages"
    />

    <!-- Publish Dialog -->
    <el-dialog v-model="showPublishDialog" title="发布专题页" width="400px">
      <el-form label-width="100px">
        <el-form-item label="发布时间">
          <el-radio-group v-model="publishType">
            <el-radio value="now">立即发布</el-radio>
            <el-radio value="scheduled">定时发布</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="publishType === 'scheduled'" label="定时时间">
          <el-date-picker
            v-model="publishTime"
            type="datetime"
            placeholder="选择发布时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ss+08:00"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPublishDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmPublish" :loading="publishing">确定发布</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, Edit, Promotion, Download, Delete } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const router = useRouter()
const loading = ref(false)
const publishing = ref(false)
const showPublishDialog = ref(false)
const publishType = ref('now')
const publishTime = ref(null)
const publishingPage = ref(null)
const pages = ref([])

const filters = reactive({ status: '' })
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })

const statusLabel = (status) => {
  const map = { draft: '草稿', published: '已发布', offline: '已下线' }
  return map[status] || status
}

const statusTagType = (status) => {
  const map = { draft: 'info', published: 'success', offline: 'warning' }
  return map[status] || ''
}

const formatDate = (dateStr) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

const copyLink = (url) => {
  navigator.clipboard.writeText(url)
  ElMessage.success('链接已复制')
}

const loadPages = async () => {
  loading.value = true
  try {
    const params = { page: pagination.page, page_size: pagination.pageSize }
    if (filters.status) params.status = filters.status
    const { data } = await axios.get('/api/v1/marketing/campaign-pages', { params })
    pages.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch (e) {
    ElMessage.error('加载专题页列表失败')
  } finally {
    loading.value = false
  }
}

const createPage = () => {
  router.push('/marketing/campaign-pages/new')
}

const editPage = (page) => {
  router.push(`/marketing/campaign-pages/${page.id}`)
}

const publishPage = (page) => {
  publishingPage.value = page
  publishType.value = 'now'
  publishTime.value = null
  showPublishDialog.value = true
}

const confirmPublish = async () => {
  publishing.value = true
  try {
    const payload = {}
    if (publishType.value === 'scheduled' && publishTime.value) {
      payload.publish_at = publishTime.value
    }
    const { data } = await axios.post(
      `/api/v1/marketing/campaign-pages/${publishingPage.value.id}/publish`,
      payload
    )
    ElMessage.success('发布成功')
    if (data.data?.h5_url) {
      ElMessage.info(`H5链接: ${data.data.h5_url}`)
    }
    showPublishDialog.value = false
    loadPages()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '发布失败')
  } finally {
    publishing.value = false
  }
}

const offlinePage = async (page) => {
  try {
    await axios.post(`/api/v1/marketing/campaign-pages/${page.id}/offline`)
    ElMessage.success('已下线')
    loadPages()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '下线失败')
  }
}

const deletePage = async (id) => {
  try {
    await axios.delete(`/api/v1/marketing/campaign-pages/${id}`)
    ElMessage.success('已删除')
    loadPages()
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

onMounted(loadPages)
</script>

<style scoped>
.campaign-management {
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
.slug-text {
  font-family: monospace;
  color: #666;
}
.text-muted {
  color: #999;
}
.scheduled {
  color: #e6a23c;
}
.link-cell {
  max-width: 200px;
}
</style>
