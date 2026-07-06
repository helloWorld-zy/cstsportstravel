<template>
  <div class="banner-preview">
    <div class="preview-image" :style="image_url ? { backgroundImage: `url(${image_url})` } : {}">
      <div v-if="title || subtitle" class="preview-overlay">
        <h2 v-if="title">{{ title }}</h2>
        <p v-if="subtitle">{{ subtitle }}</p>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  image_url: { type: String, default: '' },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' }
})
</script>

<style scoped>
.banner-preview { border-radius: 4px; overflow: hidden; }
.preview-image {
  height: 80px;
  background: linear-gradient(135deg, #667eea, #764ba2);
  background-size: cover;
  background-position: center;
  display: flex;
  align-items: flex-end;
}
.preview-overlay { padding: 8px 12px; color: #fff; background: linear-gradient(transparent, rgba(0,0,0,0.5)); width: 100%; }
.preview-overlay h2 { margin: 0; font-size: 14px; }
.preview-overlay p { margin: 2px 0 0; font-size: 11px; opacity: 0.9; }
</style>
