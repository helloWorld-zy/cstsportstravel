<template>
  <div class="outbound-booking-page">
    <!-- Step Indicator -->
    <div class="step-bar">
      <div
        v-for="(step, idx) in steps"
        :key="idx"
        class="step-item"
        :class="{ active: currentStep === idx, done: currentStep > idx }"
      >
        <div class="step-dot">{{ currentStep > idx ? '✓' : idx + 1 }}</div>
        <div class="step-label">{{ step }}</div>
      </div>
    </div>

    <!-- Step 0: Select Departure -->
    <div v-if="currentStep === 0" class="step-content">
      <div class="section-card">
        <h3 class="section-title">选择团期</h3>
        <div v-if="departures.length" class="departure-list">
          <div
            v-for="dep in departures"
            :key="dep.id"
            class="departure-item"
            :class="{ selected: selectedDeparture?.id === dep.id, disabled: dep.available_seats === 0 }"
            @click="dep.available_seats > 0 && (selectedDeparture = dep)"
          >
            <div class="dep-date">{{ dep.departure_date }}</div>
            <div class="dep-info">
              <span class="dep-price">¥{{ (dep.price / 100).toFixed(0) }}/人</span>
              <span class="dep-seats" :class="{ urgent: dep.available_seats <= 5 }">
                余位: {{ dep.available_seats }}
              </span>
            </div>
          </div>
        </div>
        <div v-else class="empty-hint">暂无可选团期</div>
      </div>

      <div class="section-card">
        <h3 class="section-title">出行人数</h3>
        <div class="count-row">
          <span class="count-label">成人</span>
          <div class="count-control">
            <button class="count-btn" @click="adultCount = Math.max(1, adultCount - 1)">-</button>
            <span class="count-value">{{ adultCount }}</span>
            <button class="count-btn" @click="adultCount++">+</button>
          </div>
        </div>
        <div class="count-row">
          <span class="count-label">儿童</span>
          <div class="count-control">
            <button class="count-btn" @click="childCount = Math.max(0, childCount - 1)">-</button>
            <span class="count-value">{{ childCount }}</span>
            <button class="count-btn" @click="childCount++">+</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Step 1: Fill Passport Info -->
    <div v-if="currentStep === 1" class="step-content">
      <div v-for="(traveller, idx) in travellers" :key="idx" class="section-card">
        <h3 class="section-title">出游人 {{ idx + 1 }} {{ idx === 0 ? '(联系人)' : '' }}</h3>

        <!-- OCR Upload -->
        <div class="ocr-upload" @click="scanPassport(idx)">
          <span class="ocr-icon">📷</span>
          <span class="ocr-text">拍照识别护照</span>
          <input
            type="file"
            :ref="(el) => { if (el) fileInputs[idx] = el }"
            accept="image/*"
            hidden
            @change="handleOcrUpload($event, idx)"
          />
        </div>

        <div class="form-group">
          <label class="form-label">中文姓名 <span class="required">*</span></label>
          <input v-model="traveller.name_cn" class="form-input" placeholder="请输入中文姓名" />
        </div>
        <div class="form-group">
          <label class="form-label">拼音/英文名 <span class="required">*</span></label>
          <input v-model="traveller.name_pinyin" class="form-input" placeholder="如: ZHANG SAN" />
        </div>
        <div class="form-group">
          <label class="form-label">护照号码 <span class="required">*</span></label>
          <input v-model="traveller.passport_no" class="form-input" placeholder="请输入护照号码" />
        </div>
        <div class="form-group">
          <label class="form-label">护照有效期 <span class="required">*</span></label>
          <input v-model="traveller.passport_expiry" type="date" class="form-input" />
        </div>
        <div class="form-group">
          <label class="form-label">签发地</label>
          <input v-model="traveller.issue_place" class="form-input" placeholder="请输入签发地" />
        </div>
        <div class="form-group">
          <label class="form-label">国籍</label>
          <input v-model="traveller.nationality" class="form-input" placeholder="如: 中国" />
        </div>

        <!-- Passport Expiry Warning -->
        <div v-if="traveller.passport_expiry && !isPassportValid(traveller.passport_expiry)" class="warning-banner">
          ⚠️ 您的护照有效期不足，建议换发后再预订
        </div>
      </div>
    </div>

    <!-- Step 2: Visa Service -->
    <div v-if="currentStep === 2" class="step-content">
      <div class="section-card">
        <h3 class="section-title">签证服务</h3>
        <div v-if="isVisaFree" class="visa-free-notice">
          <span class="notice-icon">✅</span>
          <div class="notice-content">
            <div class="notice-title">{{ visaFreeLabel }}</div>
            <div class="notice-desc">您无需办理签证，请继续下一步</div>
          </div>
        </div>
        <template v-else>
          <div class="visa-option" :class="{ selected: needVisaService }" @click="needVisaService = true">
            <div class="visa-option-header">
              <span class="visa-option-title">需要签证代办</span>
              <span class="radio-dot" :class="{ checked: needVisaService }"></span>
            </div>
            <div v-if="needVisaService" class="visa-detail">
              <div class="visa-detail-item">签证类型: {{ visaTypeLabel }}</div>
              <div class="visa-detail-item">办理周期: {{ visaProcessingDays }}个工作日</div>
              <div class="visa-detail-item">签证费用: ¥{{ (visaFee / 100).toFixed(0) }}/人</div>
            </div>
          </div>
          <div class="visa-option" :class="{ selected: !needVisaService }" @click="needVisaService = false">
            <div class="visa-option-header">
              <span class="visa-option-title">自行办理签证</span>
              <span class="radio-dot" :class="{ checked: !needVisaService }"></span>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- Step 3: Addons -->
    <div v-if="currentStep === 3" class="step-content">
      <div class="section-card">
        <h3 class="section-title">附加服务</h3>
        <div v-for="addon in addons" :key="addon.id" class="addon-item" @click="toggleAddon(addon)">
          <div class="addon-info">
            <div class="addon-name">{{ addon.name }}</div>
            <div class="addon-desc">{{ addon.description }}</div>
          </div>
          <div class="addon-right">
            <span class="addon-price">¥{{ (addon.price / 100).toFixed(0) }}</span>
            <span class="checkbox-dot" :class="{ checked: selectedAddons.includes(addon.id) }"></span>
          </div>
        </div>
        <div v-if="!addons.length" class="empty-hint">暂无附加服务</div>
      </div>
    </div>

    <!-- Step 4: Confirm -->
    <div v-if="currentStep === 4" class="step-content">
      <div class="section-card">
        <h3 class="section-title">订单确认</h3>
        <div class="confirm-item">
          <span class="confirm-label">产品名称</span>
          <span class="confirm-value">{{ product?.product_name }}</span>
        </div>
        <div class="confirm-item">
          <span class="confirm-label">出发日期</span>
          <span class="confirm-value">{{ selectedDeparture?.departure_date }}</span>
        </div>
        <div class="confirm-item">
          <span class="confirm-label">出行人数</span>
          <span class="confirm-value">成人×{{ adultCount }} {{ childCount > 0 ? `儿童×${childCount}` : '' }}</span>
        </div>
        <div v-if="needVisaService" class="confirm-item">
          <span class="confirm-label">签证代办</span>
          <span class="confirm-value">¥{{ (visaFeeTotal / 100).toFixed(0) }}</span>
        </div>
        <div v-for="addon in addons.filter(a => selectedAddons.includes(a.id))" :key="addon.id" class="confirm-item">
          <span class="confirm-label">{{ addon.name }}</span>
          <span class="confirm-value">¥{{ (addon.price * (adultCount + childCount) / 100).toFixed(0) }}</span>
        </div>
      </div>

      <!-- Price Breakdown -->
      <div class="section-card price-card">
        <div class="price-breakdown">
          <div class="price-line">
            <span>产品费用</span>
            <span>¥{{ (productPriceTotal / 100).toFixed(2) }}</span>
          </div>
          <div v-if="needVisaService" class="price-line">
            <span>签证费用</span>
            <span>¥{{ (visaFeeTotal / 100).toFixed(2) }}</span>
          </div>
          <div v-if="addonsTotal > 0" class="price-line">
            <span>附加服务</span>
            <span>¥{{ (addonsTotal / 100).toFixed(2) }}</span>
          </div>
          <div class="price-line total">
            <span>应付总额</span>
            <span class="total-price">¥{{ (totalPrice / 100).toFixed(2) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Bottom Action Bar -->
    <div class="action-bar">
      <button v-if="currentStep > 0" class="action-btn btn-prev" @click="prevStep">上一步</button>
      <button
        v-if="currentStep < steps.length - 1"
        class="action-btn btn-next"
        :class="{ full: currentStep === 0 }"
        @click="nextStep"
      >
        下一步
      </button>
      <button
        v-else
        class="action-btn btn-submit"
        :class="{ disabled: submitting }"
        :disabled="submitting"
        @click="submitOrder"
      >
        {{ submitting ? '提交中...' : '确认支付' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, reactive } from 'vue'

definePageMeta({ layout: 'default' })

const route = useRoute()

const steps = ['选团期', '填护照', '选签证', '附加服务', '确认支付']
const currentStep = ref(0)
const submitting = ref(false)

// Product & Departures
const productId = ref(route.query.product_id as string || '')
const product = ref<any>(null)
const departures = ref<any[]>([])
const selectedDeparture = ref<any>(null)
const addons = ref<any[]>([])

// Passengers
const adultCount = ref(1)
const childCount = ref(0)
const travellers = ref<any[]>([])
const fileInputs = reactive<Record<number, HTMLInputElement>>({})

// Visa
const needVisaService = ref(false)
const selectedAddons = ref<number[]>([])

const isVisaFree = computed(() => {
  return product.value?.visa_type === 'visa_free' || product.value?.visa_type === 'on_arrival'
})

const visaFreeLabel = computed(() => {
  if (product.value?.visa_type === 'visa_free') return '该目的地对中国公民免签'
  if (product.value?.visa_type === 'on_arrival') return '该目的地支持落地签'
  return ''
})

const visaTypeLabel = computed(() => {
  const map: Record<string, string> = { e_visa: '电子签', required: '需提前办签' }
  return map[product.value?.visa_type] || product.value?.visa_type || ''
})

const visaProcessingDays = computed(() => product.value?.visa_info?.processing_days || 0)
const visaFee = computed(() => product.value?.visa_info?.fee_amount || 0)

// Price calculations (in cents)
const productPriceTotal = computed(() => {
  if (!selectedDeparture.value) return 0
  return selectedDeparture.value.price * (adultCount.value + childCount.value)
})

const visaFeeTotal = computed(() => {
  if (!needVisaService.value) return 0
  return visaFee.value * (adultCount.value + childCount.value)
})

const addonsTotal = computed(() => {
  const count = adultCount.value + childCount.value
  return addons.value
    .filter(a => selectedAddons.value.includes(a.id))
    .reduce((sum, a) => sum + a.price * count, 0)
})

const totalPrice = computed(() => productPriceTotal.value + visaFeeTotal.value + addonsTotal.value)

function isPassportValid(expiryDate: string): boolean {
  if (!expiryDate) return false
  const expiry = new Date(expiryDate)
  const returnDate = selectedDeparture.value?.return_date
    ? new Date(selectedDeparture.value.return_date)
    : new Date(Date.now() + (product.value?.days || 7) * 86400000)
  const sixMonthsLater = new Date(returnDate)
  sixMonthsLater.setMonth(sixMonthsLater.getMonth() + 6)
  return expiry >= sixMonthsLater
}

function initTravellers() {
  const total = adultCount.value + childCount.value
  while (travellers.value.length < total) {
    travellers.value.push({
      name_cn: '', name_pinyin: '', passport_no: '',
      passport_expiry: '', issue_place: '', nationality: '中国',
    })
  }
  while (travellers.value.length > total) {
    travellers.value.pop()
  }
}

function toggleAddon(addon: any) {
  const idx = selectedAddons.value.indexOf(addon.id)
  if (idx >= 0) selectedAddons.value.splice(idx, 1)
  else selectedAddons.value.push(addon.id)
}

function scanPassport(idx: number) {
  fileInputs[idx]?.click()
}

async function handleOcrUpload(event: Event, idx: number) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  try {
    const formData = new FormData()
    formData.append('image', file)
    const ocrResult = await $fetch<any>('/api/v2/orders/passport/ocr', {
      method: 'POST',
      body: formData,
    })
    if (ocrResult) {
      const t = travellers.value[idx]
      if (ocrResult.name_cn) t.name_cn = ocrResult.name_cn
      if (ocrResult.name_pinyin) t.name_pinyin = ocrResult.name_pinyin
      if (ocrResult.passport_no) t.passport_no = ocrResult.passport_no
      if (ocrResult.expiry_date) t.passport_expiry = ocrResult.expiry_date
      if (ocrResult.nationality) t.nationality = ocrResult.nationality
    }
  } catch (err) {
    console.error('OCR failed:', err)
    alert('识别失败，请手动填写')
  }
}

function nextStep() {
  if (currentStep.value === 0 && !selectedDeparture.value) {
    alert('请选择团期')
    return
  }
  if (currentStep.value === 1) {
    for (let i = 0; i < travellers.value.length; i++) {
      const t = travellers.value[i]
      if (!t.name_cn || !t.passport_no || !t.passport_expiry) {
        alert(`请完善出游人${i + 1}的护照信息`)
        return
      }
    }
  }
  if (currentStep.value === 0) initTravellers()
  currentStep.value++
}

function prevStep() {
  if (currentStep.value > 0) currentStep.value--
}

async function submitOrder() {
  if (submitting.value) return
  submitting.value = true
  try {
    const result = await $fetch<any>('/api/v2/orders/outbound', {
      method: 'POST',
      body: {
        product_id: Number(productId.value),
        departure_id: selectedDeparture.value.id,
        adult_count: adultCount.value,
        child_count: childCount.value,
        travellers: travellers.value,
        visa_service: needVisaService.value,
        addon_ids: selectedAddons.value,
      },
    })
    alert('下单成功！')
    navigateTo(`/payment?orderId=${result.order_id}`)
  } catch (err: any) {
    alert(err.data?.message || '下单失败，请重试')
  } finally {
    submitting.value = false
  }
}

// Load data
async function loadProduct() {
  try {
    product.value = await $fetch(`/api/v2/products/outbound/${productId.value}`)
  } catch (err) { console.error(err) }
}

async function loadDepartures() {
  try {
    departures.value = await $fetch<any[]>(`/api/v2/products/${productId.value}/departures`)
  } catch (err) { console.error(err) }
}

async function loadAddons() {
  try {
    addons.value = await $fetch<any[]>(`/api/v2/products/${productId.value}/addons`)
  } catch (err) { console.error(err) }
}

onMounted(() => {
  if (productId.value) {
    loadProduct()
    loadDepartures()
    loadAddons()
  }
})
</script>

<style scoped>
.outbound-booking-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
  padding-bottom: 100px;
}

/* Step Bar */
.step-bar {
  display: flex;
  background: #fff;
  padding: 20px;
  border-radius: 12px;
  margin-bottom: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  gap: 8px;
}

.step-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  opacity: 0.4;
}

.step-item.active { opacity: 1; }
.step-item.done { opacity: 0.7; }

.step-dot {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #e2e8f0;
  color: #fff;
  font-size: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}

.step-item.active .step-dot { background: #3b82f6; }
.step-item.done .step-dot { background: #059669; }

.step-label {
  font-size: 13px;
  color: #64748b;
}

.step-item.active .step-label { color: #3b82f6; font-weight: 600; }

/* Section */
.step-content { margin-bottom: 24px; }

.section-card {
  background: #fff;
  padding: 24px;
  border-radius: 12px;
  margin-bottom: 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.section-title {
  font-size: 18px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 20px;
}

/* Departure List */
.departure-list { display: flex; flex-direction: column; gap: 12px; }

.departure-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border: 2px solid #e2e8f0;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
}

.departure-item:hover { border-color: #93c5fd; }
.departure-item.selected { border-color: #3b82f6; background: #eff6ff; }
.departure-item.disabled { opacity: 0.4; cursor: not-allowed; }

.dep-date { font-size: 15px; color: #1e293b; font-weight: 600; }
.dep-info { display: flex; flex-direction: column; align-items: flex-end; gap: 4px; }
.dep-price { font-size: 16px; color: #ef4444; font-weight: 700; }
.dep-seats { font-size: 13px; color: #64748b; }
.dep-seats.urgent { color: #ef4444; font-weight: 600; }

/* Count Control */
.count-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f1f5f9;
}

.count-label { font-size: 15px; color: #334155; }
.count-control { display: flex; align-items: center; gap: 16px; }

.count-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #f1f5f9;
  border: none;
  font-size: 18px;
  color: #334155;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.count-btn:hover { background: #e2e8f0; }
.count-value { font-size: 18px; font-weight: 700; min-width: 32px; text-align: center; }

/* Form */
.form-group { margin-bottom: 16px; }

.form-label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #334155;
  margin-bottom: 8px;
}

.required { color: #ef4444; }

.form-input {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  color: #1e293b;
  box-sizing: border-box;
  transition: border-color 0.2s;
}

.form-input:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

/* OCR Upload */
.ocr-upload {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  background: #eff6ff;
  border-radius: 10px;
  margin-bottom: 20px;
  cursor: pointer;
  transition: background 0.2s;
}

.ocr-upload:hover { background: #dbeafe; }
.ocr-icon { font-size: 24px; }
.ocr-text { font-size: 14px; color: #3b82f6; font-weight: 600; }

/* Warning */
.warning-banner {
  background: #fff7ed;
  border: 1px solid #fed7aa;
  border-radius: 8px;
  padding: 12px 16px;
  margin-top: 12px;
  font-size: 14px;
  color: #c2410c;
}

/* Visa */
.visa-free-notice {
  display: flex;
  gap: 12px;
  padding: 20px;
  background: #f0fdf4;
  border-radius: 10px;
}

.notice-icon { font-size: 28px; }
.notice-title { font-size: 15px; color: #059669; font-weight: 600; }
.notice-desc { font-size: 13px; color: #64748b; margin-top: 4px; }

.visa-option {
  padding: 20px;
  border: 2px solid #e2e8f0;
  border-radius: 10px;
  margin-bottom: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.visa-option:hover { border-color: #93c5fd; }
.visa-option.selected { border-color: #3b82f6; background: #eff6ff; }

.visa-option-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.visa-option-title { font-size: 15px; color: #334155; font-weight: 600; }

.radio-dot {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid #cbd5e1;
  transition: all 0.2s;
}

.radio-dot.checked {
  border-color: #3b82f6;
  background: #3b82f6;
  box-shadow: inset 0 0 0 4px #fff;
}

.visa-detail {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #f1f5f9;
}

.visa-detail-item { font-size: 14px; color: #64748b; margin-bottom: 8px; }

/* Addon */
.addon-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 0;
  border-bottom: 1px solid #f1f5f9;
  cursor: pointer;
}

.addon-item:last-child { border-bottom: none; }
.addon-name { font-size: 15px; color: #334155; font-weight: 500; }
.addon-desc { font-size: 13px; color: #94a3b8; margin-top: 4px; }
.addon-right { display: flex; align-items: center; gap: 12px; }
.addon-price { font-size: 15px; color: #ef4444; font-weight: 600; }

.checkbox-dot {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  border: 2px solid #cbd5e1;
  transition: all 0.2s;
}

.checkbox-dot.checked {
  border-color: #3b82f6;
  background: #3b82f6;
  position: relative;
}

.checkbox-dot.checked::after {
  content: '✓';
  color: #fff;
  font-size: 14px;
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}

/* Confirm */
.confirm-item {
  display: flex;
  justify-content: space-between;
  padding: 12px 0;
  border-bottom: 1px solid #f1f5f9;
}

.confirm-item:last-child { border-bottom: none; }
.confirm-label { font-size: 14px; color: #64748b; }
.confirm-value { font-size: 14px; color: #1e293b; font-weight: 600; }

/* Price Card */
.price-breakdown { display: flex; flex-direction: column; gap: 12px; }

.price-line {
  display: flex;
  justify-content: space-between;
  font-size: 14px;
  color: #64748b;
}

.price-line.total {
  padding-top: 12px;
  border-top: 2px solid #f1f5f9;
  font-size: 16px;
  color: #1e293b;
  font-weight: 700;
}

.total-price { color: #ef4444; font-size: 22px; }

/* Action Bar */
.action-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  gap: 12px;
  padding: 16px 24px;
  background: #fff;
  box-shadow: 0 -4px 12px rgba(0, 0, 0, 0.08);
  z-index: 100;
}

.action-btn {
  flex: 1;
  padding: 14px;
  border: none;
  border-radius: 10px;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-prev { background: #f1f5f9; color: #64748b; }
.btn-prev:hover { background: #e2e8f0; }
.btn-next { background: #3b82f6; color: #fff; }
.btn-next:hover { background: #2563eb; }
.btn-next.full { flex: 2; }
.btn-submit { background: linear-gradient(135deg, #f97316, #ef4444); color: #fff; flex: 2; }
.btn-submit:hover { opacity: 0.9; }
.btn-submit.disabled { opacity: 0.5; cursor: not-allowed; }

.empty-hint { text-align: center; color: #94a3b8; font-size: 14px; padding: 32px; }
</style>
