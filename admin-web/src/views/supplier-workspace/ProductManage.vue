<template>
  <div class="product-manage">
    <div class="page-header">
      <h2>产品管理</h2>
      <el-button type="primary" @click="goPublish">
        <el-icon><Plus /></el-icon>发布产品
      </el-button>
    </div>

    <!-- Filter bar -->
    <div class="filter-bar">
      <el-select v-model="filters.status" placeholder="审核状态" clearable @change="loadProducts">
        <el-option label="全部" value="" />
        <el-option label="待审核" value="pending" />
        <el-option label="已上架" value="active" />
        <el-option label="已下架" value="inactive" />
        <el-option label="变更待审" value="change_pending" />
        <el-option label="已驳回" value="rejected" />
      </el-select>
      <el-input
        v-model="filters.keyword"
        placeholder="产品名称/编号"
        clearable
        @keyup.enter="loadProducts"
        style="width: 260px"
      />
      <el-button type="primary" @click="loadProducts">搜索</el-button>
    </div>

    <!-- Loading state -->
    <div v-if="loading" class="state-container">
      <el-skeleton :rows="6" animated />
    </div>

    <!-- Empty state -->
    <div v-else-if="products.length === 0" class="state-container empty-state">
      <el-empty description="暂无产品">
        <el-button type="primary" @click="goPublish">发布第一个产品</el-button>
      </el-empty>
    </div>

    <!-- Product table -->
    <el-table v-else :data="products" stripe>
      <el-table-column prop="product_no" label="产品编号" width="180" />
      <el-table-column prop="product_name" label="产品名称" min-width="220" />
      <el-table-column prop="product_type" label="产品类型" width="120">
        <template #default="{ row }">
          {{ productTypeLabel(row.product_type) }}
        </template>
      </el-table-column>
      <el-table-column prop="days" label="行程天数" width="100" align="center" />
      <el-table-column prop="price" label="售价(元)" width="120" align="right">
        <template #default="{ row }">
          <span class="price">¥{{ row.price?.toFixed(2) || '-' }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="审核状态" width="120">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">
            {{ statusLabel(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="240" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="viewProduct(row)">查看</el-button>
          <el-button
            v-if="row.status === 'active' || row.status === 'inactive'"
            size="small"
            type="warning"
            @click="editProduct(row)"
          >
            编辑
          </el-button>
          <el-button
            v-if="row.status === 'active'"
            size="small"
            type="danger"
            @click="toggleProduct(row, 'inactive')"
          >
            下架
          </el-button>
          <el-button
            v-if="row.status === 'inactive'"
            size="small"
            type="success"
            @click="toggleProduct(row, 'active')"
          >
            上架
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Pagination -->
    <el-pagination
      v-if="pagination.total > 0"
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.pageSize"
      :total="pagination.total"
      layout="total, prev, pager, next"
      @current-change="loadProducts"
      class="pagination"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { supplierApi } from '@/api/supplier/request'

interface Product {
  id: number
  product_no: string
  product_name: string
  product_type: string
  days: number
  price: number
  status: string
  created_at: string
}

const router = useRouter()
const loading = ref(false)
const products = ref<Product[]>([])

const filters = reactive({
  status: '',
  keyword: '',
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

/**
 * Load products — backend automatically filters by supplier_id via RLS.
 * No need to pass supplier_id explicitly in the request.
 */
const loadProducts = async () => {
  loading.value = true
  try {
    const res = await supplierApi.get<{ items: Product[]; total: number }>('/products', {
      params: {
        status: filters.status || undefined,
        keyword: filters.keyword || undefined,
        page: pagination.page,
        pageSize: pagination.pageSize,
      },
    })
    products.value = res.items || []
    pagination.total = res.total || 0
  } catch (err: any) {
    ElMessage.error(err.message || '加载产品列表失败')
    products.value = []
  } finally {
    loading.value = false
  }
}

const goPublish = () => router.push('/supplier/products/publish')
const viewProduct = (row: Product) => router.push(`/supplier/products/edit/${row.id}`)
const editProduct = (row: Product) => router.push(`/supplier/products/edit/${row.id}`)

const toggleProduct = async (row: Product, newStatus: string) => {
  const action = newStatus === 'active' ? '上架' : '下架'
  await ElMessageBox.confirm(`确认${action}产品「${row.product_name}」？`, '确认操作')
  try {
    await supplierApi.put(`/products/${row.id}/status`, { status: newStatus })
    ElMessage.success(`已${action}`)
    loadProducts()
  } catch (err: any) {
    ElMessage.error(err.message || `${action}失败`)
  }
}

const productTypeLabel = (type: string) => {
  const map: Record<string, string> = { domestic_group: '国内跟团', outbound_group: '出境跟团' }
  return map[type] || type
}

const statusTagType = (status: string) => {
  const map: Record<string, string> = {
    pending: 'warning', active: 'success', inactive: 'info',
    change_pending: 'warning', rejected: 'danger',
  }
  return map[status] || 'info'
}

const statusLabel = (status: string) => {
  const map: Record<string, string> = {
    pending: '待审核', active: '已上架', inactive: '已下架',
    change_pending: '变更待审', rejected: '已驳回',
  }
  return map[status] || status
}

const formatTime = (s: string) => s ? new Date(s).toLocaleString() : '-'

onMounted(loadProducts)
</script>

<style scoped>
.product-manage { padding: 0; }
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.filter-bar { display: flex; gap: 12px; margin-bottom: 16px; }
.state-container { min-height: 300px; display: flex; align-items: center; justify-content: center; }
.price { color: #ef4444; font-weight: 600; }
.pagination { margin-top: 16px; justify-content: flex-end; }
</style>
