<template>
  <div class="share-section">
    <div class="share-content">
      <h3 v-if="title" class="share-title">{{ title }}</h3>
      <div class="share-buttons">
        <button class="share-btn wechat" @click="shareToWechat">
          <svg class="share-icon" viewBox="0 0 24 24"><path d="M9.5 4C5.36 4 2 6.69 2 10c0 1.89 1.08 3.56 2.78 4.66L4 17l2.5-1.18C7.61 16.27 8.78 16.5 10 16.5c.17 0 .34 0 .5-.02C10.35 15.83 10.2 15.17 10.2 14.5c0-3.04 2.69-5.5 6-5.5.17 0 .34 0 .5.02C15.78 5.64 12.94 4 9.5 4zm-2.7 3.5c.55 0 1 .45 1 1s-.45 1-1 1-1-.45-1-1 .45-1 1-1zm5.4 0c.55 0 1 .45 1 1s-.45 1-1 1-1-.45-1-1 .45-1 1-1zM22 14.5c0-2.49-2.46-4.5-5.5-4.5S11 12.01 11 14.5s2.46 4.5 5.5 4.5c.64 0 1.26-.1 1.84-.28L20 19.82l-.38-1.17C20.93 17.71 22 16.22 22 14.5zm-7.2-1c.41 0 .75.34.75.75s-.34.75-.75.75-.75-.34-.75-.75.34-.75.75-.75zm3.4 0c.41 0 .75.34.75.75s-.34.75-.75.75-.75-.34-.75-.75.34-.75.75-.75z" fill="currentColor"/></svg>
          微信分享
        </button>
        <button class="share-btn copy" @click="copyLink">
          <svg class="share-icon" viewBox="0 0 24 24"><path d="M16 1H4c-1.1 0-2 .9-2 2v14h2V3h12V1zm3 4H8c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h11c1.1 0 2-.9 2-2V7c0-1.1-.9-2-2-2zm0 16H8V7h11v14z" fill="currentColor"/></svg>
          复制链接
        </button>
      </div>
    </div>
    <img v-if="image_url" :src="image_url" class="share-image" />
  </div>
</template>

<script setup>
import { ElMessage } from 'element-plus'

defineProps({
  title: { type: String, default: '分享给好友' },
  image_url: { type: String, default: '' }
})

const shareToWechat = () => {
  // Show Wechat QR code or use WeChat JS-SDK
  ElMessage.info('请使用微信"扫一扫"分享')
}

const copyLink = () => {
  navigator.clipboard.writeText(window.location.href)
  ElMessage.success('链接已复制到剪贴板')
}
</script>

<style scoped>
.share-section {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  background: #fff;
  border-radius: 8px;
  border: 1px solid #f0f0f0;
}
.share-content {
  flex: 1;
}
.share-title {
  margin: 0 0 12px;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}
.share-buttons {
  display: flex;
  gap: 12px;
}
.share-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border: 1px solid #d9d9d9;
  border-radius: 6px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}
.share-btn:hover {
  border-color: #1890ff;
  color: #1890ff;
}
.share-btn.wechat {
  border-color: #07c160;
  color: #07c160;
}
.share-btn.wechat:hover {
  background: #07c160;
  color: #fff;
}
.share-icon {
  width: 18px;
  height: 18px;
}
.share-image {
  width: 80px;
  height: 80px;
  border-radius: 8px;
  object-fit: cover;
  margin-left: 16px;
}
</style>
