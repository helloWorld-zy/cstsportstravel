<template>
  <div class="distributor-apply-page">
    <div class="apply-hero">
      <div class="hero-content">
        <h1>成为分销推广伙伴</h1>
        <p>推广优质旅游产品，赚取丰厚佣金收益</p>
        <div class="hero-features">
          <div class="feature">
            <span class="feature-icon">💰</span>
            <span>高额佣金</span>
          </div>
          <div class="feature">
            <span class="feature-icon">👥</span>
            <span>二级分销</span>
          </div>
          <div class="feature">
            <span class="feature-icon">📊</span>
            <span>数据看板</span>
          </div>
          <div class="feature">
            <span class="feature-icon">🎯</span>
            <span>精准推广</span>
          </div>
        </div>
      </div>
    </div>

    <div class="apply-container">
      <!-- Step indicator -->
      <div class="step-indicator">
        <div
          v-for="(step, index) in steps"
          :key="index"
          class="step"
          :class="{ active: currentStep === index, completed: currentStep > index }"
        >
          <div class="step-number">{{ currentStep > index ? '✓' : index + 1 }}</div>
          <div class="step-label">{{ step }}</div>
        </div>
      </div>

      <!-- Step 0: Type Selection -->
      <div v-if="currentStep === 0" class="step-content">
        <h2>选择入驻类型</h2>
        <div class="type-cards">
          <div
            class="type-card"
            :class="{ selected: form.distributorType === 'personal' }"
            @click="form.distributorType = 'personal'"
          >
            <div class="type-icon">👤</div>
            <h3>个人分销商</h3>
            <p>适合个人推广者、自媒体、社群团长</p>
            <ul>
              <li>身份证 + 银行卡即可申请</li>
              <li>佣金直接结算至个人账户</li>
              <li>支持发展二级团队</li>
            </ul>
          </div>
          <div
            class="type-card"
            :class="{ selected: form.distributorType === 'enterprise' }"
            @click="form.distributorType = 'enterprise'"
          >
            <div class="type-icon">🏢</div>
            <h3>企业分销商</h3>
            <p>适合旅行社、MCN机构、企业营销</p>
            <ul>
              <li>营业执照 + 对公账户申请</li>
              <li>佣金结算至对公账户</li>
              <li>可开具增值税发票</li>
            </ul>
          </div>
        </div>
        <div class="step-actions">
          <button class="btn-primary" :disabled="!form.distributorType" @click="nextStep">
            下一步
          </button>
        </div>
      </div>

      <!-- Step 1: Info Form -->
      <div v-if="currentStep === 1" class="step-content">
        <h2>{{ form.distributorType === 'personal' ? '填写个人信息' : '填写企业信息' }}</h2>
        <form class="apply-form" @submit.prevent="nextStep">
          <template v-if="form.distributorType === 'personal'">
            <div class="form-group">
              <label>真实姓名 <span class="required">*</span></label>
              <input v-model="form.realName" placeholder="请输入身份证上的姓名" required />
            </div>
            <div class="form-group">
              <label>身份证号 <span class="required">*</span></label>
              <input v-model="form.idCardNumber" placeholder="请输入18位身份证号" maxlength="18" required />
            </div>
          </template>
          <template v-else>
            <div class="form-group">
              <label>企业名称 <span class="required">*</span></label>
              <input v-model="form.enterpriseName" placeholder="请输入企业全称" required />
            </div>
            <div class="form-group">
              <label>统一社会信用代码 <span class="required">*</span></label>
              <input v-model="form.creditCode" placeholder="请输入18位信用代码" maxlength="18" required />
            </div>
          </template>

          <div class="form-row">
            <div class="form-group">
              <label>手机号 <span class="required">*</span></label>
              <input v-model="form.phone" placeholder="请输入手机号" maxlength="11" required />
            </div>
            <div class="form-group">
              <label>邮箱</label>
              <input v-model="form.email" type="email" placeholder="请输入邮箱地址" />
            </div>
          </div>

          <div class="form-group">
            <label>开户银行 <span class="required">*</span></label>
            <input v-model="form.bankName" placeholder="请输入开户银行名称" required />
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>账户名称 <span class="required">*</span></label>
              <input v-model="form.bankAccountName" placeholder="请输入银行账户名称" required />
            </div>
            <div class="form-group">
              <label>银行卡号 <span class="required">*</span></label>
              <input v-model="form.bankAccountNumber" placeholder="请输入银行卡号" required />
            </div>
          </div>

          <div class="form-group">
            <label>推广渠道 <span class="required">*</span></label>
            <textarea
              v-model="form.promotionChannel"
              placeholder="请描述您的推广渠道（如：微信朋友圈、公众号、抖音、线下门店等）"
              rows="3"
              required
            ></textarea>
          </div>

          <div class="form-group">
            <label>邀请码</label>
            <input v-model="form.inviteCode" placeholder="如有邀请码请输入（选填）" />
          </div>

          <div class="step-actions">
            <button type="button" class="btn-secondary" @click="prevStep">上一步</button>
            <button type="submit" class="btn-primary">下一步</button>
          </div>
        </form>
      </div>

      <!-- Step 2: Upload -->
      <div v-if="currentStep === 2" class="step-content">
        <h2>上传证件</h2>
        <div class="upload-section">
          <template v-if="form.distributorType === 'personal'">
            <div class="upload-group">
              <label>身份证正面 <span class="required">*</span></label>
              <div class="upload-area" @click="triggerUpload('idCardFront')">
                <div v-if="idCardFrontPreview" class="upload-preview">
                  <img :src="idCardFrontPreview" alt="身份证正面" />
                </div>
                <div v-else class="upload-placeholder">
                  <span class="upload-icon">📷</span>
                  <span>点击上传身份证人像面</span>
                </div>
              </div>
              <input type="file" ref="idCardFrontInput" accept="image/*" hidden @change="handleUpload($event, 'idCardFront')" />
            </div>
            <div class="upload-group">
              <label>身份证反面 <span class="required">*</span></label>
              <div class="upload-area" @click="triggerUpload('idCardBack')">
                <div v-if="idCardBackPreview" class="upload-preview">
                  <img :src="idCardBackPreview" alt="身份证反面" />
                </div>
                <div v-else class="upload-placeholder">
                  <span class="upload-icon">📷</span>
                  <span>点击上传身份证国徽面</span>
                </div>
              </div>
              <input type="file" ref="idCardBackInput" accept="image/*" hidden @change="handleUpload($event, 'idCardBack')" />
            </div>
          </template>
          <template v-else>
            <div class="upload-group">
              <label>营业执照 <span class="required">*</span></label>
              <div class="upload-area" @click="triggerUpload('businessLicense')">
                <div v-if="businessLicensePreview" class="upload-preview">
                  <img :src="businessLicensePreview" alt="营业执照" />
                </div>
                <div v-else class="upload-placeholder">
                  <span class="upload-icon">📷</span>
                  <span>点击上传营业执照照片</span>
                </div>
              </div>
              <input type="file" ref="businessLicenseInput" accept="image/*" hidden @change="handleUpload($event, 'businessLicense')" />
            </div>
          </template>
        </div>
        <div class="step-actions">
          <button class="btn-secondary" @click="prevStep">上一步</button>
          <button class="btn-primary" :disabled="!canSubmitUpload" @click="nextStep">下一步</button>
        </div>
      </div>

      <!-- Step 3: Confirm -->
      <div v-if="currentStep === 3" class="step-content">
        <h2>确认信息</h2>
        <div class="confirm-card">
          <div class="confirm-row">
            <span class="confirm-label">入驻类型</span>
            <span class="confirm-value">{{ form.distributorType === 'personal' ? '个人分销商' : '企业分销商' }}</span>
          </div>
          <div v-if="form.distributorType === 'personal'" class="confirm-row">
            <span class="confirm-label">真实姓名</span>
            <span class="confirm-value">{{ form.realName }}</span>
          </div>
          <div v-if="form.distributorType === 'enterprise'" class="confirm-row">
            <span class="confirm-label">企业名称</span>
            <span class="confirm-value">{{ form.enterpriseName }}</span>
          </div>
          <div class="confirm-row">
            <span class="confirm-label">手机号</span>
            <span class="confirm-value">{{ form.phone }}</span>
          </div>
          <div class="confirm-row">
            <span class="confirm-label">开户银行</span>
            <span class="confirm-value">{{ form.bankName }}</span>
          </div>
          <div class="confirm-row">
            <span class="confirm-label">推广渠道</span>
            <span class="confirm-value">{{ form.promotionChannel }}</span>
          </div>
        </div>
        <div class="submit-notice">
          <p>📋 提交后将进入人工审核，审核结果将通过短信通知您。</p>
          <p>审核通过后即可登录分销商中心开始推广。</p>
        </div>
        <div class="step-actions">
          <button class="btn-secondary" @click="prevStep">上一步</button>
          <button class="btn-primary" :disabled="submitting" @click="handleSubmit">
            {{ submitting ? '提交中...' : '提交申请' }}
          </button>
        </div>
      </div>

      <!-- Login link -->
      <div class="login-link">
        已有账号？<NuxtLink to="/distributor/login">立即登录</NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

definePageMeta({
  layout: 'default',
})

const steps = ['选择类型', '填写信息', '上传证件', '提交审核']
const currentStep = ref(0)
const submitting = ref(false)

const idCardFrontInput = ref<HTMLInputElement>()
const idCardBackInput = ref<HTMLInputElement>
const businessLicenseInput = ref<HTMLInputElement>()
const idCardFrontPreview = ref('')
const idCardBackPreview = ref('')
const businessLicensePreview = ref('')

const idCardFrontFile = ref<File | null>(null)
const idCardBackFile = ref<File | null>(null)
const businessLicenseFile = ref<File | null>(null)

const form = ref({
  distributorType: '' as string,
  realName: '',
  idCardNumber: '',
  enterpriseName: '',
  creditCode: '',
  phone: '',
  email: '',
  bankName: '',
  bankAccountName: '',
  bankAccountNumber: '',
  promotionChannel: '',
  inviteCode: '',
})

const canSubmitUpload = computed(() => {
  if (form.value.distributorType === 'personal') {
    return !!idCardFrontFile.value && !!idCardBackFile.value
  }
  return !!businessLicenseFile.value
})

function nextStep() {
  if (currentStep.value < 3) currentStep.value++
}

function prevStep() {
  if (currentStep.value > 0) currentStep.value--
}

function triggerUpload(field: string) {
  const inputMap: Record<string, HTMLInputElement | undefined> = {
    idCardFront: idCardFrontInput.value,
    idCardBack: idCardBackInput.value,
    businessLicense: businessLicenseInput.value,
  }
  inputMap[field]?.click()
}

function handleUpload(event: Event, field: string) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    const result = e.target?.result as string
    switch (field) {
      case 'idCardFront':
        idCardFrontFile.value = file
        idCardFrontPreview.value = result
        break
      case 'idCardBack':
        idCardBackFile.value = file
        idCardBackPreview.value = result
        break
      case 'businessLicense':
        businessLicenseFile.value = file
        businessLicensePreview.value = result
        break
    }
  }
  reader.readAsDataURL(file)
}

async function handleSubmit() {
  submitting.value = true
  try {
    const formData = new FormData()
    formData.append('distributorType', form.value.distributorType)
    formData.append('phone', form.value.phone)

    if (form.value.distributorType === 'personal') {
      formData.append('realName', form.value.realName)
      formData.append('idCardNumber', form.value.idCardNumber)
      if (idCardFrontFile.value) formData.append('idCardFront', idCardFrontFile.value)
      if (idCardBackFile.value) formData.append('idCardBack', idCardBackFile.value)
    } else {
      formData.append('enterpriseName', form.value.enterpriseName)
      formData.append('creditCode', form.value.creditCode)
      if (businessLicenseFile.value) formData.append('businessLicense', businessLicenseFile.value)
    }

    if (form.value.email) formData.append('email', form.value.email)
    formData.append('bankName', form.value.bankName)
    formData.append('bankAccountName', form.value.bankAccountName)
    formData.append('bankAccountNumber', form.value.bankAccountNumber)
    formData.append('promotionChannel', form.value.promotionChannel)
    if (form.value.inviteCode) formData.append('inviteCode', form.value.inviteCode)

    await $fetch('/api/v2/distributors/apply', {
      method: 'POST',
      body: formData,
    })

    alert('申请提交成功！请等待审核通知。')
    navigateTo('/distributor/login')
  } catch (err: any) {
    alert(err.data?.message || '提交失败，请重试')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.distributor-apply-page {
  min-height: 100vh;
  background: #f8fafc;
}

.apply-hero {
  background: linear-gradient(135deg, #1e3a5f 0%, #0d2137 50%, #162033 100%);
  padding: 60px 24px;
  text-align: center;
}

.hero-content h1 {
  font-size: 36px;
  font-weight: 800;
  color: #fff;
  margin: 0 0 12px;
}

.hero-content p {
  font-size: 16px;
  color: #94a3b8;
  margin: 0 0 32px;
}

.hero-features {
  display: flex;
  justify-content: center;
  gap: 40px;
}

.feature {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #e2e8f0;
  font-size: 14px;
  font-weight: 500;
}

.feature-icon {
  font-size: 24px;
}

.apply-container {
  max-width: 720px;
  margin: -30px auto 40px;
  padding: 0 24px;
}

.step-indicator {
  display: flex;
  justify-content: center;
  gap: 48px;
  margin-bottom: 40px;
  background: #fff;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
}

.step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.step-number {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: #e2e8f0;
  color: #64748b;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 14px;
  transition: all 0.3s;
}

.step.active .step-number {
  background: #3b82f6;
  color: #fff;
}

.step.completed .step-number {
  background: #059669;
  color: #fff;
}

.step-label {
  font-size: 13px;
  color: #64748b;
}

.step.active .step-label {
  color: #3b82f6;
  font-weight: 600;
}

.step-content {
  background: #fff;
  border-radius: 16px;
  padding: 32px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  margin-bottom: 24px;
}

.step-content h2 {
  font-size: 20px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 24px;
}

.type-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 32px;
}

.type-card {
  padding: 24px;
  border: 2px solid #e2e8f0;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s;
}

.type-card:hover {
  border-color: #93c5fd;
}

.type-card.selected {
  border-color: #3b82f6;
  background: #eff6ff;
}

.type-icon {
  font-size: 32px;
  margin-bottom: 12px;
}

.type-card h3 {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 8px;
}

.type-card p {
  font-size: 13px;
  color: #64748b;
  margin: 0 0 16px;
}

.type-card ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.type-card li {
  font-size: 13px;
  color: #475569;
  padding: 4px 0;
  padding-left: 20px;
  position: relative;
}

.type-card li::before {
  content: '✓';
  position: absolute;
  left: 0;
  color: #059669;
  font-weight: 700;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #334155;
  margin-bottom: 8px;
}

.required {
  color: #ef4444;
}

.form-group input,
.form-group textarea {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 14px;
  color: #1e293b;
  transition: border-color 0.2s;
  box-sizing: border-box;
}

.form-group input:focus,
.form-group textarea:focus {
  outline: none;
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.upload-section {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
  margin-bottom: 32px;
}

.upload-group label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #334155;
  margin-bottom: 8px;
}

.upload-area {
  border: 2px dashed #e2e8f0;
  border-radius: 12px;
  padding: 32px;
  text-align: center;
  cursor: pointer;
  transition: border-color 0.2s;
  min-height: 160px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.upload-area:hover {
  border-color: #3b82f6;
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #64748b;
  font-size: 13px;
}

.upload-icon {
  font-size: 32px;
}

.upload-preview img {
  max-width: 100%;
  max-height: 160px;
  border-radius: 8px;
}

.confirm-card {
  background: #f8fafc;
  border-radius: 12px;
  padding: 24px;
  margin-bottom: 24px;
}

.confirm-row {
  display: flex;
  padding: 12px 0;
  border-bottom: 1px solid #e2e8f0;
}

.confirm-row:last-child {
  border-bottom: none;
}

.confirm-label {
  width: 120px;
  font-size: 14px;
  color: #64748b;
  flex-shrink: 0;
}

.confirm-value {
  font-size: 14px;
  color: #1e293b;
  font-weight: 500;
}

.submit-notice {
  background: #eff6ff;
  border-radius: 8px;
  padding: 16px;
  margin-bottom: 24px;
}

.submit-notice p {
  font-size: 14px;
  color: #1e40af;
  margin: 4px 0;
}

.step-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
}

.btn-primary {
  padding: 12px 32px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-primary:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.3);
}

.btn-primary:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-secondary {
  padding: 12px 32px;
  background: #fff;
  color: #475569;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: #f8fafc;
}

.login-link {
  text-align: center;
  font-size: 14px;
  color: #64748b;
  margin-top: 16px;
}

.login-link a {
  color: #3b82f6;
  text-decoration: none;
  font-weight: 600;
}

@media (max-width: 768px) {
  .hero-features {
    flex-wrap: wrap;
    gap: 16px;
  }

  .type-cards {
    grid-template-columns: 1fr;
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .upload-section {
    grid-template-columns: 1fr;
  }
}
</style>
