<template>
  <div class="recommendation-management">
    <div class="page-header">
      <h2>推荐位管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon> 创建推荐位
      </el-button>
    </div>

    <!-- Filters -->
    <div class="filter-bar">
      <el-select v-model="filters.type" placeholder="推荐类型" clearable @change="loadRecommendations">
        <el-option label="产品推荐" value="product" />
        <el-option label="分类推荐" value="category" />
        <el-option label="活动推荐" value="activity" />
        <el-option label="智能推荐" value="smart" />
      </el-select>
      <el-select v-model="filters.status" placeholder="状态" clearable @change="loadRecommendations">
        <el-option label="启用" value="active" />
        <el-option label="停用" value="inactive" />
      </el-select>
    </div>

    <!-- Recommendation Table -->
    <el-table :data="recommendations" v-loading="loading" stripe>
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="name" label="名称" min-width="150" />
      <el-table-column prop="type" label="类型" width="120">
        <template #default="{ row }">
          <el-tag :type="typeTagType(row.type)">{{ typeLabel(row.type) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="关联内容" min-width="200">
        <template #default="{ row }">
          <span v-if="row.type === 'smart'">智能推荐算法</span>
          <span v-else-if="row.target_ids?.length">{{ row.target_ids.length }} 个项目</span>
          <span v-else class="text-muted">未关联</span>
        </template>
      </el-table-column>
      <el-table-column prop="max_items" label="最大展示数" width="110" />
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
          <el-button size="small" @click="editRecommendation(row)">编辑</el-button>
          <el-button size="small" :type="row.status === 'active' ? 'warning' : 'success'" @click="toggleStatus(row)">
            {{ row.status === 'active' ? '停用' : '启用' }}
          </el-button>
          <el-popconfirm title="确定删除此推荐位？" @confirm="deleteRecommendation(row.id)">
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
      @current-change="loadRecommendations"
    />

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="showCreateDialog" :title="editingRec ? '编辑推荐位' : '创建推荐位'" width="600px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" placeholder="推荐位名称" maxlength="200" />
        </el-form-item>
        <el-form-item label="推荐类型" prop="type">
          <el-select v-model="form.type" placeholder="选择推荐类型" @change="onTypeChange">
            <el-option label="产品推荐" value="product" />
            <el-option label="分类推荐" value="category" />
            <el-option label="活动推荐" value="activity" />
            <el-option label="智能推荐" value="smart" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.type !== 'smart'" label="关联内容" prop="target_ids">
          <el-select
            v-model="form.target_ids"
            multiple
            filterable
            remote
            :remote-method="searchTargets"
            placeholder="搜索并选择关联内容"
            :loading="searchLoading"
          >
            <el-option v-for="item in targetOptions" :key="item.id" :label="item.name" :value="item.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.type === 'smart'" label="智能推荐">
          <div class="smart-config">
            <el-alert type="info" :closable="false">
              智能推荐基于用户浏览历史和购买行为自动推荐相关产品
            </el-alert>
          </div>
        </el-form-item>
        <el-form-item label="最大展示数">
          <el-input-number v-model="form.max_items" :min="1" :max="20" />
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
import { ref, reactive, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const searchLoading = ref(false)
const showCreateDialog = ref(false)
const editingRec = ref(null)
const recommendations = ref([])
const targetOptions = ref([])
const formRef = ref(null)

const filters = reactive({ type: '', status: '' })
const pagination = reactive({ page: 1, pageSize: 20, total: 0 })
const form = reactive({
  name: '',
  type: 'product',
  target_ids: [],
  max_items: 6,
  sort_order: 0
})

const rules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  type: [{ required: true, message: '请选择类型', trigger: 'change' }]
}

const typeLabel = (type) => {
  const map = { product: '产品推荐', category: '分类推荐', activity: '活动推荐', smart: '智能推荐' }
  return map[type] || type
}

const typeTagType = (type) => {
  const map = { product: '', category: 'success', activity: 'warning', smart: 'info' }
  return map[type] || ''
}

const onTypeChange = () => {
  form.target_ids = []
  targetOptions.value = []
}

const searchTargets = async (query) => {
  if (!query) return
  searchLoading.value = true
  try {
    // Search based on type
    const endpoint = form.type === 'product' ? '/api/v1/products' : '/api/v1/categories'
    const { data } = await axios.get(endpoint, { params: { keyword: query, page_size: 20 } })
    targetOptions.value = data.data?.items || []
  } catch (e) {
    targetOptions.value = []
  } finally {
    searchLoading.value = false
  }
}

const loadRecommendations = async () => {
  loading.value = true
  try {
    const params = { page: pagination.page, page_size: pagination.pageSize }
    if (filters.type) params.type = filters.type
    if (filters.status) params.status = filters.status
    const { data } = await axios.get('/api/v1/marketing/recommendations', { params })
    recommendations.value = data.data.items || []
    pagination.total = data.data.total || 0
  } catch (e) {
    ElMessage.error('加载推荐位列表失败')
  } finally {
    loading.value = false
  }
}

const editRecommendation = (rec) => {
  editingRec.value = rec
  form.name = rec.name
  form.type = rec.type
  form.target_ids = rec.target_ids || []
  form.max_items = rec.max_items
  form.sort_order = rec.sort_order
  showCreateDialog.value = true
}

const closeDialog = () => {
  showCreateDialog.value = false
  editingRec.value = null
  form.name = ''
  form.type = 'product'
  form.target_ids = []
  form.max_items = 6
  form.sort_order = 0
}

const submitForm = async () => {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    const payload = { ...form }
    if (editingRec.value) {
      await axios.put(`/api/v1/marketing/recommendations/${editingRec.value.id}`, payload)
      ElMessage.success('推荐位更新成功')
    } else {
      await axios.post('/api/v1/marketing/recommendations', payload)
      ElMessage.success('推荐位创建成功')
    }
    closeDialog()
    loadRecommendations()
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

const toggleStatus = async (rec) => {
  try {
    const newStatus = rec.status === 'active' ? 'inactive' : 'active'
    await axios.put(`/api/v1/marketing/recommendations/${rec.id}`, { ...rec, status: newStatus })
    ElMessage.success('状态更新成功')
    loadRecommendations()
  } catch (e) {
    ElMessage.error('状态更新失败')
  }
}

const deleteRecommendation = async (id) => {
  try {
    await axios.delete(`/api/v1/marketing/recommendations/${id}`)
    ElMessage.success('推荐位已删除')
    loadRecommendations()
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

onMounted(loadRecommendations)
</script>

<style scoped>
.recommendation-management {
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
.smart-config {
  width: 100%;
}
.text-muted {
  color: #999;
}
</style>
