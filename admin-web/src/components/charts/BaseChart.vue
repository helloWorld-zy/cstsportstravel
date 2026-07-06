<template>
  <div ref="chartRef" :style="{ width: '100%', height: height + 'px' }"></div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import * as echarts from 'echarts'

interface Props {
  option: echarts.EChartsOption
  height?: number
  autoResize?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  height: 400,
  autoResize: true,
})

const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null

const initChart = () => {
  if (!chartRef.value) return
  chart = echarts.init(chartRef.value)
  chart.setOption(props.option)
}

const updateChart = () => {
  if (!chart) return
  chart.setOption(props.option, { notMerge: true })
}

const handleResize = () => {
  chart?.resize()
}

watch(() => props.option, updateChart, { deep: true })

onMounted(() => {
  nextTick(initChart)
  if (props.autoResize) {
    window.addEventListener('resize', handleResize)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
})

defineExpose({ handleResize })
</script>
