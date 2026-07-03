<template>
  <view class="visa-materials">
    <!-- Header Info -->
    <view class="header-card">
      <text class="visa-order-no">签证订单: {{ visaOrder?.visa_order_no || '--' }}</text>
      <view class="status-badge" :class="statusClass">{{ statusLabel }}</view>
    </view>

    <!-- Occupation Selector -->
    <view class="section-card">
      <view class="section-title">选择职业状态</view>
      <view class="occupation-grid">
        <view
          v-for="occ in occupationTypes"
          :key="occ.value"
          class="occ-item"
          :class="{ active: selectedOccupation === occ.value }"
          @click="selectedOccupation = occ.value"
        >
          <text class="occ-icon">{{ occ.icon }}</text>
          <text class="occ-label">{{ occ.label }}</text>
        </view>
      </view>
    </view>

    <!-- Material Checklist -->
    <view class="section-card">
      <view class="section-title">材料清单</view>
      <view class="progress-bar">
        <view class="progress-fill" :style="{ width: completionRate + '%' }" />
      </view>
      <text class="progress-text">已完成 {{ uploadedCount }}/{{ materials.length }} 项</text>

      <view v-for="(mat, idx) in materials" :key="mat.id || idx" class="material-item">
        <view class="material-header">
          <view class="material-info">
            <text class="material-name">{{ mat.material_name }}</text>
            <text v-if="mat.required" class="required-tag">必填</text>
          </view>
          <view class="material-status" :class="'status-' + mat.status">
            {{ materialStatusLabel(mat.status) }}
          </view>
        </view>

        <text v-if="mat.description" class="material-desc">{{ mat.description }}</text>

        <!-- Upload Area -->
        <view v-if="mat.status !== 'approved'" class="upload-area">
          <view v-if="mat.file_url" class="file-preview">
            <image v-if="isImage(mat.file_url)" :src="mat.file_url" mode="aspectFill" class="preview-image" @click="previewFile(mat.file_url!)" />
            <view v-else class="file-icon" @click="previewFile(mat.file_url!)">
              <text class="file-icon-text">📄</text>
              <text class="file-name">{{ getFileName(mat.file_url) }}</text>
            </view>
            <view class="file-actions">
              <view class="action-btn reupload" @click="uploadMaterial(idx)">重新上传</view>
              <view class="action-btn delete" @click="deleteMaterial(idx)">删除</view>
            </view>
          </view>
          <view v-else class="upload-trigger" @click="uploadMaterial(idx)">
            <text class="upload-icon">+</text>
            <text class="upload-text">点击上传</text>
            <text class="upload-hint">支持 JPG/PNG/PDF，单文件≤10MB</text>
          </view>
        </view>

        <!-- Review Comment -->
        <view v-if="mat.review_comment" class="review-comment">
          <text class="comment-label">审核意见:</text>
          <text class="comment-text">{{ mat.review_comment }}</text>
        </view>
      </view>
    </view>

    <!-- Submit Button -->
    <view class="submit-section" v-if="canSubmit">
      <view class="submit-btn" :class="{ disabled: submitting }" @click="submitMaterials">
        {{ submitting ? '提交中...' : '提交审核' }}
      </view>
      <text class="submit-hint">提交后将由供应商进行材料审核</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { api } from '@/shared/api/request'

interface VisaOrder {
  id: number
  visa_order_no: string
  status: string
}

interface VisaMaterial {
  id?: number
  material_name: string
  material_type: string
  required: boolean
  description?: string
  status: string
  file_url?: string
  review_comment?: string
}

const visaOrderId = ref('')
const visaOrder = ref<VisaOrder | null>(null)
const materials = ref<VisaMaterial[]>([])
const selectedOccupation = ref('employed')
const submitting = ref(false)

const occupationTypes = [
  { label: '在职人员', value: 'employed', icon: '💼' },
  { label: '自由职业', value: 'freelance', icon: '🎨' },
  { label: '退休人员', value: 'retired', icon: '🏖' },
  { label: '学生', value: 'student', icon: '🎓' },
  { label: '儿童', value: 'child', icon: '👶' },
]

const statusLabel = computed(() => {
  const map: Record<string, string> = {
    pending_submit: '待提交',
    reviewing: '审核中',
    submitted: '已送签',
    approved: '已出签',
    rejected: '已拒签',
  }
  return map[visaOrder.value?.status || ''] || '未知'
})

const statusClass = computed(() => {
  const map: Record<string, string> = {
    pending_submit: 'status-pending',
    reviewing: 'status-reviewing',
    submitted: 'status-submitted',
    approved: 'status-approved',
    rejected: 'status-rejected',
  }
  return map[visaOrder.value?.status || ''] || ''
})

const uploadedCount = computed(() => materials.value.filter(m => m.file_url).length)
const completionRate = computed(() => {
  if (!materials.value.length) return 0
  return Math.round((uploadedCount.value / materials.value.length) * 100)
})

const canSubmit = computed(() => {
  const requiredMaterials = materials.value.filter(m => m.required)
  return requiredMaterials.every(m => m.file_url) && visaOrder.value?.status === 'pending_submit'
})

function materialStatusLabel(status: string): string {
  const map: Record<string, string> = {
    pending: '待上传',
    uploaded: '已上传',
    approved: '审核通过',
    rejected: '需补充',
  }
  return map[status] || status
}

function isImage(url: string): boolean {
  return /\.(jpg|jpeg|png|gif|webp)$/i.test(url)
}

function getFileName(url: string): string {
  return url.split('/').pop() || '文件'
}

function previewFile(url: string) {
  if (isImage(url)) {
    uni.previewImage({ urls: [url] })
  } else {
    uni.downloadFile({
      url,
      success: (res) => {
        if (res.statusCode === 200) {
          uni.openDocument({ filePath: res.tempFilePath, showMenu: true })
        }
      },
    })
  }
}

async function uploadMaterial(idx: number) {
  try {
    const res = await uni.chooseImage({
      count: 1,
      sourceType: ['camera', 'album'],
      sizeType: ['compressed'],
    })

    const filePath = res.tempFilePaths[0]
    const fileInfo = await uni.getFileInfo({ filePath })

    // Check file size (10MB)
    if (fileInfo.size > 10 * 1024 * 1024) {
      uni.showToast({ title: '文件大小不能超过10MB', icon: 'none' })
      return
    }

    uni.showLoading({ title: '上传中...' })

    // Upload file
    const uploadRes = await new Promise<any>((resolve, reject) => {
      uni.uploadFile({
        url: `${import.meta.env.VITE_API_BASE || 'http://localhost:8080'}/api/v1/visa-orders/${visaOrderId.value}/materials/upload`,
        filePath,
        name: 'file',
        header: {
          Authorization: `Bearer ${uni.getStorageSync('access_token')}`,
        },
        formData: {
          material_type: materials.value[idx].material_type,
          occupation: selectedOccupation.value,
        },
        success: (res) => {
          const data = JSON.parse(res.data)
          if (data.code === 0) resolve(data.data)
          else reject(new Error(data.message))
        },
        fail: reject,
      })
    })

    // Update local state
    materials.value[idx].file_url = uploadRes.file_url
    materials.value[idx].status = 'uploaded'
    materials.value[idx].id = uploadRes.material_id

    uni.hideLoading()
    uni.showToast({ title: '上传成功', icon: 'success' })
  } catch (err: any) {
    uni.hideLoading()
    if (err.errMsg?.includes('chooseImage:fail')) return // User cancelled
    console.error('Upload failed:', err)
    uni.showToast({ title: err.message || '上传失败', icon: 'error' })
  }
}

async function deleteMaterial(idx: number) {
  const mat = materials.value[idx]
  if (!mat.id) return

  try {
    await uni.showModal({ title: '确认删除', content: '确定删除该材料吗？' })
    await api.del(`/visa-orders/${visaOrderId.value}/materials/${mat.id}`)
    mat.file_url = undefined
    mat.status = 'pending'
    uni.showToast({ title: '已删除', icon: 'success' })
  } catch (err) {
    // User cancelled or API error
  }
}

async function submitMaterials() {
  if (submitting.value) return
  submitting.value = true
  try {
    await api.post(`/visa-orders/${visaOrderId.value}/materials/submit`, {
      occupation: selectedOccupation.value,
    })
    uni.showToast({ title: '提交成功', icon: 'success' })
    setTimeout(() => uni.navigateBack(), 1500)
  } catch (err: any) {
    uni.showToast({ title: err.message || '提交失败', icon: 'error' })
  } finally {
    submitting.value = false
  }
}

onLoad((options) => {
  visaOrderId.value = options?.id || ''
  if (visaOrderId.value) {
    loadVisaOrder()
    loadMaterials()
  }
})

async function loadVisaOrder() {
  try {
    visaOrder.value = await api.get<VisaOrder>(`/visa-orders/${visaOrderId.value}`)
  } catch (err) { console.error(err) }
}

async function loadMaterials() {
  try {
    const result = await api.get<VisaMaterial[]>(`/visa-orders/${visaOrderId.value}/materials`)
    materials.value = result || []
  } catch (err) {
    console.error(err)
    // Load templates if no materials yet
    try {
      const templates = await api.get<VisaMaterial[]>(`/visa-orders/${visaOrderId.value}/material-templates`)
      materials.value = (templates || []).map(t => ({
        ...t,
        status: 'pending',
        file_url: undefined,
      }))
    } catch (e) { console.error(e) }
  }
}
</script>

<style scoped>
.visa-materials {
  background: #f5f5f5;
  min-height: 100vh;
  padding: 20rpx;
  padding-bottom: 40rpx;
}

/* Header */
.header-card {
  background: linear-gradient(135deg, #1890ff, #096dd9);
  padding: 32rpx;
  border-radius: 16rpx;
  margin-bottom: 20rpx;
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.visa-order-no {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.9);
}
.status-badge {
  font-size: 24rpx;
  padding: 6rpx 20rpx;
  border-radius: 20rpx;
  color: #fff;
}
.status-pending { background: rgba(255, 255, 255, 0.2); }
.status-reviewing { background: rgba(250, 173, 20, 0.8); }
.status-submitted { background: rgba(24, 144, 255, 0.8); }
.status-approved { background: rgba(82, 196, 26, 0.8); }
.status-rejected { background: rgba(255, 77, 79, 0.8); }

/* Section */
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

/* Occupation Grid */
.occupation-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 16rpx;
}
.occ-item {
  flex: 1;
  min-width: 140rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8rpx;
  padding: 20rpx 12rpx;
  border: 2rpx solid #e8e8e8;
  border-radius: 12rpx;
}
.occ-item.active {
  border-color: #1890ff;
  background: #f0f8ff;
}
.occ-icon { font-size: 40rpx; }
.occ-label { font-size: 24rpx; color: #666; }
.occ-item.active .occ-label { color: #1890ff; }

/* Progress */
.progress-bar {
  height: 12rpx;
  background: #f0f0f0;
  border-radius: 6rpx;
  margin-bottom: 12rpx;
  overflow: hidden;
}
.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #52c41a, #1890ff);
  border-radius: 6rpx;
  transition: width 0.3s;
}
.progress-text {
  font-size: 24rpx;
  color: #999;
  margin-bottom: 24rpx;
  display: block;
}

/* Material Item */
.material-item {
  padding: 24rpx 0;
  border-bottom: 1rpx solid #f5f5f5;
}
.material-item:last-child { border-bottom: none; }
.material-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8rpx;
}
.material-info {
  display: flex;
  align-items: center;
  gap: 12rpx;
}
.material-name {
  font-size: 28rpx;
  color: #1a1a1a;
  font-weight: 500;
}
.required-tag {
  font-size: 20rpx;
  color: #ff4d4f;
  border: 1rpx solid #ff4d4f;
  padding: 2rpx 10rpx;
  border-radius: 6rpx;
}
.material-status {
  font-size: 24rpx;
  padding: 4rpx 16rpx;
  border-radius: 12rpx;
}
.status-pending { background: #f0f0f0; color: #999; }
.status-uploaded { background: #e6f7ff; color: #1890ff; }
.status-approved { background: #f6ffed; color: #52c41a; }
.status-rejected { background: #fff2f0; color: #ff4d4f; }
.material-desc {
  font-size: 24rpx;
  color: #999;
  margin-bottom: 12rpx;
  display: block;
}

/* Upload Area */
.upload-area { margin-top: 12rpx; }
.upload-trigger {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40rpx;
  border: 2rpx dashed #d9d9d9;
  border-radius: 12rpx;
  background: #fafafa;
}
.upload-icon {
  font-size: 48rpx;
  color: #999;
  line-height: 1;
}
.upload-text {
  font-size: 28rpx;
  color: #666;
  margin-top: 8rpx;
}
.upload-hint {
  font-size: 22rpx;
  color: #bbb;
  margin-top: 8rpx;
}

/* File Preview */
.file-preview {
  display: flex;
  gap: 16rpx;
  align-items: center;
}
.preview-image {
  width: 120rpx;
  height: 120rpx;
  border-radius: 8rpx;
}
.file-icon {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding: 16rpx;
  background: #f8f8f8;
  border-radius: 8rpx;
  flex: 1;
}
.file-icon-text { font-size: 40rpx; }
.file-name {
  font-size: 24rpx;
  color: #666;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 300rpx;
}
.file-actions {
  display: flex;
  gap: 12rpx;
}
.action-btn {
  font-size: 24rpx;
  padding: 8rpx 20rpx;
  border-radius: 8rpx;
}
.action-btn.reupload {
  background: #e6f7ff;
  color: #1890ff;
}
.action-btn.delete {
  background: #fff2f0;
  color: #ff4d4f;
}

/* Review Comment */
.review-comment {
  background: #fffbe6;
  border: 1rpx solid #ffe58f;
  border-radius: 8rpx;
  padding: 16rpx;
  margin-top: 12rpx;
}
.comment-label {
  font-size: 24rpx;
  color: #d46b08;
  font-weight: 500;
}
.comment-text {
  font-size: 24rpx;
  color: #874d00;
  margin-top: 4rpx;
  display: block;
}

/* Submit */
.submit-section {
  padding: 32rpx 0;
  text-align: center;
}
.submit-btn {
  background: linear-gradient(135deg, #1890ff, #096dd9);
  color: #fff;
  height: 88rpx;
  line-height: 88rpx;
  border-radius: 44rpx;
  font-size: 32rpx;
  font-weight: 600;
}
.submit-btn.disabled { opacity: 0.5; }
.submit-hint {
  font-size: 24rpx;
  color: #999;
  margin-top: 12rpx;
  display: block;
}
</style>
