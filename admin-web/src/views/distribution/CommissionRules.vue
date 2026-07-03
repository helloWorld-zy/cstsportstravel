<template>
  <div class="commission-rules">
    <!-- Global Rules -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>全局佣金规则</span>
          <el-button type="primary" @click="saveGlobalRules" :loading="saving">保存</el-button>
        </div>
      </template>
      <el-form :model="globalRules" label-width="140px">
        <el-form-item label="一级佣金比例(%)">
          <el-input-number v-model="globalRules.level1_rate" :min="0.1" :max="50" :precision="1" :step="0.5" />
          <span class="form-hint">直接推广者获得，范围 0.1%-50%</span>
        </el-form-item>
        <el-form-item label="二级佣金比例(%)">
          <el-input-number v-model="globalRules.level2_rate" :min="0.1" :max="30" :precision="1" :step="0.5" />
          <span class="form-hint">上级分销商获得，范围 0.1%-30%，须≤一级比例</span>
        </el-form-item>
        <el-form-item label="单笔佣金上限">
          <span>实付金额的50%</span>
        </el-form-item>
        <el-form-item label="T+N冻结期(天)">
          <div class="freeze-config">
            <el-input-number v-model="globalRules.freeze_days_domestic" :min="1" :max="30" />
            <span class="form-hint">境内游</span>
            <el-input-number v-model="globalRules.freeze_days_outbound" :min="1" :max="30" />
            <span class="form-hint">出境游</span>
            <el-input-number v-model="globalRules.freeze_days_cruise" :min="1" :max="30" />
            <span class="form-hint">邮轮游</span>
          </div>
        </el-form-item>
        <el-form-item label="最低提现金额(元)">
          <el-input-number v-model="globalRules.min_withdrawal" :min="1" :max="10000" :step="100" />
        </el-form-item>
        <el-form-item label="单日提现上限(元)">
          <el-input-number v-model="globalRules.daily_withdrawal_limit" :min="1000" :max="1000000" :step="10000" />
        </el-form-item>
        <el-form-item label="自动结算开关">
          <el-switch v-model="globalRules.auto_settle" />
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Category Rules -->
    <el-card style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>品类级佣金规则</span>
          <el-button type="primary" @click="showAddCategoryRule = true">
            <el-icon><Plus /></el-icon> 添加规则
          </el-button>
        </div>
      </template>
      <el-table :data="categoryRules" stripe>
        <el-table-column prop="category_name" label="品类" width="150" />
        <el-table-column label="一级佣金(%)" width="120" align="right">
          <template #default="{ row }">{{ row.level1_rate }}%</template>
        </el-table-column>
        <el-table-column label="二级佣金(%)" width="120" align="right">
          <template #default="{ row }">{{ row.level2_rate }}%</template>
        </el-table-column>
        <el-table-column prop="effective_from" label="生效时间" width="120">
          <template #default="{ row }">{{ formatDate(row.effective_from) }}</template>
        </el-table-column>
        <el-table-column prop="effective_to" label="失效时间" width="120">
          <template #default="{ row }">{{ formatDate(row.effective_to) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'">{{ row.status === 'active' ? '生效中' : '已失效' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button size="small" @click="editCategoryRule(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="deleteCategoryRule(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Product Rules -->
    <el-card style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>产品级佣金规则</span>
          <el-button type="primary" @click="showAddProductRule = true">
            <el-icon><Plus /></el-icon> 添加规则
          </el-button>
        </div>
      </template>
      <el-table :data="productRules" stripe>
        <el-table-column prop="product_name" label="产品" min-width="200" show-overflow-tooltip />
        <el-table-column label="一级佣金(%)" width="120" align="right">
          <template #default="{ row }">{{ row.level1_rate }}%</template>
        </el-table-column>
        <el-table-column label="二级佣金(%)" width="120" align="right">
          <template #default="{ row }">{{ row.level2_rate }}%</template>
        </el-table-column>
        <el-table-column prop="effective_from" label="生效时间" width="120">
          <template #default="{ row }">{{ formatDate(row.effective_from) }}</template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'">{{ row.status === 'active' ? '生效中' : '已失效' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button size="small" @click="editProductRule(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="deleteProductRule(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Change Log -->
    <el-card style="margin-top: 20px;">
      <template #header><span>变更日志</span></template>
      <el-table :data="changeLogs" stripe v-loading="loadingLogs">
        <el-table-column prop="created_at" label="时间" width="180">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column prop="operator" label="操作人" width="120" />
        <el-table-column prop="scope" label="规则范围" width="120" />
        <el-table-column prop="description" label="变更内容" min-width="300" />
      </el-table>
    </el-card>

    <!-- Add/Edit Category Rule Dialog -->
    <el-dialog v-model="showAddCategoryRule" title="品类佣金规则" width="500px">
      <el-form :model="categoryForm" label-width="120px">
        <el-form-item label="品类" required>
          <el-select v-model="categoryForm.category_id" placeholder="选择品类" style="width: 100%;">
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="一级佣金(%)" required>
          <el-input-number v-model="categoryForm.level1_rate" :min="0.1" :max="50" :precision="1" />
        </el-form-item>
        <el-form-item label="二级佣金(%)" required>
          <el-input-number v-model="categoryForm.level2_rate" :min="0.1" :max="30" :precision="1" />
        </el-form-item>
        <el-form-item label="生效时间">
          <el-date-picker v-model="categoryForm.effective_range" type="daterange" range-separator="至" start-placeholder="开始" end-placeholder="结束" value-format="YYYY-MM-DD" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddCategoryRule = false">取消</el-button>
        <el-button type="primary" @click="saveCategoryRule">保存</el-button>
      </template>
    </el-dialog>

    <!-- Add/Edit Product Rule Dialog -->
    <el-dialog v-model="showAddProductRule" title="产品佣金规则" width="500px">
      <el-form :model="productForm" label-width="120px">
        <el-form-item label="产品" required>
          <el-input v-model="productForm.product_search" placeholder="搜索产品名称/编号" />
        </el-form-item>
        <el-form-item label="一级佣金(%)" required>
          <el-input-number v-model="productForm.level1_rate" :min="0.1" :max="50" :precision="1" />
        </el-form-item>
        <el-form-item label="二级佣金(%)" required>
          <el-input-number v-model="productForm.level2_rate" :min="0.1" :max="30" :precision="1" />
        </el-form-item>
        <el-form-item label="生效时间">
          <el-date-picker v-model="productForm.effective_range" type="daterange" range-separator="至" start-placeholder="开始" end-placeholder="结束" value-format="YYYY-MM-DD" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddProductRule = false">取消</el-button>
        <el-button type="primary" @click="saveProductRule">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api/request'
import dayjs from 'dayjs'

const saving = ref(false)
const loadingLogs = ref(false)
const globalRules = reactive({
  level1_rate: 15, level2_rate: 8,
  freeze_days_domestic: 7, freeze_days_outbound: 15, freeze_days_cruise: 15,
  min_withdrawal: 100, daily_withdrawal_limit: 500000, auto_settle: true,
})
const categoryRules = ref<any[]>([])
const productRules = ref<any[]>([])
const changeLogs = ref<any[]>([])
const categories = ref<any[]>([])
const showAddCategoryRule = ref(false)
const showAddProductRule = ref(false)
const categoryForm = reactive({ category_id: '', level1_rate: 15, level2_rate: 8, effective_range: null as any })
const productForm = reactive({ product_search: '', product_id: '', level1_rate: 15, level2_rate: 8, effective_range: null as any })

function formatDate(d: string | null): string { return d ? dayjs(d).format('YYYY-MM-DD') : '--' }
function formatTime(t: string | null): string { return t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '--' }

async function saveGlobalRules() {
  saving.value = true
  try {
    await adminApi.put('/admin/distribution/rules/global', globalRules)
    ElMessage.success('全局规则已保存')
  } catch (err: any) {
    ElMessage.error(err.message || '保存失败')
  } finally {
    saving.value = false
  }
}

function editCategoryRule(row: any) {
  Object.assign(categoryForm, { category_id: row.category_id, level1_rate: row.level1_rate, level2_rate: row.level2_rate, effective_range: [row.effective_from, row.effective_to] })
  showAddCategoryRule.value = true
}

async function saveCategoryRule() {
  try {
    await adminApi.post('/admin/distribution/rules/category', categoryForm)
    ElMessage.success('品类规则已保存')
    showAddCategoryRule.value = false
    loadCategoryRules()
  } catch (err: any) {
    ElMessage.error(err.message || '保存失败')
  }
}

async function deleteCategoryRule(row: any) {
  try {
    await ElMessageBox.confirm('确认删除该品类佣金规则？', '确认删除')
    await adminApi.del(`/admin/distribution/rules/category/${row.id}`)
    ElMessage.success('已删除')
    loadCategoryRules()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '删除失败')
  }
}

function editProductRule(row: any) {
  Object.assign(productForm, { product_id: row.product_id, product_search: row.product_name, level1_rate: row.level1_rate, level2_rate: row.level2_rate, effective_range: [row.effective_from, row.effective_to] })
  showAddProductRule.value = true
}

async function saveProductRule() {
  try {
    await adminApi.post('/admin/distribution/rules/product', productForm)
    ElMessage.success('产品规则已保存')
    showAddProductRule.value = false
    loadProductRules()
  } catch (err: any) {
    ElMessage.error(err.message || '保存失败')
  }
}

async function deleteProductRule(row: any) {
  try {
    await ElMessageBox.confirm('确认删除该产品佣金规则？', '确认删除')
    await adminApi.del(`/admin/distribution/rules/product/${row.id}`)
    ElMessage.success('已删除')
    loadProductRules()
  } catch (err: any) {
    if (err !== 'cancel') ElMessage.error(err.message || '删除失败')
  }
}

async function loadGlobalRules() {
  try {
    const res = await adminApi.get<any>('/admin/distribution/rules/global')
    if (res) Object.assign(globalRules, res)
  } catch (err) { console.error(err) }
}
async function loadCategoryRules() {
  try { categoryRules.value = await adminApi.get<any[]>('/admin/distribution/rules/category') || [] } catch (err) { console.error(err) }
}
async function loadProductRules() {
  try { productRules.value = await adminApi.get<any[]>('/admin/distribution/rules/product') || [] } catch (err) { console.error(err) }
}
async function loadChangeLogs() {
  loadingLogs.value = true
  try { changeLogs.value = await adminApi.get<any[]>('/admin/distribution/rules/change-logs') || [] } catch (err) { console.error(err) }
  loadingLogs.value = false
}

onMounted(() => {
  loadGlobalRules()
  loadCategoryRules()
  loadProductRules()
  loadChangeLogs()
})
</script>

<style scoped>
.commission-rules { display: flex; flex-direction: column; }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.form-hint { font-size: 12px; color: #909399; margin-left: 12px; }
.freeze-config { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
</style>
