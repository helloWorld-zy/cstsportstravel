<template>
  <div class="funnel-analysis">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>转化率漏斗分析</span>
        </div>
      </template>

      <!-- Filters -->
      <el-form :inline="true" style="margin-bottom: 16px">
        <el-form-item label="时间范围">
          <el-date-picker v-model="dateRange" type="daterange" range-separator="至"
            start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
            @change="loadData" />
        </el-form-item>
        <el-form-item label="渠道">
          <el-select v-model="filters.channel" clearable placeholder="全部渠道" @change="loadData">
            <el-option label="官网" value="官网" />
            <el-option label="小程序" value="小程序" />
            <el-option label="OTA分销" value="OTA分销" />
          </el-select>
        </el-form-item>
        <el-form-item label="产品类型">
          <el-select v-model="filters.product_type" clearable placeholder="全部" @change="loadData">
            <el-option label="境内游" value="domestic_group" />
            <el-option label="出境游" value="outbound_group" />
            <el-option label="邮轮" value="cruise" />
          </el-select>
        </el-form-item>
      </el-form>

      <el-row :gutter="16">
        <el-col :span="14">
          <BaseChart :option="funnelChartOption" :height="450" />
        </el-col>
        <el-col :span="10">
          <el-table :data="stages" style="width: 100%">
            <el-table-column prop="name" label="环节" width="100" />
            <el-table-column prop="count" label="数量" width="120">
              <template #default="{ row }">{{ row.count.toLocaleString() }}</template>
            </el-table-column>
            <el-table-column label="转化率" width="100">
              <template #default="{ row }">
                <el-tag :type="getRateColor(row.rate)">{{ (row.rate * 100).toFixed(1) }}%</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="流失率" width="100">
              <template #default="{ row, $index }">
                <span v-if="$index > 0" style="color: #f56c6c">
                  {{ ((1 - row.rate) * 100).toFixed(1) }}%
                </span>
                <span v-else>-</span>
              </template>
            </el-table-column>
          </el-table>
        </el-col>
      </el-row>
    </el-card>

    <!-- Channel comparison -->
    <el-card style="margin-top: 16px" v-if="channelFunnel.length > 0">
      <template #header><span>渠道对比</span></template>
      <BaseChart :option="channelCompareOption" :height="350" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import BaseChart from '@/components/charts/BaseChart.vue'
import request from '@/utils/request'

const dateRange = ref<string[]>([])
const filters = ref({ channel: '', product_type: '' })
const stages = ref<any[]>([])
const channelFunnel = ref<any[]>([])

const funnelChartOption = computed(() => ({
  tooltip: { trigger: 'item', formatter: '{b}: {c}' },
  series: [{
    type: 'funnel',
    left: '10%',
    top: 60,
    bottom: 60,
    width: '80%',
    min: 0,
    max: stages.value.length > 0 ? stages.value[0].count : 100,
    minSize: '0%',
    maxSize: '100%',
    sort: 'none',
    gap: 2,
    label: { show: true, position: 'inside', formatter: '{b}\n{c}' },
    data: stages.value.map(s => ({ name: s.name, value: s.count })),
  }],
}))

const channelCompareOption = computed(() => {
  const stageNames = stages.value.map(s => s.name)
  return {
    tooltip: { trigger: 'axis' },
    legend: { data: channelFunnel.value.map(c => c.channel) },
    xAxis: { type: 'category', data: stageNames },
    yAxis: { type: 'value' },
    series: channelFunnel.value.map(c => ({
      name: c.channel,
      type: 'line',
      data: c.stages?.map((s: any) => s.count) || [],
      smooth: true,
    })),
  }
})

const getRateColor = (rate: number) => {
  if (rate >= 0.8) return 'success'
  if (rate >= 0.5) return 'warning'
  return 'danger'
}

const loadData = async () => {
  if (!dateRange.value || dateRange.value.length < 2) return
  const params = new URLSearchParams({
    date_from: dateRange.value[0],
    date_to: dateRange.value[1],
  })
  if (filters.value.channel) params.set('channel', filters.value.channel)
  if (filters.value.product_type) params.set('product_type', filters.value.product_type)

  try {
    const [funnelRes, channelRes] = await Promise.all([
      request.get(`/admin/analytics/funnel?${params}`),
      request.get(`/admin/analytics/channels?date_from=${dateRange.value[0]}&date_to=${dateRange.value[1]}`),
    ])
    stages.value = funnelRes.data?.stages || []
    channelFunnel.value = channelRes.data || []
  } catch (err) {
    console.error('Failed to load funnel data:', err)
  }
}

onMounted(() => {
  const today = new Date()
  dateRange.value = [
    new Date(today.getFullYear(), today.getMonth(), 1).toISOString().split('T')[0],
    today.toISOString().split('T')[0],
  ]
  loadData()
})
</script>

<style scoped>
.card-header { display: flex; justify-content: space-between; align-items: center; }
</style>
