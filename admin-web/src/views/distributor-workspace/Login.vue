<template>
  <div class="distributor-login">
    <el-card class="login-card">
      <div class="brand">
        <div class="brand-icon">分</div>
        <h2>分销商中心</h2>
        <p class="subtitle">Distributor Center</p>
      </div>

      <el-form
        :model="form"
        :rules="rules"
        ref="formRef"
        @submit.prevent="handleLogin"
      >
        <!-- Phone number -->
        <el-form-item prop="phone">
          <el-input
            v-model="form.phone"
            placeholder="请输入手机号"
            prefix-icon="Phone"
            maxlength="11"
            :disabled="loading"
          />
        </el-form-item>

        <!-- SMS code with countdown -->
        <el-form-item prop="code">
          <div class="code-row">
            <el-input
              v-model="form.code"
              placeholder="请输入验证码"
              prefix-icon="Message"
              maxlength="6"
              :disabled="loading"
              @keyup.enter="handleLogin"
            />
            <el-button
              type="primary"
              :disabled="countdown > 0 || !isPhoneValid"
              @click="handleSendCode"
              :loading="sendingCode"
              class="code-btn"
            >
              {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
            </el-button>
          </div>
        </el-form-item>

        <el-form-item>
          <el-button
            type="primary"
            :loading="loading"
            @click="handleLogin"
            class="login-btn"
          >
            登录
          </el-button>
        </el-form-item>
      </el-form>

      <div class="login-links">
        <router-link to="/distributor/apply" class="apply-link">
          还没有账号？立即申请入驻
        </router-link>
      </div>

      <div class="login-footer">
        <span>© 2026 山海体育旅游 分销商中心</span>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onBeforeUnmount } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { useDistributorStore } from '@/stores/distributor'

const router = useRouter()
const route = useRoute()
const distributorStore = useDistributorStore()
const formRef = ref<FormInstance>()
const loading = ref(false)
const sendingCode = ref(false)
const countdown = ref(0)
let countdownTimer: ReturnType<typeof setInterval> | null = null

const form = reactive({
  phone: '',
  code: '',
})

const isPhoneValid = computed(() => /^1[3-9]\d{9}$/.test(form.phone))

const rules: FormRules = {
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' },
  ],
  code: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { pattern: /^\d{4,6}$/, message: '验证码为4-6位数字', trigger: 'blur' },
  ],
}

/**
 * Send SMS verification code with 60s countdown.
 */
const handleSendCode = async () => {
  if (!isPhoneValid.value) return

  sendingCode.value = true
  try {
    await distributorStore.sendSmsCode(form.phone)
    ElMessage.success('验证码已发送')
    countdown.value = 60
    countdownTimer = setInterval(() => {
      countdown.value--
      if (countdown.value <= 0) {
        clearInterval(countdownTimer!)
        countdownTimer = null
      }
    }, 1000)
  } catch (err: any) {
    ElMessage.error(err.message || '发送验证码失败')
  } finally {
    sendingCode.value = false
  }
}

/**
 * Login with phone + SMS code.
 * Distributor center auth — completely isolated from admin and supplier auth.
 */
const handleLogin = async () => {
  if (!formRef.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }

  loading.value = true
  try {
    await distributorStore.login(form.phone, form.code)
    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/distributor/dashboard'
    router.push(redirect)
  } catch (err: any) {
    ElMessage.error(err.message || '登录失败')
  } finally {
    loading.value = false
  }
}

onBeforeUnmount(() => {
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>

<style scoped>
.distributor-login {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background: linear-gradient(135deg, #1e3a5f 0%, #0d2137 50%, #162033 100%);
  position: relative;
  overflow: hidden;
}

.distributor-login::before {
  content: '';
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: radial-gradient(circle at 30% 70%, rgba(59, 130, 246, 0.08) 0%, transparent 50%),
              radial-gradient(circle at 70% 30%, rgba(99, 102, 241, 0.06) 0%, transparent 50%);
  pointer-events: none;
}

.login-card {
  width: 440px;
  padding: 24px 16px;
  border-radius: 20px !important;
  border: 1px solid rgba(255, 255, 255, 0.08) !important;
  background: rgba(15, 23, 42, 0.85) !important;
  backdrop-filter: blur(20px);
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5) !important;
  z-index: 1;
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
  box-shadow: 0 8px 24px rgba(59, 130, 246, 0.3);
}

.brand h2 {
  font-size: 26px;
  font-weight: 800;
  margin: 0 0 8px;
  background: linear-gradient(135deg, #60a5fa 0%, #818cf8 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  letter-spacing: 1px;
}

.brand .subtitle {
  font-size: 13px;
  color: #64748b;
  margin: 0;
  letter-spacing: 0.5px;
}

.code-row {
  display: flex;
  gap: 12px;
  width: 100%;
}

.code-row .el-input {
  flex: 1;
}

.code-btn {
  width: 120px !important;
  flex-shrink: 0;
}

.login-btn {
  width: 100%;
  height: 44px !important;
  border-radius: 8px !important;
  font-size: 15px;
  font-weight: 600;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%) !important;
  border: none !important;
  box-shadow: 0 4px 14px rgba(59, 130, 246, 0.3) !important;
  transition: all 0.2s !important;
}

.login-btn:hover {
  opacity: 0.95;
  transform: translateY(-0.5px);
  box-shadow: 0 6px 20px rgba(59, 130, 246, 0.4) !important;
}

.login-links {
  text-align: center;
  margin-top: 16px;
}

.apply-link {
  color: #60a5fa;
  font-size: 13px;
  text-decoration: none;
  transition: color 0.2s;
}

.apply-link:hover {
  color: #818cf8;
}

.login-footer {
  text-align: center;
  margin-top: 24px;
  font-size: 12px;
  color: #475569;
}

/* Dark theme input overrides */
.login-card :deep(.el-input__wrapper) {
  background-color: rgba(30, 41, 59, 0.6) !important;
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.1) inset !important;
}

.login-card :deep(.el-input__inner) {
  color: #fff !important;
}

.login-card :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px #60a5fa inset, 0 0 0 3px rgba(96, 165, 250, 0.2) !important;
}
</style>
