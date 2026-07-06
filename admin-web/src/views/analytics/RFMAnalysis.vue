<template>
  <div class="rfm-analysis">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>RFM 用户分层分析</span>
          <el-button @click="loadData" :loading="loading">刷新数据</el-button>
        </div>
      </template>

      <!-- Segment Summary Cards -->
      <el-row :gutter="16" style="margin-bottom: 24px">
        <el-col :span="8" v-for="seg in segments" :key="seg.segment">
          <el-card shadow="hover" :style="{ borderTop: `3px solid ${segmentColors[seg.segment]}` }">
            <div class="segment-card">
              <div class="segment-title">{{ segmentLabels[seg.segment] }}</div>
              <div class="segment-count">{{ seg.user_count }} 人</div>
              <div class="segment-pct">{{ (seg.percentage * 100).toFixed(1) }}%</div>
              <el-descriptions :column="1" size="small" style="margin-top: 12px">
                <el-descriptions-item label="平均 R">最近 {{ seg.avg_recency_days?.toFixed(0) }} 天</el-descriptions-item>
                <el-descriptions-item label="平均 F">{{ seg.avg_frequency?.toFixed(1) }} 次/90天</el-descriptions-item>
                <el-descriptions-item label="平均 M">¥{{ ((seg.avg_monetary_cents || 0) / 100).toFixed(0) }}</el-descriptions-item>
              </el-descriptions>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <el-row :gutter="16">
        <el-col :span="12">
          <el-card>
            <template #header><span>用户分层占比</span></template>
            <BaseChart :option="segmentPieOption" :height="350" />
          </el-card>
        </el-col>
        <el-col :span="12">
          <el-card>
            <template #header><span>RFM 评分矩阵</span></template>
            <BaseChart :option="matrixHeatmapOption" :height="350" />
          </el-card>
        </el-col>
      </el-row>

      <!-- Segment descriptions -->
      <el-card style="margin-top: 16px">
        <template #header><span>分层特征与运营建议</span></template>
        <el-collapse v-model="activeSegment">
          <el-collapse-item title="🟢 高价值用户 (High Value)" name="high_value">
            <p><strong>特征：</strong>近期活跃、高频消费、高客单价。是平台核心收入来源。</p>
            <p><strong>运营建议：</strong>VIP专属服务、优先客服通道、专属优惠券、新品优先体验、生日/节日关怀。</p>
          </el-collapse-item>
          <el-collapse-item title="🟡 中价值用户 (Medium Value)" name="medium_value">
            <p><strong>特征：</strong>有一定消费频次和金额，但活跃度或消费力有提升空间。</p>
            <p><strong>运营建议：</strong>精准推荐、满减促销、复购激励、会员升级引导、流失预警干预。</p>
          </el-collapse-item>
          <el-collapse-item title="🔴 低价值用户 (Low Value)" name="low_value">
            <p><strong>特征：</strong>低频、低消费或长期未活跃。需要激活或放弃投入。</p>
            <p><strong>运营建议：</strong>唤醒推送（限时优惠）、新用户引导流程优化、降低获客成本、自然流失不追回。</p>
          </el-collapse-item>
        </el-collapse>
      </el-card>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import BaseChart from '@/components/charts/BaseChart.vue'
import request from '@/utils/request'

const loading = ref(false)
const segments = ref<any[]>([])
const matrix = ref<any[]>([])
const activeSegment = ref('high_value')

const segmentLabels: Record<string, string> = {
  high_value: '高价值用户',
  medium_value: '中价值用户',
  low_value: '低价值用户',
}

const segmentColors: Record<string, string> = {
  high_value: '#67c23a',
  medium_value: '#e6a23c',
  low_value: '#f56c6c',
}

const segmentPieOption = computed(() => ({
  tooltip: { trigger: 'item', formatter: '{b}: {c} ({d}%)' },
  legend: { bottom: 0 },
  series: [{
    type: 'pie',
    radius: ['40%', '65%'],
    label: { formatter: '{b}\n{d}%' },
    data: segments.value.map(s => ({
      name: segmentLabels[s.segment] || s.segment,
      value: s.user_count,
      itemStyle: { color: segmentColors[s.segment] },
    })),
  }],
}))

const matrixHeatmapOption = computed(() => {
  const data = matrix.value.map(m => [m.r_score - 1, m.f_score - 1, m.count])
  return {
    tooltip: { formatter: (p: any) => `R=${p.data[0] + 1}, F=${p.data[1] + 1}: ${p.data[2]} 人` },
    xAxis: { type: 'category', data: ['R1', 'R2', 'R3', 'R4', 'R5'], name: 'Recency' },
    yAxis: { type: 'category', data: ['F1', 'F2', 'F3', 'F4', 'F5'], name: 'Frequency' },
    visualMap: {
      min: 0,
      max: Math.max(...matrix.value.map(m => m.count), 100),
      calculable: true,
      orient: 'horizontal',
      left: 'center',
      bottom: 0,
    },
    series: [{
      type: 'heatmap',
      data,
      label: { show: true },
      emphasis: { itemStyle: { shadowBlur: 10 } },
    }],
  }
})

const loadData = async () => {
  loading.value = true
  try {
    const res = await request.get('/admin/analytics/users/rfm')
    segments.value = res.data?.segments || []
    matrix.value = res.data?.matrix || []
  } catch (err) {
    console.error('Failed to load RFM data:', err)
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.card-header { display: flex; justify-content: space-between; align-items: center; }
.segment-card { text-align: center; }
.segment-title { font-size: 16px; font-weight: bold; margin-bottom: 8px; }
.segment-count { font-size: 24px; font-weight: bold; }
.segment-pct { font-size: 14px; color: #909399; }
</style>
