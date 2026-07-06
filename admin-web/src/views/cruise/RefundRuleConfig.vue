<template>
  <div class="refund-rule-config">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>邮轮退改规则配置</span>
          <el-tag type="info" size="small">按航次独立配置阶梯费率</el-tag>
        </div>
      </template>

      <!-- Sailing Selection -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="航次">
          <el-select v-model="selectedSailing" placeholder="选择航次" filterable @change="onSailingChange" style="width: 360px">
            <el-option v-for="s in sailings" :key="s.id"
              :label="`${s.sailing_number} - ${s.route_name} (${s.departure_date?.substring(0, 10)})`"
              :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadRules" :disabled="!selectedSailing">查询规则</el-button>
          <el-button type="warning" @click="initDefaults" :disabled="!selectedSailing" :loading="initLoading">
            初始化默认规则
          </el-button>
        </el-form-item>
      </el-form>

      <!-- Refund Rules Table -->
      <el-card v-if="selectedSailing" shadow="never" style="margin-bottom: 16px">
        <template #header>
          <div class="card-header">
            <span>退改阶梯费率配置</span>
            <el-button type="success" size="small" @click="addRule">添加阶梯</el-button>
          </div>
        </template>

        <el-table :data="rules" border size="default" v-loading="loading">
          <el-table-column label="排序" width="80">
            <template #default="{ row }">
              <el-input-number v-model="row.sort_order" :min="1" :max="99" size="small" controls-position="right" style="width: 70px" />
            </template>
          </el-table-column>
          <el-table-column label="距出发日期（天）" min-width="280">
            <template #default="{ row }">
              <div style="display: flex; align-items: center; gap: 8px">
                <el-input-number v-model="row.days_before_departure_min" :min="0" :max="9998" size="small"
                  controls-position="right" style="width: 120px" placeholder="最小天数" />
                <span>—</span>
                <el-input-number v-model="row.days_before_departure_max" :min="1" :max="9999" size="small"
                  controls-position="right" style="width: 120px" placeholder="最大天数" />
                <el-tag v-if="row.days_before_departure_max >= 9999" size="small" type="success">以上</el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="退款比例" width="200">
            <template #default="{ row }">
              <div style="display: flex; align-items: center; gap: 8px">
                <el-slider v-model="row.refund_percentage" :min="0" :max="100" :step="5"
                  style="flex: 1" :show-tooltip="false" />
                <span style="min-width: 50px; text-align: right; font-weight: 600">
                  {{ row.refund_percentage }}%
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="说明" min-width="200">
            <template #default="{ row }">
              <el-input v-model="row.description" size="small" placeholder="如：出发前91天以上取消，全额退款" />
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-switch v-model="row.status" active-value="active" inactive-value="inactive"
                active-text="启用" inactive-text="停用" inline-prompt size="small" />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="{ $index }">
              <el-button size="small" type="danger" text @click="removeRule($index)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <el-empty v-if="!rules.length && !loading" description="未配置退改规则，请点击"添加阶梯"或"初始化默认规则"" />

        <!-- Rule Summary Preview -->
        <div v-if="rules.length" class="rule-summary">
          <el-divider content-position="left">规则预览</el-divider>
          <el-timeline>
            <el-timeline-item
              v-for="rule in sortedRules"
              :key="rule.sort_order"
              :type="getTimelineType(rule.refund_percentage)"
              :timestamp="`退款 ${rule.refund_percentage}%`"
              placement="top"
            >
              <el-card shadow="never" style="padding: 8px">
                <div style="display: flex; justify-content: space-between; align-items: center">
                  <span>
                    <strong>{{ getDaysLabel(rule) }}</strong>
                    <el-tag v-if="rule.status === 'inactive'" type="info" size="small" style="margin-left: 8px">已停用</el-tag>
                  </span>
                  <span class="refund-pct" :class="getRefundClass(rule.refund_percentage)">
                    退还 {{ rule.refund_percentage }}%
                  </span>
                </div>
                <div v-if="rule.description" style="color: #909399; font-size: 12px; margin-top: 4px">
                  {{ rule.description }}
                </div>
              </el-card>
            </el-timeline-item>
          </el-timeline>
        </div>

        <div style="text-align: right; margin-top: 16px">
          <el-button type="primary" @click="saveRules" :loading="submitting" size="large" :disabled="!rules.length">
            保存退改规则
          </el-button>
        </div>
      </el-card>

      <el-empty v-else description="请先选择航次" />

      <!-- Refund Calculator -->
      <el-card v-if="selectedSailing" shadow="never">
        <template #header>
          <div class="card-header">
            <span>退款金额试算</span>
          </div>
        </template>

        <el-form :inline="true" size="default">
          <el-form-item label="原始订单金额（分）">
            <el-input-number v-model="calcForm.original_amount" :min="1" :step="10000" style="width: 200px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="calculateRefund" :loading="calcLoading">计算退款</el-button>
          </el-form-item>
        </el-form>

        <el-descriptions v-if="calcResult" :column="2" border style="margin-top: 16px">
          <el-descriptions-item label="距出发天数">{{ calcResult.days_before_departure }} 天</el-descriptions-item>
          <el-descriptions-item label="适用规则">{{ calcResult.rule_description || '—' }}</el-descriptions-item>
          <el-descriptions-item label="原始金额">¥{{ (calcResult.original_amount_cents / 100).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="退款比例">{{ calcResult.refund_percentage }}%</el-descriptions-item>
          <el-descriptions-item label="退款金额">
            <span style="color: #67c23a; font-weight: 600; font-size: 16px">
              ¥{{ (calcResult.refund_amount_cents / 100).toFixed(2) }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="扣除金额">
            <span style="color: #f56c6c; font-weight: 600">
              ¥{{ (calcResult.deducted_amount_cents / 100).toFixed(2) }}
            </span>
          </el-descriptions-item>
        </el-descriptions>
      </el-card>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const initLoading = ref(false)
const calcLoading = ref(false)
const sailings = ref([])
const selectedSailing = ref('')
const rules = ref([])
const calcForm = ref({ original_amount: 100000 })
const calcResult = ref(null)

const sortedRules = computed(() => {
  return [...rules.value].sort((a, b) => a.sort_order - b.sort_order)
})

onMounted(async () => {
  await loadSailings()
})

async function loadSailings() {
  try {
    const { data } = await axios.get('/api/v1/admin/sailings', { params: { page_size: 200 } })
    sailings.value = data.data?.items || []
  } catch (e) {
    ElMessage.error('加载航次列表失败')
  }
}

function onSailingChange() {
  rules.value = []
  calcResult.value = null
  if (selectedSailing.value) {
    loadRules()
  }
}

async function loadRules() {
  if (!selectedSailing.value) return
  loading.value = true
  try {
    const { data } = await axios.get(`/api/v1/admin/cruise-refund-rules/by-sailing/${selectedSailing.value}`, {
      params: { include_inactive: true }
    })
    rules.value = (data.data?.items || []).map(r => ({ ...r }))
    if (!rules.value.length) {
      ElMessage.info('该航次暂未配置退改规则，可点击"初始化默认规则"')
    }
  } catch (e) {
    ElMessage.error('加载退改规则失败')
  } finally {
    loading.value = false
  }
}

async function initDefaults() {
  if (!selectedSailing.value) return
  try {
    await ElMessageBox.confirm(
      '将为该航次初始化标准四阶退改规则（91天以上100%/90-61天75%/60-31天50%/30天以内0%），已有规则将被覆盖。是否继续？',
      '初始化默认规则',
      { type: 'warning' }
    )
    initLoading.value = true
    const { data } = await axios.post(`/api/v1/admin/cruise-refund-rules/by-sailing/${selectedSailing.value}/init-defaults`)
    rules.value = (data.data?.items || []).map(r => ({ ...r }))
    ElMessage.success('默认规则初始化成功')
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('初始化失败: ' + (e.response?.data?.message || e.message))
    }
  } finally {
    initLoading.value = false
  }
}

function addRule() {
  const maxOrder = rules.value.length ? Math.max(...rules.value.map(r => r.sort_order)) : 0
  rules.value.push({
    id: null,
    sailing_id: selectedSailing.value,
    days_before_departure_min: 0,
    days_before_departure_max: 30,
    refund_percentage: 0,
    description: '',
    sort_order: maxOrder + 1,
    status: 'active',
  })
}

function removeRule(index) {
  rules.value.splice(index, 1)
}

async function saveRules() {
  if (!selectedSailing.value || !rules.value.length) return

  // Validate rules
  for (let i = 0; i < rules.value.length; i++) {
    const r = rules.value[i]
    if (r.days_before_departure_max <= r.days_before_departure_min) {
      ElMessage.error(`第${i + 1}行：最大天数必须大于最小天数`)
      return
    }
    if (r.refund_percentage < 0 || r.refund_percentage > 100) {
      ElMessage.error(`第${i + 1}行：退款比例必须在0-100之间`)
      return
    }
  }

  submitting.value = true
  try {
    await axios.post(`/api/v1/admin/cruise-refund-rules/by-sailing/${selectedSailing.value}`, {
      rules: rules.value.map(r => ({
        sailing_id: selectedSailing.value,
        days_before_departure_min: r.days_before_departure_min,
        days_before_departure_max: r.days_before_departure_max,
        refund_percentage: r.refund_percentage,
        description: r.description,
        sort_order: r.sort_order,
      })),
    })
    ElMessage.success('退改规则保存成功')
    await loadRules()
  } catch (e) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.message))
  } finally {
    submitting.value = false
  }
}

async function calculateRefund() {
  if (!selectedSailing.value) return
  calcLoading.value = true
  calcResult.value = null
  try {
    // Find the departure date for the selected sailing
    const sailing = sailings.value.find(s => s.id === selectedSailing.value)
    const departureDate = sailing?.departure_date?.substring(0, 10)
    if (!departureDate) {
      ElMessage.error('无法获取航次出发日期')
      return
    }

    const { data } = await axios.post('/api/v1/admin/cruise-refund-rules/calculate', {
      sailing_id: selectedSailing.value,
      departure_date: departureDate,
      original_amount_cents: calcForm.value.original_amount,
    })
    calcResult.value = data.data
  } catch (e) {
    ElMessage.error('计算失败: ' + (e.response?.data?.message || e.message))
  } finally {
    calcLoading.value = false
  }
}

function getDaysLabel(rule) {
  if (rule.days_before_departure_max >= 9999) {
    return `出发前 ${rule.days_before_departure_min} 天以上`
  }
  return `出发前 ${rule.days_before_departure_min} - ${rule.days_before_departure_max} 天`
}

function getTimelineType(percentage) {
  if (percentage >= 100) return 'success'
  if (percentage >= 50) return 'warning'
  if (percentage > 0) return 'primary'
  return 'danger'
}

function getRefundClass(percentage) {
  if (percentage >= 100) return 'refund-full'
  if (percentage >= 50) return 'refund-partial'
  if (percentage > 0) return 'refund-low'
  return 'refund-none'
}
</script>

<style scoped>
.refund-rule-config {
  padding: 16px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.rule-summary {
  margin-top: 16px;
}

.refund-pct {
  font-weight: 600;
  font-size: 14px;
}

.refund-full {
  color: #67c23a;
}

.refund-partial {
  color: #e6a23c;
}

.refund-low {
  color: #f56c6c;
}

.refund-none {
  color: #909399;
}

:deep(.el-timeline-item__content) {
  width: 100%;
}

:deep(.el-timeline-item__wrapper) {
  padding-left: 20px;
}
</style>
