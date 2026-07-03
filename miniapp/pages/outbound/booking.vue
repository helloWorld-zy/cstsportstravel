<template>
  <view class="outbound-booking">
    <!-- Step Indicator -->
    <view class="step-bar">
      <view v-for="(step, idx) in steps" :key="idx" class="step-item" :class="{ active: currentStep === idx, done: currentStep > idx }">
        <view class="step-dot">{{ currentStep > idx ? '✓' : idx + 1 }}</view>
        <text class="step-label">{{ step }}</text>
      </view>
    </view>

    <!-- Step 0: Select Departure -->
    <view v-if="currentStep === 0" class="step-content">
      <view class="section-card">
        <view class="section-title">选择团期</view>
        <view v-if="departures.length" class="departure-list">
          <view
            v-for="dep in departures"
            :key="dep.id"
            class="departure-item"
            :class="{ selected: selectedDeparture?.id === dep.id, disabled: dep.available_seats === 0 }"
            @click="dep.available_seats > 0 && (selectedDeparture = dep)"
          >
            <view class="dep-date">{{ dep.departure_date }}</view>
            <view class="dep-info">
              <text class="dep-price">¥{{ (dep.price / 100).toFixed(0) }}/人</text>
              <text class="dep-seats" :class="{ urgent: dep.available_seats <= 5 }">
                余位: {{ dep.available_seats }}
              </text>
            </view>
          </view>
        </view>
        <view v-else class="empty-hint">暂无可选团期</view>
      </view>

      <view class="section-card">
        <view class="section-title">出行人数</view>
        <view class="count-row">
          <text class="count-label">成人</text>
          <view class="count-control">
            <view class="count-btn" @click="adultCount = Math.max(1, adultCount - 1)">-</view>
            <text class="count-value">{{ adultCount }}</text>
            <view class="count-btn" @click="adultCount++">+</view>
          </view>
        </view>
        <view class="count-row">
          <text class="count-label">儿童</text>
          <view class="count-control">
            <view class="count-btn" @click="childCount = Math.max(0, childCount - 1)">-</view>
            <text class="count-value">{{ childCount }}</text>
            <view class="count-btn" @click="childCount++">+</view>
          </view>
        </view>
      </view>
    </view>

    <!-- Step 1: Fill Passport Info -->
    <view v-if="currentStep === 1" class="step-content">
      <view v-for="(traveller, idx) in travellers" :key="idx" class="section-card">
        <view class="section-title">出游人 {{ idx + 1 }} {{ idx === 0 ? '(联系人)' : '' }}</view>

        <!-- OCR Upload -->
        <view class="ocr-upload" @click="scanPassport(idx)">
          <text class="ocr-icon">📷</text>
          <text class="ocr-text">拍照识别护照</text>
        </view>

        <view class="form-group">
          <text class="form-label">中文姓名</text>
          <input class="form-input" v-model="traveller.name_cn" placeholder="请输入中文姓名" />
        </view>
        <view class="form-group">
          <text class="form-label">拼音/英文名</text>
          <input class="form-input" v-model="traveller.name_pinyin" placeholder="如: ZHANG SAN" />
        </view>
        <view class="form-group">
          <text class="form-label">护照号码</text>
          <input class="form-input" v-model="traveller.passport_no" placeholder="请输入护照号码" />
        </view>
        <view class="form-group">
          <text class="form-label">护照有效期</text>
          <picker mode="date" :value="traveller.passport_expiry" @change="(e: any) => traveller.passport_expiry = e.detail.value">
            <view class="form-input picker-value">{{ traveller.passport_expiry || '请选择护照有效期' }}</view>
          </picker>
        </view>
        <view class="form-group">
          <text class="form-label">签发地</text>
          <input class="form-input" v-model="traveller.issue_place" placeholder="请输入签发地" />
        </view>
        <view class="form-group">
          <text class="form-label">国籍</text>
          <input class="form-input" v-model="traveller.nationality" placeholder="如: 中国" value="中国" />
        </view>

        <!-- Passport Expiry Warning -->
        <view v-if="traveller.passport_expiry && !isPassportValid(traveller.passport_expiry)" class="warning-banner">
          <text>⚠️ 您的护照有效期不足，建议换发后再预订</text>
        </view>
      </view>
    </view>

    <!-- Step 2: Visa Service -->
    <view v-if="currentStep === 2" class="step-content">
      <view class="section-card">
        <view class="section-title">签证服务</view>
        <view v-if="isVisaFree" class="visa-free-notice">
          <text class="notice-icon">✅</text>
          <view class="notice-content">
            <text class="notice-title">{{ visaFreeLabel }}</text>
            <text class="notice-desc">您无需办理签证，请继续下一步</text>
          </view>
        </view>
        <template v-else>
          <view class="visa-option" @click="needVisaService = true">
            <view class="visa-option-header">
              <text class="visa-option-title">需要签证代办</text>
              <view class="radio-dot" :class="{ checked: needVisaService }" />
            </view>
            <view v-if="needVisaService" class="visa-detail">
              <text class="visa-detail-item">签证类型: {{ visaTypeLabel }}</text>
              <text class="visa-detail-item">办理周期: {{ visaProcessingDays }}个工作日</text>
              <text class="visa-detail-item">签证费用: ¥{{ (visaFee / 100).toFixed(0) }}/人</text>
            </view>
          </view>
          <view class="visa-option" @click="needVisaService = false">
            <view class="visa-option-header">
              <text class="visa-option-title">自行办理签证</text>
              <view class="radio-dot" :class="{ checked: !needVisaService }" />
            </view>
          </view>
        </template>
      </view>
    </view>

    <!-- Step 3: Addons -->
    <view v-if="currentStep === 3" class="step-content">
      <view class="section-card">
        <view class="section-title">附加服务</view>
        <view v-for="addon in addons" :key="addon.id" class="addon-item" @click="toggleAddon(addon)">
          <view class="addon-info">
            <text class="addon-name">{{ addon.name }}</text>
            <text class="addon-desc">{{ addon.description }}</text>
          </view>
          <view class="addon-right">
            <text class="addon-price">¥{{ (addon.price / 100).toFixed(0) }}</text>
            <view class="checkbox-dot" :class="{ checked: selectedAddons.includes(addon.id) }" />
          </view>
        </view>
        <view v-if="!addons.length" class="empty-hint">暂无附加服务</view>
      </view>
    </view>

    <!-- Step 4: Confirm -->
    <view v-if="currentStep === 4" class="step-content">
      <view class="section-card">
        <view class="section-title">订单确认</view>
        <view class="confirm-item">
          <text class="confirm-label">产品名称</text>
          <text class="confirm-value">{{ product?.product_name }}</text>
        </view>
        <view class="confirm-item">
          <text class="confirm-label">出发日期</text>
          <text class="confirm-value">{{ selectedDeparture?.departure_date }}</text>
        </view>
        <view class="confirm-item">
          <text class="confirm-label">出行人数</text>
          <text class="confirm-value">成人×{{ adultCount }} {{ childCount > 0 ? `儿童×${childCount}` : '' }}</text>
        </view>
        <view class="confirm-item" v-if="needVisaService">
          <text class="confirm-label">签证代办</text>
          <text class="confirm-value">¥{{ (visaFeeTotal / 100).toFixed(0) }}</text>
        </view>
        <view class="confirm-item" v-for="addon in addons.filter(a => selectedAddons.includes(a.id))" :key="addon.id">
          <text class="confirm-label">{{ addon.name }}</text>
          <text class="confirm-value">¥{{ (addon.price * (adultCount + childCount) / 100).toFixed(0) }}</text>
        </view>
      </view>

      <!-- Price Breakdown -->
      <view class="section-card price-card">
        <view class="price-breakdown">
          <view class="price-line">
            <text>产品费用</text>
            <text>¥{{ (productPriceTotal / 100).toFixed(2) }}</text>
          </view>
          <view class="price-line" v-if="needVisaService">
            <text>签证费用</text>
            <text>¥{{ (visaFeeTotal / 100).toFixed(2) }}</text>
          </view>
          <view class="price-line" v-if="addonsTotal > 0">
            <text>附加服务</text>
            <text>¥{{ (addonsTotal / 100).toFixed(2) }}</text>
          </view>
          <view class="price-line total">
            <text>应付总额</text>
            <text class="total-price">¥{{ (totalPrice / 100).toFixed(2) }}</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Bottom Action Bar -->
    <view class="action-bar">
      <view v-if="currentStep > 0" class="action-btn btn-prev" @click="prevStep">上一步</view>
      <view v-if="currentStep < steps.length - 1" class="action-btn btn-next" :class="{ full: currentStep === 0 }" @click="nextStep">下一步</view>
      <view v-else class="action-btn btn-submit" :class="{ disabled: submitting }" @click="submitOrder">
        {{ submitting ? '提交中...' : '确认支付' }}
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { request } from '@/shared/api/request'

const steps = ['选团期', '填护照', '选签证', '附加服务', '确认支付']
const currentStep = ref(0)
const submitting = ref(false)

// Product & Departures
const productId = ref('')
const product = ref<any>(null)
const departures = ref<any[]>([])
const selectedDeparture = ref<any>(null)
const addons = ref<any[]>([])

// Passengers
const adultCount = ref(1)
const childCount = ref(0)
const travellers = ref<any[]>([])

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

async function scanPassport(idx: number) {
  try {
    const res = await uni.chooseImage({ count: 1, sourceType: ['camera', 'album'] })
    uni.showLoading({ title: '识别中...' })
    // Call OCR API
    const ocrResult = await request<any>({
      url: '/orders/passport/ocr',
      method: 'POST',
      data: { image_url: res.tempFilePaths[0] },
    })
    if (ocrResult) {
      const t = travellers.value[idx]
      if (ocrResult.name_cn) t.name_cn = ocrResult.name_cn
      if (ocrResult.name_pinyin) t.name_pinyin = ocrResult.name_pinyin
      if (ocrResult.passport_no) t.passport_no = ocrResult.passport_no
      if (ocrResult.expiry_date) t.passport_expiry = ocrResult.expiry_date
      if (ocrResult.nationality) t.nationality = ocrResult.nationality
    }
    uni.hideLoading()
    uni.showToast({ title: '识别成功', icon: 'success' })
  } catch (err) {
    uni.hideLoading()
    console.error('OCR failed:', err)
    uni.showToast({ title: '识别失败，请手动填写', icon: 'none' })
  }
}

function nextStep() {
  if (currentStep.value === 0 && !selectedDeparture.value) {
    uni.showToast({ title: '请选择团期', icon: 'none' })
    return
  }
  if (currentStep.value === 1) {
    // Validate passport info
    for (let i = 0; i < travellers.value.length; i++) {
      const t = travellers.value[i]
      if (!t.name_cn || !t.passport_no || !t.passport_expiry) {
        uni.showToast({ title: `请完善出游人${i + 1}的护照信息`, icon: 'none' })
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
    const result = await request<any>({
      url: '/orders/outbound',
      method: 'POST',
      data: {
        product_id: Number(productId.value),
        departure_id: selectedDeparture.value.id,
        adult_count: adultCount.value,
        child_count: childCount.value,
        travellers: travellers.value,
        visa_service: needVisaService.value,
        addon_ids: selectedAddons.value,
      },
    })
    uni.showToast({ title: '下单成功', icon: 'success' })
    setTimeout(() => {
      uni.redirectTo({ url: `/pages/payment/index?orderId=${result.order_id}` })
    }, 1500)
  } catch (err: any) {
    console.error('Order submission failed:', err)
    uni.showToast({ title: err.message || '下单失败', icon: 'error' })
  } finally {
    submitting.value = false
  }
}

onLoad((options) => {
  productId.value = options?.productId || ''
  if (productId.value) {
    loadProduct()
    loadDepartures()
    loadAddons()
  }
})

async function loadProduct() {
  try {
    product.value = await request<any>({ url: `/products/outbound/${productId.value}`, method: 'GET' })
  } catch (err) { console.error(err) }
}

async function loadDepartures() {
  try {
    departures.value = await request<any[]>({ url: `/products/${productId.value}/departures`, method: 'GET' })
  } catch (err) { console.error(err) }
}

async function loadAddons() {
  try {
    addons.value = await request<any[]>({ url: `/products/${productId.value}/addons`, method: 'GET' })
  } catch (err) { console.error(err) }
}
</script>

<style scoped>
.outbound-booking {
  background: #f5f5f5;
  min-height: 100vh;
  padding-bottom: 140rpx;
}

/* Step Bar */
.step-bar {
  display: flex;
  background: #fff;
  padding: 24rpx 16rpx;
  gap: 8rpx;
}
.step-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  opacity: 0.4;
}
.step-item.active { opacity: 1; }
.step-item.done { opacity: 0.7; }
.step-dot {
  width: 44rpx;
  height: 44rpx;
  border-radius: 22rpx;
  background: #ddd;
  color: #fff;
  font-size: 24rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}
.step-item.active .step-dot { background: #1890ff; }
.step-item.done .step-dot { background: #52c41a; }
.step-label {
  font-size: 22rpx;
  color: #666;
}
.step-item.active .step-label { color: #1890ff; font-weight: 500; }

/* Section */
.step-content { padding: 20rpx; }
.section-card {
  background: #fff;
  padding: 32rpx;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
}
.section-title {
  font-size: 32rpx;
  font-weight: 600;
  color: #1a1a1a;
  margin-bottom: 24rpx;
}

/* Departure List */
.departure-list { display: flex; flex-direction: column; gap: 16rpx; }
.departure-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx;
  border: 2rpx solid #e8e8e8;
  border-radius: 12rpx;
}
.departure-item.selected { border-color: #1890ff; background: #f0f8ff; }
.departure-item.disabled { opacity: 0.4; }
.dep-date { font-size: 28rpx; color: #1a1a1a; font-weight: 500; }
.dep-info { display: flex; flex-direction: column; align-items: flex-end; gap: 4rpx; }
.dep-price { font-size: 28rpx; color: #ff4d4f; font-weight: 600; }
.dep-seats { font-size: 24rpx; color: #999; }
.dep-seats.urgent { color: #ff4d4f; }

/* Count Control */
.count-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.count-label { font-size: 28rpx; color: #333; }
.count-control { display: flex; align-items: center; gap: 24rpx; }
.count-btn {
  width: 56rpx;
  height: 56rpx;
  border-radius: 28rpx;
  background: #f0f0f0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32rpx;
  color: #333;
}
.count-value { font-size: 32rpx; font-weight: 600; min-width: 48rpx; text-align: center; }

/* Form */
.form-group { margin-bottom: 24rpx; }
.form-label { font-size: 26rpx; color: #666; margin-bottom: 8rpx; display: block; }
.form-input {
  width: 100%;
  height: 80rpx;
  border: 2rpx solid #e0e0e0;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
  box-sizing: border-box;
}
.picker-value {
  line-height: 80rpx;
  color: #999;
}

/* OCR Upload */
.ocr-upload {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 24rpx;
  background: #f0f8ff;
  border-radius: 12rpx;
  margin-bottom: 24rpx;
}
.ocr-icon { font-size: 40rpx; }
.ocr-text { font-size: 28rpx; color: #1890ff; }

/* Warning */
.warning-banner {
  background: #fff7e6;
  border: 2rpx solid #ffd591;
  border-radius: 12rpx;
  padding: 16rpx 24rpx;
  margin-top: 16rpx;
  font-size: 26rpx;
  color: #d46b08;
}

/* Visa */
.visa-free-notice {
  display: flex;
  gap: 16rpx;
  padding: 24rpx;
  background: #f6ffed;
  border-radius: 12rpx;
}
.notice-icon { font-size: 40rpx; }
.notice-title { font-size: 28rpx; color: #52c41a; font-weight: 500; display: block; }
.notice-desc { font-size: 24rpx; color: #999; margin-top: 4rpx; display: block; }
.visa-option {
  padding: 24rpx;
  border: 2rpx solid #e8e8e8;
  border-radius: 12rpx;
  margin-bottom: 16rpx;
}
.visa-option-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.visa-option-title { font-size: 28rpx; color: #333; }
.radio-dot {
  width: 40rpx;
  height: 40rpx;
  border-radius: 20rpx;
  border: 2rpx solid #ddd;
}
.radio-dot.checked { border-color: #1890ff; background: #1890ff; box-shadow: inset 0 0 0 6rpx #fff; }
.visa-detail { margin-top: 16rpx; padding-top: 16rpx; border-top: 1rpx solid #f0f0f0; }
.visa-detail-item { font-size: 26rpx; color: #666; display: block; margin-bottom: 8rpx; }

/* Addon */
.addon-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.addon-item:last-child { border-bottom: none; }
.addon-name { font-size: 28rpx; color: #333; display: block; }
.addon-desc { font-size: 24rpx; color: #999; margin-top: 4rpx; display: block; }
.addon-right { display: flex; align-items: center; gap: 16rpx; }
.addon-price { font-size: 28rpx; color: #ff4d4f; }
.checkbox-dot {
  width: 40rpx;
  height: 40rpx;
  border-radius: 8rpx;
  border: 2rpx solid #ddd;
}
.checkbox-dot.checked { border-color: #1890ff; background: #1890ff; position: relative; }
.checkbox-dot.checked::after {
  content: '✓';
  color: #fff;
  font-size: 24rpx;
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
}

/* Confirm */
.confirm-item {
  display: flex;
  justify-content: space-between;
  padding: 16rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.confirm-item:last-child { border-bottom: none; }
.confirm-label { font-size: 26rpx; color: #666; }
.confirm-value { font-size: 26rpx; color: #1a1a1a; font-weight: 500; }

/* Price Card */
.price-card { background: #fff; }
.price-breakdown { display: flex; flex-direction: column; gap: 12rpx; }
.price-line { display: flex; justify-content: space-between; font-size: 26rpx; color: #666; }
.price-line.total { padding-top: 16rpx; border-top: 2rpx solid #f0f0f0; font-size: 28rpx; color: #1a1a1a; font-weight: 600; }
.total-price { color: #ff4d4f; font-size: 36rpx; }

/* Action Bar */
.action-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  gap: 16rpx;
  padding: 16rpx 32rpx;
  padding-bottom: calc(16rpx + env(safe-area-inset-bottom));
  background: #fff;
  box-shadow: 0 -4rpx 16rpx rgba(0, 0, 0, 0.08);
}
.action-btn {
  flex: 1;
  height: 88rpx;
  line-height: 88rpx;
  text-align: center;
  border-radius: 44rpx;
  font-size: 30rpx;
  font-weight: 600;
}
.btn-prev { background: #f0f0f0; color: #666; }
.btn-next { background: #1890ff; color: #fff; }
.btn-next.full { flex: 2; }
.btn-submit { background: linear-gradient(135deg, #ff6b35, #ff4d4f); color: #fff; flex: 2; }
.btn-submit.disabled { opacity: 0.5; }

.empty-hint { text-align: center; color: #999; font-size: 28rpx; padding: 40rpx; }
</style>
