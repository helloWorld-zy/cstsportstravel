<template>
  <div class="ship-hero">
    <div class="hero-carousel">
      <div v-if="heroMedia?.video_url" class="hero-video">
        <video :src="heroMedia.video_url" autoplay muted loop playsinline />
      </div>
      <div v-else-if="heroMedia?.images?.length" class="hero-images">
        <div class="carousel-track" :style="{ transform: `translateX(-${currentIndex * 100}%)` }">
          <img v-for="(img, i) in heroMedia.images" :key="i" :src="img" :alt="`邮轮图片 ${i+1}`" />
        </div>
        <button v-if="heroMedia.images.length > 1" class="carousel-prev" @click="prev">‹</button>
        <button v-if="heroMedia.images.length > 1" class="carousel-next" @click="next">›</button>
        <div v-if="heroMedia.images.length > 1" class="carousel-dots">
          <span v-for="(_, i) in heroMedia.images" :key="i" :class="{ active: i === currentIndex }" @click="currentIndex = i" />
        </div>
      </div>
      <div v-else class="hero-placeholder">
        <img src="/static/images/default-ship-hero.png" alt="邮轮" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface HeroMedia {
  images?: string[]
  video_url?: string
}

const props = defineProps<{ media?: HeroMedia | null }>()
const currentIndex = ref(0)

const heroMedia = computed(() => {
  if (!props.media) return null
  if (typeof props.media === 'string') {
    try { return JSON.parse(props.media) } catch { return null }
  }
  return props.media
})

const prev = () => {
  if (!heroMedia.value?.images) return
  currentIndex.value = (currentIndex.value - 1 + heroMedia.value.images.length) % heroMedia.value.images.length
}
const next = () => {
  if (!heroMedia.value?.images) return
  currentIndex.value = (currentIndex.value + 1) % heroMedia.value.images.length
}

// Auto-play
let timer: ReturnType<typeof setInterval>
onMounted(() => {
  timer = setInterval(() => {
    if (heroMedia.value?.images && heroMedia.value.images.length > 1) next()
  }, 5000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.ship-hero { position: relative; width: 100%; aspect-ratio: 21/9; overflow: hidden; border-radius: 12px; }
.hero-carousel { position: relative; width: 100%; height: 100%; }
.hero-images { position: relative; width: 100%; height: 100%; overflow: hidden; }
.carousel-track { display: flex; transition: transform 0.5s ease; height: 100%; }
.carousel-track img { min-width: 100%; height: 100%; object-fit: cover; }
.hero-video video { width: 100%; height: 100%; object-fit: cover; }
.hero-placeholder img { width: 100%; height: 100%; object-fit: cover; opacity: 0.5; }
.carousel-prev, .carousel-next { position: absolute; top: 50%; transform: translateY(-50%); background: rgba(0,0,0,0.4); color: #fff; border: none; font-size: 2rem; width: 40px; height: 40px; border-radius: 50%; cursor: pointer; z-index: 2; }
.carousel-prev { left: 12px; }
.carousel-next { right: 12px; }
.carousel-dots { position: absolute; bottom: 12px; left: 50%; transform: translateX(-50%); display: flex; gap: 8px; z-index: 2; }
.carousel-dots span { width: 10px; height: 10px; border-radius: 50%; background: rgba(255,255,255,0.5); cursor: pointer; transition: background 0.3s; }
.carousel-dots span.active { background: #fff; }
</style>
