<template>
  <div class="countdown-preview">
    <span v-if="title" class="countdown-title">{{ title }}</span>
    <div class="countdown-blocks">
      <span class="block">00</span>:<span class="block">00</span>:<span class="block">00</span>
    </div>
  </div>
</template>

<script setup>
defineProps({
  end_time: { type: String, default: '' },
  title: { type: String, default: '' }
})
</script>

<style scoped>
.countdown-preview {
  text-align: center;
  padding: 8px;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  border-radius: 4px;
  color: #fff;
}
.countdown-title { font-size: 11px; display: block; margin-bottom: 4px; }
.countdown-blocks { font-size: 14px; font-weight: 700; }
.block {
  background: rgba(0,0,0,0.2);
  padding: 2px 6px;
  border-radius: 3px;
}
</style>
