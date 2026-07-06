<template>
  <view class="checkin-page">
    <!-- Tab Switch -->
    <view class="tab-bar">
      <view
        class="tab-item"
        :class="{ active: activeTab === 'guide' }"
        @tap="activeTab = 'guide'"
      >
        <text>值船指南</text>
      </view>
      <view
        class="tab-item"
        :class="{ active: activeTab === 'ticket' }"
        @tap="activeTab = 'ticket'"
      >
        <text>我的船票</text>
      </view>
    </view>

    <!-- Check-in Guide Tab -->
    <view v-if="activeTab === 'guide'" class="tab-content">
      <view v-if="guideLoading" class="loading">
        <view class="skeleton-block" />
        <view class="skeleton-block short" />
      </view>

      <view v-else-if="!shipConfig?.need_online_checkin" class="empty-state">
        <text class="empty-icon">📋</text>
        <text class="empty-text">该邮轮暂无在线值船指南</text>
      </view>

      <view v-else-if="!guideDocument" class="empty-state">
        <text class="empty-icon">📄</text>
        <text class="empty-text">值船指南文档暂未上传</text>
        <text class="empty-tip">请稍后查看</text>
      </view>

      <view v-else class="guide-content">
        <view class="info-card">
          <text class="card-title">值船流程说明</text>
          <view class="info-row">
            <text class="info-label">文档版本</text>
            <text class="info-value">v{{ guideDocument.version }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">文件大小</text>
            <text class="info-value">{{ formatFileSize(guideDocument.file_size_bytes) }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">更新时间</text>
            <text class="info-value">{{ formatDate(guideDocument.created_at) }}</text>
          </view>
        </view>

        <view class="action-buttons">
          <view class="action-btn primary" @tap="viewGuide">
            <text>📖 在线查看</text>
          </view>
          <view class="action-btn success" @tap="downloadGuide">
            <text>⬇️ 下载PDF</text>
          </view>
        </view>

        <view class="tips-card">
          <text class="tips-title">温馨提示</text>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">请在出发前完成在线值船手续</text>
          </view>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">值船时需要准备：有效护照、船票、预订确认函</text>
          </view>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">如需帮助，请联系客服</text>
          </view>
        </view>
      </view>
    </view>

    <!-- Ship Ticket Tab -->
    <view v-if="activeTab === 'ticket'" class="tab-content">
      <view v-if="ticketLoading" class="loading">
        <view class="skeleton-block" />
        <view class="skeleton-block short" />
      </view>

      <view v-else-if="!shipConfig?.need_manual_ticket" class="empty-state">
        <text class="empty-icon">🎫</text>
        <text class="empty-text">该邮轮无需手动下载船票</text>
      </view>

      <view v-else-if="!ticket" class="empty-state">
        <text class="empty-icon">🎫</text>
        <text class="empty-text">船票暂未上传</text>
        <text class="empty-tip">船票通常在出发前由运营人员上传，届时您将收到通知</text>
      </view>

      <view v-else class="ticket-content">
        <view class="info-card">
          <view class="ticket-header">
            <text class="card-title">船票信息</text>
            <view class="status-badge" :class="ticket.download_time ? 'downloaded' : 'pending'">
              <text>{{ ticket.download_time ? '已下载' : '待下载' }}</text>
            </view>
          </view>
          <view class="info-row">
            <text class="info-label">订单号</text>
            <text class="info-value">{{ orderId }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">船票版本</text>
            <text class="info-value">v{{ ticket.version }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">文件大小</text>
            <text class="info-value">{{ formatFileSize(ticket.file_size_bytes) }}</text>
          </view>
          <view class="info-row">
            <text class="info-label">上传时间</text>
            <text class="info-value">{{ formatDate(ticket.created_at) }}</text>
          </view>
          <view v-if="ticket.download_time" class="info-row">
            <text class="info-label">下载时间</text>
            <text class="info-value downloaded-text">{{ formatDate(ticket.download_time) }}</text>
          </view>
        </view>

        <view class="action-buttons">
          <view class="action-btn primary large" @tap="downloadTicket">
            <text>⬇️ 下载船票</text>
          </view>
        </view>

        <view v-if="ticket.download_time" class="notice-card">
          <text class="notice-text">
            您已于 {{ formatDate(ticket.download_time) }} 下载过船票。如需重新下载，请点击上方按钮。
          </text>
        </view>

        <view class="tips-card">
          <text class="tips-title">注意事项</text>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">请妥善保管船票PDF文件</text>
          </view>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">登船时需出示船票和有效护照</text>
          </view>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">如船票信息有误，请联系客服</text>
          </view>
          <view class="tip-item">
            <text class="tip-dot">•</text>
            <text class="tip-text">下载船票后，系统将不再发送值船提醒</text>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  getShipCheckInConfig,
  getCheckInDocuments,
  getMyTickets,
  recordTicketDownload,
  downloadAndOpenFile,
} from '../../api/cruise'
import type {
  ShipCheckInConfig,
  CheckInDocument,
  ShipTicket,
} from '../../shared/types/cruise'

// ----------------------------------------------------------------
// State
// ----------------------------------------------------------------
const activeTab = ref<'guide' | 'ticket'>('guide')
const guideLoading = ref(true)
const ticketLoading = ref(true)

const shipConfig = ref<ShipCheckInConfig | null>(null)
const guideDocument = ref<CheckInDocument | null>(null)
const ticket = ref<ShipTicket | null>(null)
const orderId = ref('')
const shipId = ref(0)

// ----------------------------------------------------------------
// Page params
// ----------------------------------------------------------------
const pages = getCurrentPages()
const page = pages[pages.length - 1] as any
const options = page?.$page?.options || page?.options || {}

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------
const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  try {
    return new Date(dateStr).toLocaleString('zh-CN')
  } catch {
    return dateStr
  }
}

// ----------------------------------------------------------------
// Data fetching
// ----------------------------------------------------------------
const fetchShipConfig = async (sid: number) => {
  try {
    shipConfig.value = await getShipCheckInConfig(sid)
  } catch (e) {
    console.error('[checkin] fetch config error', e)
  }
}

const fetchGuideDocument = async (sid: number) => {
  guideLoading.value = true
  try {
    const res = await getCheckInDocuments(sid)
    if (res?.items?.length > 0) {
      guideDocument.value = res.items[0]
    }
  } catch (e) {
    console.error('[checkin] fetch guide error', e)
  } finally {
    guideLoading.value = false
  }
}

const fetchTicket = async (oid: number) => {
  ticketLoading.value = true
  try {
    const res = await getMyTickets(oid)
    if (res?.items?.length > 0) {
      ticket.value = res.items[0]
    }
  } catch (e) {
    console.error('[checkin] fetch ticket error', e)
  } finally {
    ticketLoading.value = false
  }
}

// ----------------------------------------------------------------
// Actions
// ----------------------------------------------------------------
const viewGuide = () => {
  if (!guideDocument.value) return
  // #ifdef MP-WEIXIN
  downloadAndOpenFile(
    guideDocument.value.file_url,
    `值船指南_v${guideDocument.value.version}.pdf`,
  ).catch((e) => {
    uni.showToast({ title: e.message || '打开失败', icon: 'none' })
  })
  // #endif

  // #ifdef H5
  window.open(guideDocument.value.file_url, '_blank')
  // #endif
}

const downloadGuide = () => {
  if (!guideDocument.value) return
  downloadAndOpenFile(
    guideDocument.value.file_url,
    `值船指南_v${guideDocument.value.version}.pdf`,
  ).catch((e) => {
    uni.showToast({ title: e.message || '下载失败', icon: 'none' })
  })
}

const downloadTicket = async () => {
  if (!ticket.value) return

  uni.showLoading({ title: '下载中...' })
  try {
    // Record download first
    await recordTicketDownload(ticket.value.id)

    // Then download the file
    await downloadAndOpenFile(
      ticket.value.file_url,
      `船票_${orderId.value}_v${ticket.value.version}.pdf`,
    )

    uni.hideLoading()
    uni.showToast({ title: '船票下载成功', icon: 'success' })

    // Refresh ticket status
    if (orderId.value) {
      fetchTicket(Number(orderId.value))
    }
  } catch (e: any) {
    uni.hideLoading()
    uni.showToast({ title: e.message || '下载失败', icon: 'none' })
  }
}

// ----------------------------------------------------------------
// Init
// ----------------------------------------------------------------
onMounted(async () => {
  shipId.value = Number(options.ship_id) || 0
  orderId.value = options.order_id || ''

  // Default to showing both if no specific context
  if (!shipId.value && !orderId.value) {
    shipConfig.value = { need_online_checkin: true, need_manual_ticket: true }
    guideLoading.value = false
    ticketLoading.value = false
    return
  }

  const tasks: Promise<void>[] = []

  if (shipId.value) {
    tasks.push(fetchShipConfig(shipId.value))
    tasks.push(fetchGuideDocument(shipId.value))
  } else {
    guideLoading.value = false
  }

  if (orderId.value) {
    tasks.push(fetchTicket(Number(orderId.value)))
  } else {
    ticketLoading.value = false
  }

  await Promise.all(tasks)
})
</script>

<style scoped>
.checkin-page {
  background: #f5f5f5;
  min-height: 100vh;
}

/* Tab bar */
.tab-bar {
  display: flex;
  background: #fff;
  border-bottom: 1rpx solid #eee;
}
.tab-item {
  flex: 1;
  padding: 28rpx 0;
  text-align: center;
  position: relative;
}
.tab-item text {
  font-size: 30rpx;
  color: #999;
}
.tab-item.active text {
  color: #0e7490;
  font-weight: 600;
}
.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 30%;
  right: 30%;
  height: 4rpx;
  background: #0e7490;
  border-radius: 2rpx;
}

/* Tab content */
.tab-content {
  padding: 24rpx;
}

/* Info card */
.info-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
  margin-bottom: 24rpx;
}
.card-title {
  display: block;
  font-size: 32rpx;
  font-weight: 600;
  color: #1a1a2e;
  margin-bottom: 20rpx;
}
.ticket-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20rpx;
}
.status-badge {
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
  font-size: 22rpx;
}
.status-badge.pending {
  background: #fff7ed;
  color: #f59e0b;
}
.status-badge.downloaded {
  background: #ecfdf5;
  color: #22c55e;
}
.status-badge text {
  font-size: 22rpx;
}
.info-row {
  display: flex;
  justify-content: space-between;
  padding: 12rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.info-row:last-child {
  border-bottom: none;
}
.info-label {
  font-size: 26rpx;
  color: #999;
}
.info-value {
  font-size: 26rpx;
  color: #333;
}
.downloaded-text {
  color: #22c55e;
}

/* Action buttons */
.action-buttons {
  display: flex;
  gap: 16rpx;
  margin-bottom: 24rpx;
}
.action-btn {
  flex: 1;
  padding: 24rpx;
  border-radius: 12rpx;
  text-align: center;
}
.action-btn text {
  font-size: 28rpx;
  font-weight: 500;
}
.action-btn.primary {
  background: #0e7490;
}
.action-btn.primary text {
  color: #fff;
}
.action-btn.success {
  background: #22c55e;
}
.action-btn.success text {
  color: #fff;
}
.action-btn.large {
  padding: 28rpx;
}

/* Notice card */
.notice-card {
  background: #ecfdf5;
  border-radius: 12rpx;
  padding: 20rpx;
  margin-bottom: 24rpx;
}
.notice-text {
  font-size: 24rpx;
  color: #166534;
  line-height: 1.6;
}

/* Tips card */
.tips-card {
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
}
.tips-title {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: #333;
  margin-bottom: 16rpx;
}
.tip-item {
  display: flex;
  gap: 8rpx;
  padding: 8rpx 0;
}
.tip-dot {
  font-size: 24rpx;
  color: #0e7490;
  flex-shrink: 0;
}
.tip-text {
  font-size: 24rpx;
  color: #666;
  line-height: 1.6;
}

/* Loading */
.loading {
  padding: 24rpx;
}
.skeleton-block {
  height: 300rpx;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  border-radius: 16rpx;
  margin-bottom: 24rpx;
}
.skeleton-block.short {
  height: 200rpx;
}
@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

/* Empty state */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 120rpx 0;
}
.empty-icon {
  font-size: 80rpx;
  margin-bottom: 24rpx;
}
.empty-text {
  font-size: 30rpx;
  color: #666;
}
.empty-tip {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
}
</style>
