<template>
  <div class="rules-preview">
    <span class="rules-icon">📋</span>
    <span class="rules-text">活动规则</span>
  </div>
</template>

<script setup>
defineProps({
  content: { type: String, default: '' }
})
</script>

<style scoped>
.rules-preview {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px;
  background: #fafafa;
  border-radius: 4px;
}
.rules-icon { font-size: 16px; }
.rules-text { font-size: 12px; color: #666; }
</style>
