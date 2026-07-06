<template>
  <div class="campaign-banner">
    <div class="banner-image-wrapper">
      <img v-if="image_url" :src="image_url" :alt="title" class="banner-image" />
      <div v-else class="banner-placeholder">
        <span>Banner</span>
      </div>
    </div>
    <div v-if="title || subtitle" class="banner-overlay">
      <h1 v-if="title" class="banner-title">{{ title }}</h1>
      <p v-if="subtitle" class="banner-subtitle">{{ subtitle }}</p>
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
.campaign-banner {
  position: relative;
  width: 100%;
  overflow: hidden;
  border-radius: 8px;
}
.banner-image-wrapper {
  width: 100%;
  aspect-ratio: 4 / 1;
  overflow: hidden;
}
.banner-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.banner-placeholder {
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 24px;
}
.banner-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  padding: 20px 24px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.6));
  color: #fff;
}
.banner-title {
  margin: 0;
  font-size: 28px;
  font-weight: 700;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
}
.banner-subtitle {
  margin: 8px 0 0;
  font-size: 16px;
  opacity: 0.9;
}
</style>
