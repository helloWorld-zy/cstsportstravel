<template>
  <div class="payment-config">
    <div class="page-header">
      <h2>支付配置</h2>
    </div>

    <el-card v-for="channel in channels" :key="channel.key" class="channel-card">
      <template #header>
        <div class="channel-header">
          <span class="channel-name">{{ channel.label }}</span>
          <el-tag :type="channelStatusType(channel.key)">{{ channelStatusLabel(channel.key) }}</el-tag>
        </div>
      </template>

      <el-form :model="getChannelForm(channel.key)" label-width="120px">
        <el-form-item label="启用">
          <el-switch v-model="getChannelForm(channel.key).is_enabled" />
        </el-form-item>
        <el-form-item label="商户号">
          <el-input v-model="getChannelForm(channel.key).merchant_id" placeholder="商户号" />
        </el-form-item>
        <el-form-item label="API密钥">
          <el-input v-model="getChannelForm(channel.key).api_key" :placeholder="getChannelForm(channel.key).api_key_masked || '输入新密钥'" show-password />
          <div v-if="getChannelForm(channel.key).api_key_masked" class="masked-hint">
            当前: {{ getChannelForm(channel.key).api_key_masked }}
          </div>
        </el-form-item>
        <el-form-item label="应用ID">
          <el-input v-model="getChannelForm(channel.key).app_id" />
        </el-form-item>
        <el-form-item label="结算账户">
          <el-input v-model="getChannelForm(channel.key).settlement_account" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveChannel(channel.key)" :loading="saving">保存（提交审核）</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const tenantId = computed(() => route.params.id as string || 'current')
const saving = ref(false)

const channels = [
  { key: 'alipay', label: '支付宝' },
  { key: 'wechat', label: '微信支付' },
  { key: 'unionpay', label: '银联' }
]

const channelForms = reactive<Record<string, any>>({
  alipay: { is_enabled: false, merchant_id: '', api_key: '', api_key_masked: '', app_id: '', settlement_account: '' },
  wechat: { is_enabled: false, merchant_id: '', api_key: '', api_key_masked: '', app_id: '', settlement_account: '' },
  unionpay: { is_enabled: false, merchant_id: '', api_key: '', api_key_masked: '', app_id: '', settlement_account: '' }
})

const channelStatuses = reactive<Record<string, string>>({
  alipay: 'pending', wechat: 'pending', unionpay: 'pending'
})

const getChannelForm = (key: string) => channelForms[key]
const channelStatusLabel = (key: string) => ({ pending: '待审核', approved: '已通过', rejected: '已拒绝' }[channelStatuses[key]] || '未配置')
const channelStatusType = (key: string) => ({ pending: 'warning', approved: 'success', rejected: 'danger' }[channelStatuses[key]] as any)

const fetchConfigs = async () => {
  const url = tenantId.value === 'current'
    ? '/api/v1/platform/tenant/payment-configs'
    : `/api/v1/platform/tenants/${tenantId.value}/payment-configs`
  const res = await fetch(url)
  const data = await res.json()
  if (data.data?.payment_configs) {
    for (const cfg of data.data.payment_configs) {
      if (channelForms[cfg.channel]) {
        channelForms[cfg.channel].is_enabled = cfg.is_enabled
        channelForms[cfg.channel].merchant_id = cfg.merchant_id || ''
        channelForms[cfg.channel].api_key_masked = cfg.api_key_masked || ''
        channelForms[cfg.channel].app_id = cfg.app_id || ''
        channelForms[cfg.channel].settlement_account = cfg.settlement_account || ''
        channelStatuses[cfg.channel] = cfg.review_status
      }
    }
  }
}

const saveChannel = async (channel: string) => {
  saving.value = true
  try {
    const url = tenantId.value === 'current'
      ? `/api/v1/platform/tenant/payment-configs/${channel}`
      : `/api/v1/platform/tenants/${tenantId.value}/payment-configs/${channel}`
    const body: any = {
      is_enabled: channelForms[channel].is_enabled,
      merchant_id: channelForms[channel].merchant_id,
      app_id: channelForms[channel].app_id,
      settlement_account: channelForms[channel].settlement_account
    }
    if (channelForms[channel].api_key) {
      body.api_key = channelForms[channel].api_key
    }
    await fetch(url, {
      method: 'PUT', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    channelStatuses[channel] = 'pending'
    channelForms[channel].api_key = ''
  } finally { saving.value = false }
}

onMounted(fetchConfigs)
</script>

<style scoped>
.page-header { margin-bottom: 20px; }
.channel-card { margin-bottom: 16px; }
.channel-header { display: flex; justify-content: space-between; align-items: center; }
.channel-name { font-weight: bold; font-size: 16px; }
.masked-hint { color: #999; font-size: 12px; margin-top: 4px; }
</style>
