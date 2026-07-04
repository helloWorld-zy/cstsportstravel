<template>
  <div class="checkin-guide-page">
    <div class="page-header">
      <h1>值船指南</h1>
      <p class="subtitle">查看值船流程说明，了解值船所需材料和操作步骤</p>
    </div>

    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="10" animated />
    </div>

    <div v-else-if="!shipConfig?.need_online_checkin" class="empty-container">
      <el-empty description="该邮轮暂无在线值船指南" />
    </div>

    <div v-else-if="!document" class="empty-container">
      <el-empty description="值船指南文档暂未上传，请稍后查看" />
    </div>

    <div v-else class="guide-content">
      <el-card class="guide-card">
        <template #header>
          <div class="card-header">
            <span>值船流程说明</span>
            <el-tag>版本 {{ document.version }}</el-tag>
          </div>
        </template>

        <div class="guide-info">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="文档版本">v{{ document.version }}</el-descriptions-item>
            <el-descriptions-item label="文件大小">{{ formatFileSize(document.file_size_bytes) }}</el-descriptions-item>
            <el-descriptions-item label="更新时间" :span="2">{{ formatDate(document.created_at) }}</el-descriptions-item>
          </el-descriptions>
        </div>

        <div class="guide-actions">
          <el-button type="primary" size="large" @click="viewDocument">
            <el-icon><View /></el-icon>
            在线查看
          </el-button>
          <el-button type="success" size="large" @click="downloadDocument">
            <el-icon><Download /></el-icon>
            下载PDF
          </el-button>
        </div>
      </el-card>

      <el-card class="tips-card">
        <template #header>
          <span>温馨提示</span>
        </template>
        <ul class="tips-list">
          <li>请在出发前完成在线值船手续</li>
          <li>值船时需要准备：有效护照、船票、预订确认函</li>
          <li>如需帮助，请联系客服</li>
        </ul>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { View, Download } from '@element-plus/icons-vue'

interface CheckInDocument {
  id: number
  cruise_ship_id: number
  file_url: string
  file_size_bytes: number
  version: number
  created_at: string
}

interface ShipConfig {
  need_online_checkin: boolean
  need_manual_ticket: boolean
}

const route = useRoute()
const loading = ref(true)
const document = ref<CheckInDocument | null>(null)
const shipConfig = ref<ShipConfig | null>(null)

const fetchGuide = async () => {
  loading.value = true
  try {
    const shipId = route.query.ship_id || route.params.ship_id
    if (!shipId) return

    // Fetch ship config
    const shipRes = await fetch(`/api/v1/cruise/ships/${shipId}`)
    const shipData = await shipRes.json()
    if (shipData.code === 0) {
      shipConfig.value = {
        need_online_checkin: shipData.data.need_online_checkin,
        need_manual_ticket: shipData.data.need_manual_ticket,
      }
    }

    // Fetch current document
    const docRes = await fetch(`/api/v1/cruise/checkin-documents?cruise_ship_id=${shipId}`)
    const docData = await docRes.json()
    if (docData.code === 0 && docData.data.items?.length > 0) {
      document.value = docData.data.items[0]
    }
  } catch (e) {
    console.error('Failed to fetch check-in guide:', e)
  } finally {
    loading.value = false
  }
}

const viewDocument = () => {
  if (document.value) {
    window.open(document.value.file_url, '_blank')
  }
}

const downloadDocument = () => {
  if (document.value) {
    const link = window.document.createElement('a')
    link.href = document.value.file_url
    link.download = `值船指南_v${document.value.version}.pdf`
    link.click()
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

onMounted(fetchGuide)
</script>

<style scoped>
.checkin-guide-page {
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
}
.guide-card {
  margin-bottom: 24px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.guide-info {
  margin-bottom: 24px;
}
.guide-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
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
