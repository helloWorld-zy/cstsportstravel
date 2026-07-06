<template>
  <div class="user-dashboard">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户数据看板</span>
          <el-date-picker v-model="dateRange" type="daterange" range-separator="至"
            start-placeholder="开始日期" end-placeholder="结束日期" value-format="YYYY-MM-DD"
            @change="loadData" />
        </div>
      </template>

      <!-- Summary -->
      <el-row :gutter="16" style="margin-bottom: 24px">
        <el-col :span="6">
          <el-statistic title="注册量" :value="dashboard.register_count || 0" suffix="人" />
        </el-col>
        <el-col :span="6">
          <el-statistic title="DAU (日活)" :value="dashboard.dau || 0" suffix="人" />
        </el-col>
        <el-col :span="6">
          <el-statistic title="MAU (月活)" :value="dashboard.mau || 0" suffix="人" />
        </el-col>
        <el-col :span="6">
          <el-statistic title="复购率" :value="((dashboard.repurchase_rate || 0) * 100).toFixed(1)" suffix="%" />
        </el-col>
      </el-row>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="用户画像" name="profile">
          <el-row :gutter="16">
            <el-col :span="12">
              <el-card>
                <template #header><span>性别分布</span></template>
                <BaseChart :option="genderPieOption" :height="300" />
              </el-card>
            </el-col>
            <el-col :span="12">
              <el-card>
                <template #header><span>年龄分布</span></template>
                <BaseChart :option="ageBarOption" :height="300" />
              </el-card>
            </el-col>
          </el-row>
          <el-row :gutter="16" style="margin-top: 16px">
            <el-col :span="12">
              <el-card>
                <template #header><span>城市分布 TOP10</span></template>
                <BaseChart :option="cityBarOption" :height="300" />
              </el-card>
            </el-col>
            <el-col :span="12">
              <el-card>
                <template #header><span>消费能力分布</span></template>
                <BaseChart :option="spendingPieOption" :height="300" />
              </el-card>
            </el-col>
          </el-row>
        </el-tab-pane>
        <el-tab-pane label="留存分析" name="retention">
          <el-table :data="retention" style="width: 100%">
            <el-table-column prop="cohort_date" label="注册日期" width="120" />
            <el-table-column prop="cohort_size" label="注册人数" width="100" />
            <el-table-column label="次日留存" width="100">
              <template #default="{ row }">
                <el-tag :type="getRetentionColor(row.retention_1d)">
                  {{ (row.retention_1d * 100).toFixed(1) }}%
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="7日留存" width="100">
              <template #default="{ row }">
                <el-tag :type="getRetentionColor(row.retention_7d)">
                  {{ (row.retention_7d * 100).toFixed(1) }}%
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="30日留存" width="100">
              <template #default="{ row }">
                <el-tag :type="getRetentionColor(row.retention_30d)">
                  {{ (row.retention_30d * 100).toFixed(1) }}%
                </el-tag>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import BaseChart from '@/components/charts/BaseChart.vue'
import request from '@/utils/request'

const dateRange = ref<string[]>([])
const activeTab = ref('profile')
const dashboard = ref<any>({})
const retention = ref<any[]>([])

const makeDistributionChart = (data: any[], chartType: string) => {
  if (chartType === 'pie') {
    return {
      tooltip: { trigger: 'item' },
      series: [{
        type: 'pie',
        radius: ['40%', '70%'],
        data: data.map(d => ({ name: d.dimension, value: d.count })),
      }],
    }
  }
  return {
    tooltip: { trigger: 'axis' },
    xAxis: { type: 'category', data: data.map(d => d.dimension), axisLabel: { rotate: 30 } },
    yAxis: { type: 'value' },
    series: [{ type: 'bar', data: data.map(d => d.count) }],
  }
}

const genderPieOption = computed(() =>
  makeDistributionChart(dashboard.value.user_profile?.gender_distribution || [], 'pie')
)
const ageBarOption = computed(() =>
  makeDistributionChart(dashboard.value.user_profile?.age_distribution || [], 'bar')
)
const cityBarOption = computed(() =>
  makeDistributionChart((dashboard.value.user_profile?.city_distribution || []).slice(0, 10), 'bar')
)
const spendingPieOption = computed(() =>
  makeDistributionChart(dashboard.value.user_profile?.spending_power || [], 'pie')
)

const getRetentionColor = (rate: number) => {
  if (rate >= 0.4) return 'success'
  if (rate >= 0.2) return 'warning'
  return 'danger'
}

const loadData = async () => {
  const today = new Date()
  const dateFrom = dateRange.value?.[0] || new Date(today.getFullYear(), today.getMonth(), 1).toISOString().split('T')[0]
  const dateTo = dateRange.value?.[1] || today.toISOString().split('T')[0]

  try {
    const [dashRes, retRes] = await Promise.all([
      request.get(`/admin/analytics/users/dashboard?date_from=${dateFrom}&date_to=${dateTo}`),
      request.get(`/admin/analytics/users/retention?cohort_date_from=${dateFrom}&cohort_date_to=${dateTo}&retention_days=30`),
    ])
    dashboard.value = dashRes.data || {}
    retention.value = retRes.data?.retention || []
  } catch (err) {
    console.error('Failed to load user data:', err)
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
