<template>
  <div class="share-preview">
    <span class="share-icon">🔗</span>
    <span class="share-text">{{ title || '分享给好友' }}</span>
  </div>
</template>

<script setup>
defineProps({
  title: { type: String, default: '分享给好友' },
  image_url: { type: String, default: '' }
})
</script>

<style scoped>
.share-preview {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px;
  background: #f6ffed;
  border-radius: 4px;
}
.share-icon { font-size: 16px; }
.share-text { font-size: 12px; color: #666; }
</style>
