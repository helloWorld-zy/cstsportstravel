<template>
  <div class="product-publish">
    <div class="page-header">
      <h2>{{ isEdit ? '编辑产品' : '发布产品' }}</h2>
    </div>

    <!-- Multi-step wizard: Basic → Itinerary → Price → Refund → Inventory -->
    <el-steps :active="currentStep" finish-status="success" align-center class="steps">
      <el-step title="基础信息" />
      <el-step title="行程编辑" />
      <el-step title="价格配置" />
      <el-step title="退改规则" />
      <el-step title="库存设置" />
    </el-steps>

    <el-card class="step-card">
      <!-- Step 0: Basic Info -->
      <el-form
        v-show="currentStep === 0"
        :model="form"
        :rules="basicRules"
        ref="basicFormRef"
        label-width="120px"
      >
        <el-form-item label="产品名称" prop="productName">
          <el-input v-model="form.productName" placeholder="例：泰国曼谷芭提雅6日游" maxlength="100" />
        </el-form-item>
        <el-form-item label="产品类型" prop="productType">
          <el-radio-group v-model="form.productType">
            <el-radio value="domestic_group">国内跟团</el-radio>
            <el-radio value="outbound_group">出境跟团</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="目的地" prop="destinationId">
          <el-input v-model="form.destinationId" placeholder="目的地ID" />
        </el-form-item>
        <el-form-item label="行程天数" prop="days">
          <el-input-number v-model="form.days" :min="1" :max="60" />
        </el-form-item>
        <el-form-item label="行程晚数" prop="nights">
          <el-input-number v-model="form.nights" :min="0" :max="59" />
        </el-form-item>
        <el-form-item label="产品等级">
          <el-select v-model="form.productLevel" placeholder="选择等级">
            <el-option label="经济型" value="economy" />
            <el-option label="舒适型" value="comfort" />
            <el-option label="豪华型" value="luxury" />
            <el-option label="尊享型" value="premium" />
          </el-select>
        </el-form-item>
        <el-form-item label="团规模">
          <div class="group-size">
            <el-input-number v-model="form.minGroupSize" :min="1" placeholder="最少" />
            <span class="separator">~</span>
            <el-input-number v-model="form.maxGroupSize" :min="1" placeholder="最多" />
            <span class="unit">人</span>
          </div>
        </el-form-item>

        <!-- Outbound-only: visa info -->
        <template v-if="form.productType === 'outbound_group'">
          <el-divider>签证信息</el-divider>
          <el-form-item label="签证类型">
            <el-select v-model="form.visaInfo.visaType" placeholder="选择签证类型">
              <el-option label="免签" value="visa_free" />
              <el-option label="落地签" value="visa_on_arrival" />
              <el-option label="电子签" value="e_visa" />
              <el-option label="需提前办签" value="visa_required" />
            </el-select>
          </el-form-item>
          <el-form-item label="办理周期(工作日)">
            <el-input-number v-model="form.visaInfo.processingDays" :min="1" :max="60" />
          </el-form-item>
          <el-form-item label="签证费用(元)">
            <el-input-number v-model="form.visaInfo.fee" :min="0" :precision="2" />
          </el-form-item>
        </template>
      </el-form>

      <!-- Step 1: Itinerary -->
      <div v-show="currentStep === 1">
        <el-form label-width="120px">
          <el-form-item label="费用包含">
            <el-input v-model="form.feeIncluded" type="textarea" :rows="4" placeholder="交通、住宿、餐饮、门票等" />
          </el-form-item>
          <el-form-item label="费用不含">
            <el-input v-model="form.feeExcluded" type="textarea" :rows="4" placeholder="个人消费、自费项目等" />
          </el-form-item>
          <el-form-item label="预订须知">
            <el-input v-model="form.bookingNotice" type="textarea" :rows="4" placeholder="出行提示、注意事项等" />
          </el-form-item>
        </el-form>
      </div>

      <!-- Step 2: Price -->
      <div v-show="currentStep === 2">
        <el-form label-width="120px">
          <el-form-item label="基础售价(元)">
            <el-input-number v-model="form.basePrice" :min="0" :precision="2" :step="100" />
          </el-form-item>
          <el-form-item label="成本价(元)">
            <el-input-number v-model="form.costPrice" :min="0" :precision="2" :step="100" />
          </el-form-item>
          <el-form-item label="最低售价(元)">
            <el-input-number v-model="form.minPrice" :min="0" :precision="2" :step="100" />
          </el-form-item>
        </el-form>
      </div>

      <!-- Step 3: Refund rules -->
      <div v-show="currentStep === 3">
        <el-form label-width="120px">
          <el-form-item label="退改规则">
            <el-input v-model="form.refundRules" type="textarea" :rows="6" placeholder="退改政策说明..." />
          </el-form-item>
        </el-form>
      </div>

      <!-- Step 4: Inventory -->
      <div v-show="currentStep === 4">
        <el-form label-width="120px">
          <el-form-item label="总库存">
            <el-input-number v-model="form.totalStock" :min="0" />
          </el-form-item>
          <el-form-item label="已售数量">
            <el-input-number v-model="form.soldCount" :min="0" :disabled="!isEdit" />
          </el-form-item>
        </el-form>
      </div>

      <!-- Step navigation -->
      <div class="step-actions">
        <el-button v-if="currentStep > 0" @click="currentStep--">上一步</el-button>
        <el-button v-if="currentStep < 4" type="primary" @click="nextStep">下一步</el-button>
        <el-button v-if="currentStep === 4" type="primary" :loading="submitting" @click="handleSubmit">
          {{ isEdit ? '保存修改' : '提交审核' }}
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { supplierApi } from '@/api/supplier/request'

const route = useRoute()
const router = useRouter()
const isEdit = computed(() => !!route.params.id)
const currentStep = ref(0)
const submitting = ref(false)
const basicFormRef = ref<FormInstance>()

const form = reactive({
  productName: '',
  productType: 'domestic_group',
  destinationId: '',
  days: 5,
  nights: 4,
  productLevel: 'comfort',
  minGroupSize: 10,
  maxGroupSize: 40,
  feeIncluded: '',
  feeExcluded: '',
  bookingNotice: '',
  basePrice: 0,
  costPrice: 0,
  minPrice: 0,
  refundRules: '',
  totalStock: 0,
  soldCount: 0,
  visaInfo: {
    visaType: '',
    processingDays: 0,
    fee: 0,
  },
})

const basicRules: FormRules = {
  productName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  productType: [{ required: true, message: '请选择产品类型', trigger: 'change' }],
  destinationId: [{ required: true, message: '请输入目的地', trigger: 'blur' }],
  days: [{ required: true, message: '请输入行程天数', trigger: 'change' }],
}

const nextStep = async () => {
  if (currentStep.value === 0 && basicFormRef.value) {
    try {
      await basicFormRef.value.validate()
    } catch {
      ElMessage.warning('请填写必填项')
      return
    }
  }
  currentStep.value++
}

const handleSubmit = async () => {
  submitting.value = true
  try {
    if (isEdit.value) {
      await supplierApi.put(`/products/${route.params.id}`, form)
      ElMessage.success('产品已更新')
    } else {
      await supplierApi.post('/products', form)
      ElMessage.success('产品已提交审核')
    }
    router.push('/supplier/products')
  } catch (err: any) {
    ElMessage.error(err.message || '提交失败')
  } finally {
    submitting.value = false
  }
}

// Load existing product data for edit mode
const loadProduct = async () => {
  if (!isEdit.value) return
  try {
    const data = await supplierApi.get<any>(`/products/${route.params.id}`)
    Object.assign(form, {
      productName: data.product_name,
      productType: data.product_type,
      destinationId: data.destination_id,
      days: data.days,
      nights: data.nights,
      productLevel: data.product_level,
      minGroupSize: data.min_group_size,
      maxGroupSize: data.max_group_size,
      feeIncluded: data.fee_included,
      feeExcluded: data.fee_excluded,
      bookingNotice: data.booking_notice,
      basePrice: data.base_price,
      costPrice: data.cost_price,
      minPrice: data.min_price,
      refundRules: data.refund_rules,
      totalStock: data.total_stock,
      soldCount: data.sold_count,
      visaInfo: data.visa_info || form.visaInfo,
    })
  } catch (err: any) {
    ElMessage.error('加载产品信息失败')
  }
}

onMounted(loadProduct)
</script>

<style scoped>
.product-publish { padding: 0; }
.page-header { margin-bottom: 20px; }
.page-header h2 { margin: 0; font-size: 20px; font-weight: 700; }
.steps { margin-bottom: 24px; }
.step-card { min-height: 400px; }
.step-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  margin-top: 32px;
  padding-top: 24px;
  border-top: 1px solid #f1f5f9;
}
.group-size { display: flex; align-items: center; gap: 8px; }
.separator { color: #94a3b8; }
.unit { color: #64748b; }
</style>
