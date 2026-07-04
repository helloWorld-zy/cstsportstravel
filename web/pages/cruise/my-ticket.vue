<template>
  <div class="my-ticket-page">
    <div class="page-header">
      <h1>我的船票</h1>
      <p class="subtitle">查看和下载您的船票</p>
    </div>

    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="8" animated />
    </div>

    <div v-else-if="!shipConfig?.need_manual_ticket" class="empty-container">
      <el-empty description="该邮轮无需手动下载船票" />
    </div>

    <div v-else-if="!ticket" class="empty-container">
      <el-empty description="船票暂未上传，请耐心等待" />
      <p class="empty-tip">船票通常在出发前由运营人员上传，届时您将收到通知</p>
    </div>

    <div v-else class="ticket-content">
      <el-card class="ticket-card">
        <template #header>
          <div class="card-header">
            <span>船票信息</span>
            <el-tag :type="ticket.download_time ? 'success' : 'warning'">
              {{ ticket.download_time ? '已下载' : '待下载' }}
            </el-tag>
          </div>
        </template>

        <el-descriptions :column="2" border>
          <el-descriptions-item label="订单号">{{ orderId }}</el-descriptions-item>
          <el-descriptions-item label="船票版本">v{{ ticket.version }}</el-descriptions-item>
          <el-descriptions-item label="文件大小">{{ formatFileSize(ticket.file_size_bytes) }}</el-descriptions-item>
          <el-descriptions-item label="上传时间">{{ formatDate(ticket.created_at) }}</el-descriptions-item>
          <el-descriptions-item v-if="ticket.download_time" label="下载时间" :span="2">
            {{ formatDate(ticket.download_time) }}
          </el-descriptions-item>
        </el-descriptions>

        <div class="ticket-actions">
          <el-button type="primary" size="large" @click="downloadTicket">
            <el-icon><Download /></el-icon>
            下载船票
          </el-button>
        </div>

        <div v-if="ticket.download_time" class="download-notice">
          <el-alert type="success" :closable="false">
            您已于 {{ formatDate(ticket.download_time) }} 下载过船票。如需重新下载，请点击上方按钮。
          </el-alert>
        </div>
      </el-card>

      <el-card class="tips-card">
        <template #header>
          <span>注意事项</span>
        </template>
        <ul class="tips-list">
          <li>请妥善保管船票PDF文件</li>
          <li>登船时需出示船票和有效护照</li>
          <li>如船票信息有误，请联系客服</li>
          <li>下载船票后，系统将不再发送值船提醒</li>
        </ul>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

interface ShipTicket {
  id: number
  order_id: number
  file_url: string
  file_size_bytes: number
  version: number
  download_time: string | null
  created_at: string
}

interface ShipConfig {
  need_online_checkin: boolean
  need_manual_ticket: boolean
}

const route = useRoute()
const loading = ref(true)
const ticket = ref<ShipTicket | null>(null)
const shipConfig = ref<ShipConfig | null>(null)
const orderId = ref('')

const fetchTicket = async () => {
  loading.value = true
  try {
    const oid = route.query.order_id || route.params.order_id
    if (!oid) return
    orderId.value = String(oid)

    // Fetch ticket
    const ticketRes = await fetch(`/api/v1/cruise/my-tickets?order_id=${oid}`)
    const ticketData = await ticketRes.json()
    if (ticketData.code === 0 && ticketData.data.items?.length > 0) {
      ticket.value = ticketData.data.items[0]
    }

    // Fetch ship config (if available from order context)
    const shipId = route.query.ship_id
    if (shipId) {
      const shipRes = await fetch(`/api/v1/cruise/ships/${shipId}`)
      const shipData = await shipRes.json()
      if (shipData.code === 0) {
        shipConfig.value = {
          need_online_checkin: shipData.data.need_online_checkin,
          need_manual_ticket: shipData.data.need_manual_ticket,
        }
      }
    } else {
      // Default to showing the ticket page
      shipConfig.value = { need_online_checkin: true, need_manual_ticket: true }
    }
  } catch (e) {
    console.error('Failed to fetch ticket:', e)
  } finally {
    loading.value = false
  }
}

const downloadTicket = async () => {
  if (!ticket.value) return

  try {
    // Record download
    await fetch(`/api/v1/cruise/my-tickets/${ticket.value.id}/download`, {
      method: 'POST',
    })

    // Trigger file download
    const link = window.document.createElement('a')
    link.href = ticket.value.file_url
    link.download = `船票_${orderId.value}_v${ticket.value.version}.pdf`
    link.click()

    ElMessage.success('船票下载成功')
    // Refresh to show updated download status
    fetchTicket()
  } catch (e) {
    ElMessage.error('下载失败，请重试')
  }
}

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleString('zh-CN')
}

onMounted(fetchTicket)
</script>

<style scoped>
.my-ticket-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 24px;
}
.page-header {
  text-align: center;
  margin-bottom: 32px;
}
.page-header h1 {
  font-size: 28px;
  color: #303133;
  margin-bottom: 8px;
}
.subtitle {
  color: #909399;
  font-size: 14px;
}
.loading-container, .empty-container {
  padding: 60px 0;
  text-align: center;
}
.empty-tip {
  color: #909399;
  margin-top: 16px;
}
.ticket-card {
  margin-bottom: 24px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.ticket-actions {
  margin-top: 24px;
  text-align: center;
}
.download-notice {
  margin-top: 16px;
}
.tips-card {
  margin-top: 24px;
}
.tips-list {
  padding-left: 20px;
  color: #606266;
  line-height: 2;
}
</style>
