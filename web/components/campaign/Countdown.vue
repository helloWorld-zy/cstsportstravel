<template>
  <div class="countdown-section">
    <h3 v-if="title" class="countdown-title">{{ title }}</h3>
    <div class="countdown-timer">
      <div class="time-block">
        <span class="time-value">{{ days }}</span>
        <span class="time-label">天</span>
      </div>
      <span class="time-separator">:</span>
      <div class="time-block">
        <span class="time-value">{{ hours }}</span>
        <span class="time-label">时</span>
      </div>
      <span class="time-separator">:</span>
      <div class="time-block">
        <span class="time-value">{{ minutes }}</span>
        <span class="time-label">分</span>
      </div>
      <span class="time-separator">:</span>
      <div class="time-block">
        <span class="time-value">{{ seconds }}</span>
        <span class="time-label">秒</span>
      </div>
    </div>
    <p v-if="expired" class="countdown-expired">活动已结束</p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  end_time: { type: String, required: true },
  title: { type: String, default: '' }
})

const now = ref(Date.now())
let timer = null

const endMs = computed(() => new Date(props.end_time).getTime())
const remaining = computed(() => Math.max(0, endMs.value - now.value))
const expired = computed(() => remaining.value <= 0)

const days = computed(() => String(Math.floor(remaining.value / 86400000)).padStart(2, '0'))
const hours = computed(() => String(Math.floor((remaining.value % 86400000) / 3600000)).padStart(2, '0'))
const minutes = computed(() => String(Math.floor((remaining.value % 3600000) / 60000)).padStart(2, '0'))
const seconds = computed(() => String(Math.floor((remaining.value % 60000) / 1000)).padStart(2, '0'))

onMounted(() => {
  timer = setInterval(() => { now.value = Date.now() }, 1000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.countdown-section {
  text-align: center;
  padding: 20px;
  background: linear-gradient(135deg, #ff4d4f, #ff7875);
  border-radius: 8px;
  color: #fff;
}
.countdown-title {
  margin: 0 0 12px;
  font-size: 20px;
  font-weight: 600;
}
.countdown-timer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.time-block {
  display: flex;
  flex-direction: column;
  align-items: center;
}
.time-value {
  font-size: 36px;
  font-weight: 700;
  background: rgba(0, 0, 0, 0.2);
  border-radius: 8px;
  padding: 4px 12px;
  min-width: 56px;
  font-variant-numeric: tabular-nums;
}
.time-label {
  font-size: 12px;
  margin-top: 4px;
  opacity: 0.9;
}
.time-separator {
  font-size: 28px;
  font-weight: 700;
  margin-top: -16px;
}
.countdown-expired {
  margin: 12px 0 0;
  font-size: 14px;
  opacity: 0.8;
}
</style>
