<template>
  <div v-if="background" class="ship-story">
    <h2>品牌故事</h2>
    <div class="story-content" :class="{ collapsed: !expanded && isLong }">
      <div v-html="background" />
    </div>
    <button v-if="isLong" class="toggle-btn" @click="expanded = !expanded">
      {{ expanded ? '收起' : '展开全文' }}
    </button>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{ background?: string | null }>()
const expanded = ref(false)
const maxLen = 300

const isLong = computed(() => (props.background?.length || 0) > maxLen)
</script>

<style scoped>
.ship-story { padding: 2rem 0; }
.ship-story h2 { font-size: 1.5rem; margin-bottom: 1rem; color: #1a1a2e; }
.story-content { font-size: 1rem; line-height: 1.8; color: #444; overflow: hidden; transition: max-height 0.3s ease; }
.story-content.collapsed { max-height: 200px; }
.story-content :deep(img) { max-width: 100%; border-radius: 8px; margin: 1rem 0; }
.toggle-btn { background: none; border: none; color: #4a6cf7; cursor: pointer; font-size: 0.9rem; padding: 0.5rem 0; }
.toggle-btn:hover { text-decoration: underline; }
</style>
