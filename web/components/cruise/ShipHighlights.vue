<template>
  <div class="ship-highlights">
    <h2>船舶亮点</h2>
    <div class="highlights-grid">
      <div v-for="(item, i) in highlightList" :key="i" class="highlight-card">
        <div class="highlight-icon">{{ getIcon(item.icon) }}</div>
        <h4>{{ item.label }}</h4>
        <p>{{ item.value }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Highlight {
  icon: string
  label: string
  value: string
}

const props = defineProps<{ highlights?: Highlight[] | string | null }>()

const highlightList = computed<Highlight[]>(() => {
  if (!props.highlights) return []
  if (typeof props.highlights === 'string') {
    try { return JSON.parse(props.highlights) } catch { return [] }
  }
  return props.highlights
})

const iconMap: Record<string, string> = {
  cabin: '🛏️', dining: '🍽️', fitness: '💪', entertainment: '🎭',
  pool: '🏊', spa: '💆', kids: '👶', shopping: '🛍️',
  bar: '🍸', outdoor: '⛵', wifi: '📶'
}

const getIcon = (icon: string) => iconMap[icon] || '✨'
</script>

<style scoped>
.ship-highlights { padding: 2rem 0; }
.ship-highlights h2 { font-size: 1.5rem; margin-bottom: 1.5rem; color: #1a1a2e; }
.highlights-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 1.5rem; }
@media (max-width: 1024px) { .highlights-grid { grid-template-columns: repeat(2, 1fr); } }
@media (max-width: 640px) { .highlights-grid { grid-template-columns: 1fr; } }
.highlight-card { background: linear-gradient(135deg, #f8f9ff 0%, #eef1ff 100%); border-radius: 12px; padding: 1.5rem; text-align: center; transition: transform 0.2s, box-shadow 0.2s; }
.highlight-card:hover { transform: translateY(-4px); box-shadow: 0 8px 24px rgba(0,0,0,0.08); }
.highlight-icon { font-size: 2.5rem; margin-bottom: 0.5rem; }
.highlight-card h4 { font-size: 1rem; color: #333; margin-bottom: 0.5rem; }
.highlight-card p { font-size: 0.875rem; color: #666; line-height: 1.5; }
</style>
