<template>
  <div class="quota-management">
    <div class="page-header">
      <h2>资源配额管理 — {{ tenantName }}</h2>
      <el-button @click="$router.back()">返回</el-button>
    </div>

    <!-- Quota Cards -->
    <el-row :gutter="16">
      <el-col :span="8" v-for="q in quotas" :key="q.type">
        <el-card class="quota-card" shadow="hover">
          <div class="quota-title">{{ quotaLabel(q.type) }}</div>
          <div class="quota-progress">
            <el-progress
              :percentage="q.percentage"
              :color="progressColor(q.percentage, q.warn_at)"
              :stroke-width="20"
              :text-inside="true"
            />
          </div>
          <div class="quota-detail">
            <span>{{ q.current }} / {{ q.max }}</span>
            <el-button size="small" @click="showAdjustDialog(q)">调整</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Adjust Dialog -->
    <el-dialog v-model="showDialog" title="调整配额" width="480px">
      <el-form label-width="100px">
        <el-form-item label="配额类型">
          <el-input :value="quotaLabel(adjustForm.type)" disabled />
        </el-form-item>
        <el-form-item label="当前上限">
          <el-input :value="adjustForm.currentMax" disabled />
        </el-form-item>
        <el-form-item label="新上限" required>
          <el-input-number v-model="adjustForm.newMax" :min="0" :step="100" />
        </el-form-item>
        <el-form-item label="调整原因" required>
          <el-input v-model="adjustForm.reason" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="submitAdjust">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const tenantId = computed(() => route.params.id as string)
const tenantName = ref('')
const quotas = ref<any[]>([])
const showDialog = ref(false)

const adjustForm = reactive({ type: '', currentMax: 0, newMax: 0, reason: '' })

const quotaLabel = (t: string) => ({
  product_count: '产品数量', supplier_count: '供应商数量', storage_mb: '存储空间(MB)',
  admin_concurrent: '并发管理员数', monthly_orders: '月订单量', api_qps: 'API QPS', domain_count: '域名数量'
}[t] || t)

const progressColor = (pct: number, warnAt: number) => pct >= 100 ? '#F56C6C' : pct >= warnAt ? '#E6A23C' : '#67C23A'

const fetchQuotas = async () => {
  const res = await fetch(`/api/v1/platform/tenants/${tenantId.value}/quotas`)
  const data = await res.json()
  quotas.value = data.data?.quotas || []
}

const showAdjustDialog = (q: any) => {
  adjustForm.type = q.type
  adjustForm.currentMax = q.max
  adjustForm.newMax = q.max
  adjustForm.reason = ''
  showDialog.value = true
}

const submitAdjust = async () => {
  await fetch(`/api/v1/platform/tenants/${tenantId.value}/quotas/${adjustForm.type}`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ max_value: adjustForm.newMax, reason: adjustForm.reason })
  })
  showDialog.value = false
  fetchQuotas()
}

onMounted(fetchQuotas)
</script>

<style scoped>
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.quota-card { margin-bottom: 16px; }
.quota-title { font-weight: bold; margin-bottom: 12px; font-size: 14px; }
.quota-progress { margin-bottom: 8px; }
.quota-detail { display: flex; justify-content: space-between; align-items: center; color: #666; font-size: 13px; }
</style>
