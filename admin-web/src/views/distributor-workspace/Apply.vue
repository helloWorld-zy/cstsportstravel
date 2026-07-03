<template>
  <div class="distributor-apply">
    <el-card class="apply-card">
      <div class="brand">
        <div class="brand-icon">分</div>
        <h2>分销商入驻申请</h2>
        <p class="subtitle">成为我们的推广合作伙伴</p>
      </div>

      <!-- Step indicator -->
      <el-steps :active="currentStep" finish-status="success" class="steps">
        <el-step title="选择类型" />
        <el-step title="填写信息" />
        <el-step title="上传证件" />
        <el-step title="提交审核" />
      </el-steps>

      <el-form
        :model="form"
        :rules="rules"
        ref="formRef"
        label-width="100px"
        class="apply-form"
      >
        <!-- Step 0: Type Selection -->
        <div v-show="currentStep === 0" class="step-content">
          <h3 class="step-title">选择入驻类型</h3>
          <div class="type-cards">
            <div
              class="type-card"
              :class="{ active: form.distributorType === 'personal' }"
              @click="form.distributorType = 'personal'"
            >
              <el-icon class="type-icon"><User /></el-icon>
              <h4>个人分销商</h4>
              <p>适合个人推广者、自媒体、社群团长</p>
              <ul>
                <li>身份证 + 银行卡即可申请</li>
                <li>佣金直接结算至个人账户</li>
                <li>支持发展二级团队</li>
              </ul>
            </div>
            <div
              class="type-card"
              :class="{ active: form.distributorType === 'enterprise' }"
              @click="form.distributorType = 'enterprise'"
            >
              <el-icon class="type-icon"><OfficeBuilding /></el-icon>
              <h4>企业分销商</h4>
              <p>适合旅行社、MCN机构、企业营销</p>
              <ul>
                <li>营业执照 + 对公账户申请</li>
                <li>佣金结算至对公账户</li>
                <li>可开具增值税发票</li>
              </ul>
            </div>
          </div>
        </div>

        <!-- Step 1: Basic Info -->
        <div v-show="currentStep === 1" class="step-content">
          <h3 class="step-title">
            {{ form.distributorType === 'personal' ? '个人信息' : '企业信息' }}
          </h3>

          <!-- Personal fields -->
          <template v-if="form.distributorType === 'personal'">
            <el-form-item label="真实姓名" prop="realName">
              <el-input v-model="form.realName" placeholder="请输入身份证上的姓名" />
            </el-form-item>
            <el-form-item label="身份证号" prop="idCardNumber">
              <el-input v-model="form.idCardNumber" placeholder="请输入18位身份证号" maxlength="18" />
            </el-form-item>
          </template>

          <!-- Enterprise fields -->
          <template v-else>
            <el-form-item label="企业名称" prop="enterpriseName">
              <el-input v-model="form.enterpriseName" placeholder="请输入企业全称" />
            </el-form-item>
            <el-form-item label="信用代码" prop="creditCode">
              <el-input v-model="form.creditCode" placeholder="请输入统一社会信用代码" maxlength="18" />
            </el-form-item>
          </template>

          <!-- Common fields -->
          <el-form-item label="手机号" prop="phone">
            <el-input v-model="form.phone" placeholder="请输入手机号" maxlength="11" />
          </el-form-item>
          <el-form-item label="邮箱" prop="email">
            <el-input v-model="form.email" placeholder="请输入邮箱地址" />
          </el-form-item>
          <el-form-item label="开户银行" prop="bankName">
            <el-input v-model="form.bankName" placeholder="请输入开户银行名称" />
          </el-form-item>
          <el-form-item label="账户名称" prop="bankAccountName">
            <el-input v-model="form.bankAccountName" placeholder="请输入银行账户名称" />
          </el-form-item>
          <el-form-item label="银行卡号" prop="bankAccountNumber">
            <el-input v-model="form.bankAccountNumber" placeholder="请输入银行卡号" />
          </el-form-item>
          <el-form-item label="推广渠道" prop="promotionChannel">
            <el-input
              v-model="form.promotionChannel"
              type="textarea"
              :rows="3"
              placeholder="请描述您的推广渠道（如：微信朋友圈、公众号、抖音、线下门店等）"
            />
          </el-form-item>
          <el-form-item label="邀请码">
            <el-input v-model="form.inviteCode" placeholder="如有邀请码请输入（选填）" />
          </el-form-item>
        </div>

        <!-- Step 2: Document Upload -->
        <div v-show="currentStep === 2" class="step-content">
          <h3 class="step-title">上传证件</h3>

          <!-- Personal uploads -->
          <template v-if="form.distributorType === 'personal'">
            <el-form-item label="身份证正面" prop="idCardFront">
              <el-upload
                class="id-upload"
                :auto-upload="false"
                :limit="1"
                accept="image/*"
                :on-change="(file: any) => handleFileChange(file, 'idCardFront')"
                :file-list="idCardFrontList"
              >
                <el-icon class="upload-icon"><Plus /></el-icon>
                <template #tip>
                  <div class="upload-tip">请上传身份证人像面照片</div>
                </template>
              </el-upload>
            </el-form-item>
            <el-form-item label="身份证反面" prop="idCardBack">
              <el-upload
                class="id-upload"
                :auto-upload="false"
                :limit="1"
                accept="image/*"
                :on-change="(file: any) => handleFileChange(file, 'idCardBack')"
                :file-list="idCardBackList"
              >
                <el-icon class="upload-icon"><Plus /></el-icon>
                <template #tip>
                  <div class="upload-tip">请上传身份证国徽面照片</div>
                </template>
              </el-upload>
            </el-form-item>
          </template>

          <!-- Enterprise uploads -->
          <template v-else>
            <el-form-item label="营业执照" prop="businessLicense">
              <el-upload
                class="id-upload"
                :auto-upload="false"
                :limit="1"
                accept="image/*"
                :on-change="(file: any) => handleFileChange(file, 'businessLicense')"
                :file-list="businessLicenseList"
              >
                <el-icon class="upload-icon"><Plus /></el-icon>
                <template #tip>
                  <div class="upload-tip">请上传营业执照照片</div>
                </template>
              </el-upload>
            </el-form-item>
          </template>
        </div>

        <!-- Step 3: Confirm & Submit -->
        <div v-show="currentStep === 3" class="step-content">
          <h3 class="step-title">确认信息</h3>
          <el-descriptions :column="1" border class="confirm-info">
            <el-descriptions-item label="入驻类型">
              {{ form.distributorType === 'personal' ? '个人分销商' : '企业分销商' }}
            </el-descriptions-item>
            <el-descriptions-item v-if="form.distributorType === 'personal'" label="真实姓名">
              {{ form.realName }}
            </el-descriptions-item>
            <el-descriptions-item v-if="form.distributorType === 'personal'" label="身份证号">
              {{ maskIdCard(form.idCardNumber) }}
            </el-descriptions-item>
            <el-descriptions-item v-if="form.distributorType === 'enterprise'" label="企业名称">
              {{ form.enterpriseName }}
            </el-descriptions-item>
            <el-descriptions-item v-if="form.distributorType === 'enterprise'" label="信用代码">
              {{ form.creditCode }}
            </el-descriptions-item>
            <el-descriptions-item label="手机号">{{ form.phone }}</el-descriptions-item>
            <el-descriptions-item label="邮箱">{{ form.email }}</el-descriptions-item>
            <el-descriptions-item label="开户银行">{{ form.bankName }}</el-descriptions-item>
            <el-descriptions-item label="账户名称">{{ form.bankAccountName }}</el-descriptions-item>
            <el-descriptions-item label="银行卡号">
              {{ maskBankCard(form.bankAccountNumber) }}
            </el-descriptions-item>
            <el-descriptions-item label="推广渠道">{{ form.promotionChannel }}</el-descriptions-item>
          </el-descriptions>

          <el-alert
            type="info"
            show-icon
            :closable="false"
            class="submit-tip"
          >
            <template #title>
              提交后将进入人工审核，审核结果将通过短信通知您。审核通过后即可登录分销商中心。
            </template>
          </el-alert>
        </div>
      </el-form>

      <!-- Navigation buttons -->
      <div class="step-actions">
        <el-button v-if="currentStep > 0" @click="currentStep--">上一步</el-button>
        <el-button
          v-if="currentStep < 3"
          type="primary"
          @click="handleNext"
          :disabled="!canProceed"
        >
          下一步
        </el-button>
        <el-button
          v-if="currentStep === 3"
          type="primary"
          :loading="submitting"
          @click="handleSubmit"
        >
          提交申请
        </el-button>
      </div>

      <div class="apply-footer">
        <span>已有账号？</span>
        <router-link to="/distributor/login">立即登录</router-link>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { User, OfficeBuilding, Plus } from '@element-plus/icons-vue'
import type { FormInstance, FormRules, UploadFile } from 'element-plus'
import { distributorApi } from '@/api/distributor/request'

const router = useRouter()
const formRef = ref<FormInstance>()
const currentStep = ref(0)
const submitting = ref(false)

const idCardFrontList = ref<UploadFile[]>([])
const idCardBackList = ref<UploadFile[]>([])
const businessLicenseList = ref<UploadFile[]>([])

// Raw file references for upload
const idCardFrontFile = ref<File | null>(null)
const idCardBackFile = ref<File | null>(null)
const businessLicenseFile = ref<File | null>(null)

const form = reactive({
  distributorType: 'personal' as 'personal' | 'enterprise',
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

const rules = computed<FormRules>(() => {
  const base: FormRules = {
    phone: [
      { required: true, message: '请输入手机号', trigger: 'blur' },
      { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' },
    ],
    email: [
      { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' },
    ],
    bankName: [{ required: true, message: '请输入开户银行', trigger: 'blur' }],
    bankAccountName: [{ required: true, message: '请输入账户名称', trigger: 'blur' }],
    bankAccountNumber: [
      { required: true, message: '请输入银行卡号', trigger: 'blur' },
      { pattern: /^\d{16,19}$/, message: '请输入正确的银行卡号', trigger: 'blur' },
    ],
    promotionChannel: [{ required: true, message: '请描述推广渠道', trigger: 'blur' }],
  }

  if (form.distributorType === 'personal') {
    return {
      ...base,
      realName: [{ required: true, message: '请输入真实姓名', trigger: 'blur' }],
      idCardNumber: [
        { required: true, message: '请输入身份证号', trigger: 'blur' },
        { pattern: /^\d{17}[\dXx]$/, message: '请输入正确的身份证号', trigger: 'blur' },
      ],
    }
  }

  return {
    ...base,
    enterpriseName: [{ required: true, message: '请输入企业名称', trigger: 'blur' }],
    creditCode: [
      { required: true, message: '请输入统一社会信用代码', trigger: 'blur' },
      { pattern: /^[0-9A-HJ-NPQRTUWXY]{2}\d{6}[0-9A-HJ-NPQRTUWXY]{10}$/, message: '请输入正确的信用代码', trigger: 'blur' },
    ],
  }
})

const canProceed = computed(() => {
  switch (currentStep.value) {
    case 0:
      return !!form.distributorType
    case 1:
      // Basic validation — detailed validation on submit
      return form.phone && (form.distributorType === 'personal' ? form.realName && form.idCardNumber : form.enterpriseName && form.creditCode)
    case 2:
      return form.distributorType === 'personal'
        ? !!idCardFrontFile.value && !!idCardBackFile.value
        : !!businessLicenseFile.value
    default:
      return true
  }
})

function handleFileChange(file: UploadFile, field: string) {
  const rawFile = file.raw
  if (!rawFile) return

  switch (field) {
    case 'idCardFront':
      idCardFrontFile.value = rawFile
      break
    case 'idCardBack':
      idCardBackFile.value = rawFile
      break
    case 'businessLicense':
      businessLicenseFile.value = rawFile
      break
  }
}

function maskIdCard(id: string): string {
  if (!id || id.length < 8) return id
  return id.substring(0, 4) + '****' + id.substring(id.length - 4)
}

function maskBankCard(card: string): string {
  if (!card || card.length < 8) return card
  return card.substring(0, 4) + ' **** **** ' + card.substring(card.length - 4)
}

async function handleNext() {
  if (currentStep.value === 1 && formRef.value) {
    try {
      await formRef.value.validate()
    } catch {
      ElMessage.warning('请填写完整信息')
      return
    }
  }
  currentStep.value++
}

async function handleSubmit() {
  submitting.value = true
  try {
    const formData = new FormData()
    formData.append('distributorType', form.distributorType)
    formData.append('phone', form.phone)

    if (form.distributorType === 'personal') {
      formData.append('realName', form.realName)
      formData.append('idCardNumber', form.idCardNumber)
      if (idCardFrontFile.value) formData.append('idCardFront', idCardFrontFile.value)
      if (idCardBackFile.value) formData.append('idCardBack', idCardBackFile.value)
    } else {
      formData.append('enterpriseName', form.enterpriseName)
      formData.append('creditCode', form.creditCode)
      if (businessLicenseFile.value) formData.append('businessLicense', businessLicenseFile.value)
    }

    if (form.email) formData.append('email', form.email)
    formData.append('bankName', form.bankName)
    formData.append('bankAccountName', form.bankAccountName)
    formData.append('bankAccountNumber', form.bankAccountNumber)
    formData.append('promotionChannel', form.promotionChannel)
    if (form.inviteCode) formData.append('inviteCode', form.inviteCode)

    await distributorApi.upload('/distributors/apply', formData)
    ElMessage.success('申请提交成功！请等待审核通知')
    router.push('/distributor/login')
  } catch (err: any) {
    ElMessage.error(err.message || '提交失败，请重试')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.distributor-apply {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  padding: 40px 20px;
  background: linear-gradient(135deg, #1e3a5f 0%, #0d2137 50%, #162033 100%);
}

.apply-card {
  width: 720px;
  padding: 32px 24px;
  border-radius: 20px !important;
  border: 1px solid rgba(255, 255, 255, 0.08) !important;
  background: rgba(15, 23, 42, 0.85) !important;
  backdrop-filter: blur(20px);
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5) !important;
}

.brand {
  text-align: center;
  margin-bottom: 32px;
}

.brand-icon {
  width: 56px;
  height: 56px;
  border-radius: 14px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 24px;
  font-weight: 800;
  margin: 0 auto 16px;
}

.brand h2 {
  font-size: 24px;
  font-weight: 800;
  margin: 0 0 8px;
  background: linear-gradient(135deg, #60a5fa 0%, #818cf8 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.brand .subtitle {
  font-size: 13px;
  color: #64748b;
  margin: 0;
}

.steps {
  margin-bottom: 32px;
}

.step-content {
  min-height: 300px;
}

.step-title {
  font-size: 18px;
  font-weight: 700;
  color: #e2e8f0;
  margin: 0 0 24px;
}

.type-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
}

.type-card {
  padding: 24px;
  border-radius: 12px;
  border: 2px solid rgba(255, 255, 255, 0.1);
  background: rgba(30, 41, 59, 0.5);
  cursor: pointer;
  transition: all 0.3s;
}

.type-card:hover {
  border-color: rgba(96, 165, 250, 0.3);
  background: rgba(30, 41, 59, 0.8);
}

.type-card.active {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.1);
  box-shadow: 0 0 20px rgba(59, 130, 246, 0.15);
}

.type-icon {
  font-size: 32px;
  color: #60a5fa;
  margin-bottom: 12px;
}

.type-card h4 {
  font-size: 16px;
  font-weight: 700;
  color: #e2e8f0;
  margin: 0 0 8px;
}

.type-card p {
  font-size: 13px;
  color: #94a3b8;
  margin: 0 0 16px;
}

.type-card ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.type-card li {
  font-size: 12px;
  color: #64748b;
  padding: 4px 0;
  padding-left: 16px;
  position: relative;
}

.type-card li::before {
  content: '✓';
  position: absolute;
  left: 0;
  color: #3b82f6;
  font-weight: 700;
}

.id-upload :deep(.el-upload) {
  border: 2px dashed rgba(255, 255, 255, 0.15);
  border-radius: 12px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  width: 200px;
  height: 140px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: border-color 0.3s;
}

.id-upload :deep(.el-upload:hover) {
  border-color: #3b82f6;
}

.upload-icon {
  font-size: 32px;
  color: #64748b;
}

.upload-tip {
  font-size: 12px;
  color: #64748b;
  margin-top: 8px;
}

.confirm-info {
  margin-bottom: 24px;
}

.submit-tip {
  margin-top: 16px;
}

.step-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  margin-top: 32px;
  padding-top: 24px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

.apply-footer {
  text-align: center;
  margin-top: 24px;
  font-size: 13px;
  color: #64748b;
}

.apply-footer a {
  color: #60a5fa;
  text-decoration: none;
  margin-left: 4px;
}

/* Dark theme overrides */
.apply-card :deep(.el-input__wrapper),
.apply-card :deep(.el-textarea__inner) {
  background-color: rgba(30, 41, 59, 0.6) !important;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.1) inset !important;
}

.apply-card :deep(.el-input__inner),
.apply-card :deep(.el-textarea__inner) {
  color: #fff !important;
}

.apply-card :deep(.el-form-item__label) {
  color: #94a3b8 !important;
}

.apply-card :deep(.el-step__title) {
  color: #64748b !important;
}

.apply-card :deep(.el-step__title.is-process),
.apply-card :deep(.el-step__title.is-finish) {
  color: #60a5fa !important;
}

.apply-card :deep(.el-descriptions__label) {
  color: #94a3b8 !important;
  background: rgba(30, 41, 59, 0.5) !important;
}

.apply-card :deep(.el-descriptions__content) {
  color: #e2e8f0 !important;
  background: rgba(30, 41, 59, 0.3) !important;
}
</style>
