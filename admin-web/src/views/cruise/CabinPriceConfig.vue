<template>
  <div class="cabin-price-config">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>舱房价格配置</span>
        </div>
      </template>

      <!-- Sailing & Category Selection -->
      <el-form :inline="true" size="default" style="margin-bottom: 16px">
        <el-form-item label="航次">
          <el-select v-model="selectedSailing" placeholder="选择航次" filterable @change="onSailingChange" style="width: 300px">
            <el-option v-for="s in sailings" :key="s.id"
              :label="`${s.sailing_number} - ${s.route_name} (${s.departure_date?.substring(0, 10)})`"
              :value="s.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="舱房类型">
          <el-select v-model="selectedCategory" placeholder="选择舱房类型" @change="loadPrices" style="width: 250px">
            <el-option v-for="c in categories" :key="c.id"
              :label="`${c.name_cn}${c.sub_type_name_cn ? ' - ' + c.sub_type_name_cn : ''}`"
              :value="c.id" />
          </el-select>
        </el-form-item>
      </el-form>

      <!-- Price Matrix (4 rows for guest ordinal 1-4) -->
      <el-card v-if="selectedSailing && selectedCategory" shadow="never" style="margin-bottom: 16px">
        <template #header>
          <div class="card-header">
            <span>按人计价配置（各序位价格独立设置）</span>
          </div>
        </template>

        <el-table :data="priceRows" border size="default">
          <el-table-column label="客人序位" width="120">
            <template #default="{ row }">
              <el-tag>第{{ row.guest_ordinal }}人</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="人均价格（分）" min-width="150">
            <template #default="{ row }">
              <el-input-number v-model="row.price_cents" :min="0" :step="1000" size="default" style="width: 180px" />
            </template>
          </el-table-column>
          <el-table-column label="税费（分）" min-width="150">
            <template #default="{ row }">
              <el-input-number v-model="row.tax_cents" :min="0" :step="100" size="default" style="width: 180px" />
            </template>
          </el-table-column>
          <el-table-column label="服务费（分）" min-width="150">
            <template #default="{ row }">
              <el-input-number v-model="row.service_fee_cents" :min="0" :step="100" size="default" style="width: 180px" />
            </template>
          </el-table-column>
          <el-table-column label="每人合计" width="140">
            <template #default="{ row }">
              <span class="price-display">¥{{ ((row.price_cents + row.tax_cents + row.service_fee_cents) / 100).toFixed(2) }}</span>
            </template>
          </el-table-column>
        </el-table>

        <!-- Age Range Pricing (optional, for promotions) -->
        <div style="margin-top: 16px">
          <el-divider content-position="left">年龄段差异化定价（可选，仅促销活动时启用）</el-divider>

          <div v-for="ordinal in [2, 3, 4]" :key="ordinal" style="margin-bottom: 16px">
            <div style="margin-bottom: 8px; font-weight: 500">
              第{{ ordinal }}人 年龄段定价
              <el-button size="small" type="primary" text @click="addAgeRange(ordinal)">
                添加年龄段
              </el-button>
            </div>

            <el-table v-if="ageRangeGroups[ordinal]?.length" :data="ageRangeGroups[ordinal]" border size="small">
              <el-table-column label="年龄下限" width="120">
                <template #default="{ row }">
                  <el-input-number v-model="row.age_min" :min="0" :max="120" size="small" controls-position="right" style="width: 100px" />
                </template>
              </el-table-column>
              <el-table-column label="年龄上限" width="120">
                <template #default="{ row }">
                  <el-input-number v-model="row.age_max" :min="0" :max="120" size="small" controls-position="right" style="width: 100px" />
                </template>
              </el-table-column>
              <el-table-column label="价格（分）" width="160">
                <template #default="{ row }">
                  <el-input-number v-model="row.price_cents" :min="0" size="small" style="width: 140px" />
                </template>
              </el-table-column>
              <el-table-column label="税费（分）" width="140">
                <template #default="{ row }">
                  <el-input-number v-model="row.tax_cents" :min="0" size="small" style="width: 120px" />
                </template>
              </el-table-column>
              <el-table-column label="服务费（分）" width="140">
                <template #default="{ row }">
                  <el-input-number v-model="row.service_fee_cents" :min="0" size="small" style="width: 120px" />
                </template>
              </el-table-column>
              <el-table-column label="标签" width="120">
                <template #default="{ row }">
                  <el-input v-model="row.label" size="small" placeholder="如：儿童" />
                </template>
              </el-table-column>
              <el-table-column label="操作" width="80">
                <template #default="{ $index }">
                  <el-button size="small" type="danger" text @click="ageRangeGroups[ordinal].splice($index, 1)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
            <el-empty v-else description="未配置年龄段定价" :image-size="40" />
          </div>
        </div>

        <div style="text-align: right; margin-top: 16px">
          <el-button type="primary" @click="savePrices" :loading="submitting" size="large">保存价格配置</el-button>
        </div>
      </el-card>

      <el-empty v-else description="请先选择航次和舱房类型" />
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const loading = ref(false)
const submitting = ref(false)
const sailings = ref([])
const categories = ref([])
const selectedSailing = ref('')
const selectedCategory = ref('')

const priceRows = ref([
  { guest_ordinal: 1, price_cents: 0, tax_cents: 0, service_fee_cents: 0 },
  { guest_ordinal: 2, price_cents: 0, tax_cents: 0, service_fee_cents: 0 },
  { guest_ordinal: 3, price_cents: 0, tax_cents: 0, service_fee_cents: 0 },
  { guest_ordinal: 4, price_cents: 0, tax_cents: 0, service_fee_cents: 0 },
])

const ageRangeGroups = reactive({
  2: [],
  3: [],
  4: [],
})

async function loadSailings() {
  try {
    const { data } = await axios.get('/api/v1/admin/sailings', { params: { page_size: 100 } })
    sailings.value = data.data?.items || []
  } catch (e) {
    console.error('load sailings error', e)
  }
}

async function loadCategories() {
  try {
    const { data } = await axios.get('/api/v1/admin/cabin-categories', { params: { page_size: 200 } })
    categories.value = data.data?.items || []
  } catch (e) {
    console.error('load categories error', e)
  }
}

function onSailingChange() {
  selectedCategory.value = ''
  if (selectedSailing.value) {
    loadPrices()
  }
}

async function loadPrices() {
  if (!selectedSailing.value || !selectedCategory.value) return

  loading.value = true
  try {
    const { data } = await axios.get('/api/v1/admin/cabin-prices', {
      params: {
        sailing_id: selectedSailing.value,
        cabin_category_id: selectedCategory.value,
      },
    })

    const prices = data.data || []
    if (prices.length > 0) {
      // Populate price rows
      for (const p of prices) {
        const row = priceRows.value.find(r => r.guest_ordinal === p.guest_ordinal)
        if (row) {
          row.price_cents = p.price_cents
          row.tax_cents = p.tax_cents || 0
          row.service_fee_cents = p.service_fee_cents || 0
        }

        // Populate age ranges
        if (p.age_range_prices?.length && p.guest_ordinal >= 2) {
          ageRangeGroups[p.guest_ordinal] = p.age_range_prices.map(ar => ({
            age_min: ar.age_min,
            age_max: ar.age_max,
            price_cents: ar.price_cents,
            tax_cents: ar.tax_cents || 0,
            service_fee_cents: ar.service_fee_cents || 0,
            label: ar.label || '',
          }))
        }
      }
    } else {
      // Reset to defaults
      priceRows.value.forEach(r => {
        r.price_cents = 0
        r.tax_cents = 0
        r.service_fee_cents = 0
      })
      ageRangeGroups[2] = []
      ageRangeGroups[3] = []
      ageRangeGroups[4] = []
    }
  } catch (e) {
    console.error('load prices error', e)
  } finally {
    loading.value = false
  }
}

function addAgeRange(ordinal) {
  if (!ageRangeGroups[ordinal]) ageRangeGroups[ordinal] = []
  ageRangeGroups[ordinal].push({
    age_min: 0,
    age_max: 2,
    price_cents: 0,
    tax_cents: 0,
    service_fee_cents: 0,
    label: '',
  })
}

async function savePrices() {
  submitting.value = true
  try {
    const payload = {
      sailing_id: selectedSailing.value,
      cabin_category_id: selectedCategory.value,
      prices: priceRows.value.map(r => ({
        guest_ordinal: r.guest_ordinal,
        price_cents: r.price_cents,
        tax_cents: r.tax_cents,
        service_fee_cents: r.service_fee_cents,
      })),
      age_range_prices: [],
    }

    // Add age range prices if configured
    for (const ordinal of [2, 3, 4]) {
      if (ageRangeGroups[ordinal]?.length) {
        payload.age_range_prices.push({
          guest_ordinal: ordinal,
          ranges: ageRangeGroups[ordinal],
        })
      }
    }

    await axios.put('/api/v1/admin/cabin-prices', payload)
    ElMessage.success('价格配置保存成功')
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadSailings()
  loadCategories()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.price-display {
  font-weight: 600;
  color: #e6a23c;
  font-size: 16px;
}
</style>
