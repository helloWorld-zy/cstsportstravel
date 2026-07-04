<template>
  <div class="cabin-category-management">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>舱房类型管理</span>
          <div>
            <el-select v-model="selectedShipId" placeholder="选择船只" filterable @change="loadData" style="margin-right: 12px">
              <el-option v-for="ship in ships" :key="ship.id" :label="ship.name_cn" :value="ship.id" />
            </el-select>
            <el-button type="primary" :disabled="!selectedShipId" @click="showCreateDialog = true">新建舱房类型</el-button>
          </div>
        </div>
      </template>

      <!-- Card View by Main Type -->
      <div v-if="groupedCategories.length" class="category-cards">
        <el-card v-for="group in groupedCategories" :key="group.code" class="type-card" shadow="hover">
          <template #header>
            <div class="type-header">
              <span class="type-name">{{ group.name_cn }} ({{ group.code }})</span>
              <el-tag size="small">{{ group.sub_types.length }} 个子类型</el-tag>
            </div>
          </template>
          <div class="sub-type-list">
            <div v-for="st in group.sub_types" :key="st.id" class="sub-type-item">
              <div class="sub-type-info">
                <div class="sub-type-name">
                  {{ st.sub_type_name_cn || st.name_cn }}
                  <el-tag v-if="st.sub_type_code" size="small" type="info" style="margin-left: 4px">{{ st.sub_type_code }}</el-tag>
                </div>
                <div class="sub-type-details">
                  <span>{{ st.min_area_sqm }}-{{ st.max_area_sqm }}m²</span>
                  <span>·</span>
                  <span>最多{{ st.max_occupancy }}人</span>
                  <span>·</span>
                  <span>{{ viewLabel(st.view_type) }}</span>
                  <span v-if="st.has_balcony">· 有阳台</span>
                  <span v-if="st.price_modifier">· 修正系数{{ st.price_modifier }}</span>
                </div>
              </div>
              <div class="sub-type-actions">
                <el-button size="small" @click="handleEdit(st)">编辑</el-button>
                <el-button size="small" type="danger" @click="handleDelete(st)">删除</el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      <el-empty v-else-if="!loading && selectedShipId" description="暂无舱房类型" />
      <el-empty v-else-if="!selectedShipId" description="请先选择一艘船只" />
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="showCreateDialog" :title="editingId ? '编辑舱房类型' : '新建舱房类型'" width="800px">
      <el-form :model="formData" label-width="110px" :rules="rules" ref="formRef">
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="主类型" prop="code">
              <el-select v-model="formData.code" placeholder="选择主类型">
                <el-option label="内舱房(INT)" value="INT" />
                <el-option label="海景房(OCV)" value="OCV" />
                <el-option label="阳台房(BAL)" value="BAL" />
                <el-option label="套房(SUI)" value="SUI" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="子类型代码">
              <el-input v-model="formData.sub_type_code" placeholder="如 IC, IP, BC" maxlength="5" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="景观类型" prop="view_type">
              <el-select v-model="formData.view_type">
                <el-option label="无窗(none)" value="none" />
                <el-option label="海景窗(window)" value="window" />
                <el-option label="阳台(balcony)" value="balcony" />
                <el-option label="全景(panoramic)" value="panoramic" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="中文名称" prop="name_cn">
              <el-input v-model="formData.name_cn" placeholder="内舱房" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="英文名称" prop="name_en">
              <el-input v-model="formData.name_en" placeholder="Interior" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="子类型中文名">
              <el-input v-model="formData.sub_type_name_cn" placeholder="标准内舱房" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="最小面积(m²)" prop="min_area_sqm">
              <el-input-number v-model="formData.min_area_sqm" :min="1" :precision="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="最大面积(m²)" prop="max_area_sqm">
              <el-input-number v-model="formData.max_area_sqm" :min="1" :precision="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="最大入住人数" prop="max_occupancy">
              <el-input-number v-model="formData.max_occupancy" :min="1" :max="4" style="width:100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="有阳台">
              <el-switch v-model="formData.has_balcony" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="阳台面积(m²)">
              <el-input-number v-model="formData.balcony_area_sqm" :min="0" :precision="1" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="价格修正系数">
              <el-input-number v-model="formData.price_modifier" :min="0.1" :max="2" :precision="3" :step="0.05" style="width:100%" />
              <div class="form-hint">0.85 = -15%, 1.0 = 原价</div>
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="有遮挡">
              <el-switch v-model="formData.has_obstruction" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="遮挡类型">
              <el-select v-model="formData.obstruction_type" clearable>
                <el-option label="完全无遮挡" value="完全无遮挡" />
                <el-option label="部分遮挡" value="部分遮挡" />
                <el-option label="显著遮挡" value="显著遮挡" />
                <el-option label="封闭式阳台" value="封闭式阳台" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="无障碍房型">
              <el-switch v-model="formData.is_accessible" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-divider content-position="left">床型配置</el-divider>
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="床型">
              <el-select v-model="bedConfig.type">
                <el-option label="大床(king)" value="king" />
                <el-option label="大床(queen)" value="queen" />
                <el-option label="双床(twin)" value="twin" />
                <el-option label="沙发床(sofa)" value="sofa" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="数量">
              <el-input-number v-model="bedConfig.count" :min="1" :max="4" style="width:100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="可转换">
              <el-switch v-model="bedConfig.convertible" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance } from 'element-plus'
import request from '@/utils/request'

interface CabinCategory {
  id: number
  cruise_ship_id: number
  code: string
  sub_type_code?: string
  sub_type_name_cn?: string
  sub_type_name_en?: string
  name_cn: string
  name_en: string
  min_area_sqm: number
  max_area_sqm: number
  has_balcony: boolean
  balcony_area_sqm?: number
  has_obstruction?: boolean
  obstruction_type?: string
  max_occupancy: number
  bed_config: any
  facilities: any
  view_type: string
  is_accessible?: boolean
  price_modifier?: number
}

const loading = ref(false)
const submitting = ref(false)
const showCreateDialog = ref(false)
const editingId = ref<number | null>(null)
const selectedShipId = ref<number | null>(null)
const categories = ref<CabinCategory[]>([])
const ships = ref<any[]>([])
const formRef = ref<FormInstance>()

const bedConfig = reactive({ type: 'king', count: 1, convertible: false })

const formData = reactive({
  code: 'INT',
  sub_type_code: '',
  sub_type_name_cn: '',
  sub_type_name_en: '',
  name_cn: '',
  name_en: '',
  min_area_sqm: 15,
  max_area_sqm: 20,
  has_balcony: false,
  balcony_area_sqm: 0,
  has_obstruction: false,
  obstruction_type: '',
  max_occupancy: 2,
  view_type: 'none',
  is_accessible: false,
  price_modifier: 1.0,
})

const rules = {
  code: [{ required: true, message: '请选择主类型', trigger: 'change' }],
  name_cn: [{ required: true, message: '请输入中文名称', trigger: 'blur' }],
  name_en: [{ required: true, message: '请输入英文名称', trigger: 'blur' }],
  min_area_sqm: [{ required: true, message: '请输入最小面积', trigger: 'blur' }],
  max_area_sqm: [{ required: true, message: '请输入最大面积', trigger: 'blur' }],
  max_occupancy: [{ required: true, message: '请输入最大入住人数', trigger: 'blur' }],
  view_type: [{ required: true, message: '请选择景观类型', trigger: 'change' }],
}

const groupedCategories = computed(() => {
  const groups: Record<string, { code: string; name_cn: string; sub_types: CabinCategory[] }> = {}
  for (const cat of categories.value) {
    if (!groups[cat.code]) {
      groups[cat.code] = { code: cat.code, name_cn: cat.name_cn, sub_types: [] }
    }
    groups[cat.code].sub_types.push(cat)
  }
  return Object.values(groups)
})

function viewLabel(v: string) {
  const map: Record<string, string> = { none: '无窗', window: '海景窗', balcony: '阳台', panoramic: '全景' }
  return map[v] || v
}

async function loadData() {
  if (!selectedShipId.value) return
  loading.value = true
  try {
    const { data } = await request.get('/api/v1/admin/cabin-categories', {
      params: { cruise_ship_id: selectedShipId.value },
    })
    categories.value = data.data.items || []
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

function handleEdit(row: CabinCategory) {
  editingId.value = row.id
  Object.assign(formData, {
    code: row.code,
    sub_type_code: row.sub_type_code || '',
    sub_type_name_cn: row.sub_type_name_cn || '',
    sub_type_name_en: row.sub_type_name_en || '',
    name_cn: row.name_cn,
    name_en: row.name_en,
    min_area_sqm: row.min_area_sqm,
    max_area_sqm: row.max_area_sqm,
    has_balcony: row.has_balcony,
    balcony_area_sqm: row.balcony_area_sqm || 0,
    has_obstruction: row.has_obstruction || false,
    obstruction_type: row.obstruction_type || '',
    max_occupancy: row.max_occupancy,
    view_type: row.view_type,
    is_accessible: row.is_accessible || false,
    price_modifier: row.price_modifier || 1.0,
  })
  if (row.bed_config) {
    Object.assign(bedConfig, row.bed_config)
  }
  showCreateDialog.value = true
}

async function handleDelete(row: CabinCategory) {
  const label = row.sub_type_name_cn || row.name_cn
  try {
    await ElMessageBox.confirm(`确定删除「${label}」？`, '确认删除')
    await request.delete(`/api/v1/admin/cabin-categories/${row.id}`)
    ElMessage.success('删除成功')
    loadData()
  } catch { /* cancelled */ }
}

async function handleSubmit() {
  if (!formRef.value) return
  await formRef.value.validate()

  submitting.value = true
  try {
    const payload: any = {
      ...formData,
      cruise_ship_id: selectedShipId.value,
      bed_config: { ...bedConfig },
      facilities: [],
    }
    if (!payload.sub_type_code) delete payload.sub_type_code
    if (!payload.sub_type_name_cn) delete payload.sub_type_name_cn
    if (!payload.sub_type_name_en) delete payload.sub_type_name_en
    if (!payload.balcony_area_sqm) delete payload.balcony_area_sqm
    if (!payload.has_obstruction) {
      delete payload.has_obstruction
      delete payload.obstruction_type
    }
    if (!payload.is_accessible) delete payload.is_accessible

    if (editingId.value) {
      await request.put(`/api/v1/admin/cabin-categories/${editingId.value}`, payload)
      ElMessage.success('更新成功')
    } else {
      await request.post('/api/v1/admin/cabin-categories', payload)
      ElMessage.success('创建成功')
    }
    showCreateDialog.value = false
    editingId.value = null
    loadData()
  } catch (e: any) {
    ElMessage.error('操作失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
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
.category-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(400px, 1fr));
  gap: 16px;
}
.type-card {
  border-left: 4px solid #409eff;
}
.type-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.type-name {
  font-weight: 600;
  font-size: 16px;
}
.sub-type-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #ebeef5;
}
.sub-type-item:last-child {
  border-bottom: none;
}
.sub-type-name {
  font-weight: 500;
  margin-bottom: 4px;
}
.sub-type-details {
  font-size: 12px;
  color: #909399;
  display: flex;
  gap: 4px;
}
.sub-type-actions {
  display: flex;
  gap: 4px;
}
.form-hint {
  font-size: 11px;
  color: #909399;
  margin-top: 2px;
}
</style>
