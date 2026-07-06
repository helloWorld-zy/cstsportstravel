<template>
  <div class="rules-section">
    <div class="rules-header" @click="toggleExpanded">
      <h3 class="rules-title">活动规则</h3>
      <span class="rules-toggle">{{ expanded ? '收起' : '展开' }}</span>
    </div>
    <div v-show="expanded" class="rules-content">
      <div v-if="content" v-html="renderedContent" />
      <p v-else class="rules-empty">暂无活动规则</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  content: { type: String, default: '' }
})

const expanded = ref(false)

const toggleExpanded = () => {
  expanded.value = !expanded.value
}

// Simple markdown-like rendering for rules content
const renderedContent = computed(() => {
  if (!props.content) return ''
  return props.content
    .replace(/\n/g, '<br>')
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
})
</script>

<style scoped>
.rules-section {
  padding: 16px;
  background: #fff;
  border-radius: 8px;
  border: 1px solid #f0f0f0;
}
.rules-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor: pointer;
}
.rules-title {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}
.rules-toggle {
  font-size: 14px;
  color: #1890ff;
}
.rules-content {
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
  font-size: 14px;
  color: #666;
  line-height: 1.8;
}
.rules-empty {
  color: #999;
  text-align: center;
}
</style>
