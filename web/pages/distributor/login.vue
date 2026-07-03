<template>
  <div class="distributor-login-page">
    <div class="login-container">
      <div class="login-card">
        <div class="brand">
          <div class="brand-icon">分</div>
          <h2>分销商中心</h2>
          <p class="subtitle">使用手机号 + 验证码登录</p>
        </div>

        <form class="login-form" @submit.prevent="handleLogin">
          <div class="form-group">
            <label>手机号</label>
            <input
              v-model="form.phone"
              type="tel"
              placeholder="请输入手机号"
              maxlength="11"
              required
            />
          </div>

          <div class="form-group">
            <label>验证码</label>
            <div class="code-row">
              <input
                v-model="form.code"
                placeholder="请输入验证码"
                maxlength="6"
                required
              />
              <button
                type="button"
                class="code-btn"
                :disabled="countdown > 0 || !isPhoneValid"
                @click="handleSendCode"
              >
                {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
              </button>
            </div>
          </div>

          <button type="submit" class="login-btn" :disabled="loading">
            {{ loading ? '登录中...' : '登录' }}
          </button>
        </form>

        <div class="login-links">
          <NuxtLink to="/distributor/apply" class="apply-link">
            还没有账号？立即申请入驻
          </NuxtLink>
        </div>

        <div class="login-footer">
          <span>© 2026 山海体育旅游 分销商中心</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

definePageMeta({
  layout: 'default',
})

const form = ref({
  phone: '',
  code: '',
})

const loading = ref(false)
const countdown = ref(0)
let countdownTimer: ReturnType<typeof setInterval> | null = null

const isPhoneValid = computed(() => /^1[3-9]\d{9}$/.test(form.value.phone))

async function handleSendCode() {
  if (!isPhoneValid.value) return

  try {
    await $fetch('/api/v2/distributor/auth/sms-code', {
      method: 'POST',
      body: { phone: form.value.phone },
    })

    countdown.value = 60
    countdownTimer = setInterval(() => {
      countdown.value--
      if (countdown.value <= 0 && countdownTimer) {
        clearInterval(countdownTimer)
        countdownTimer = null
      }
    }, 1000)
  } catch (err: any) {
    alert(err.data?.message || '发送验证码失败')
  }
}

async function handleLogin() {
  if (!isPhoneValid.value || !form.value.code) return

  loading.value = true
  try {
    const res = await $fetch<any>('/api/v2/distributor/auth/login', {
      method: 'POST',
      body: {
        phone: form.value.phone,
        code: form.value.code,
      },
    })

    // Store token for distributor center
    localStorage.setItem('distributor_token', res.access_token)
    localStorage.setItem('distributor_info', JSON.stringify(res.user))

    // Navigate to distributor center
    navigateTo('/distributor/dashboard')
  } catch (err: any) {
    alert(err.data?.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.distributor-login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1e3a5f 0%, #0d2137 50%, #162033 100%);
  padding: 24px;
}

.login-container {
  width: 100%;
  max-width: 440px;
}

.login-card {
  background: rgba(15, 23, 42, 0.85);
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 20px;
  padding: 40px 32px;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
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
  font-size: 26px;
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

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: #94a3b8;
  margin-bottom: 8px;
}

.form-group input {
  width: 100%;
  padding: 12px 16px;
  background: rgba(30, 41, 59, 0.6);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  font-size: 14px;
  color: #fff;
  transition: border-color 0.2s;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #60a5fa;
  box-shadow: 0 0 0 3px rgba(96, 165, 250, 0.2);
}

.form-group input::placeholder {
  color: #475569;
}

.code-row {
  display: flex;
  gap: 12px;
}

.code-row input {
  flex: 1;
}

.code-btn {
  width: 120px;
  padding: 12px 16px;
  background: rgba(59, 130, 246, 0.2);
  border: 1px solid rgba(59, 130, 246, 0.3);
  border-radius: 8px;
  color: #60a5fa;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  white-space: nowrap;
}

.code-btn:hover:not(:disabled) {
  background: rgba(59, 130, 246, 0.3);
}

.code-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.login-btn {
  width: 100%;
  padding: 14px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  border: none;
  border-radius: 8px;
  color: #fff;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
  margin-top: 8px;
}

.login-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 4px 14px rgba(59, 130, 246, 0.3);
}

.login-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.login-links {
  text-align: center;
  margin-top: 24px;
}

.apply-link {
  color: #60a5fa;
  font-size: 13px;
  text-decoration: none;
}

.apply-link:hover {
  color: #818cf8;
}

.login-footer {
  text-align: center;
  margin-top: 32px;
  font-size: 12px;
  color: #475569;
}
</style>
