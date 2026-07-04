<template>
  <div class="cabin-comparison">
    <div v-for="category in categories" :key="category.code" class="cabin-group">
      <h3 class="group-title">{{ category.name_cn }}</h3>
      <div class="sub-type-grid">
        <div v-for="st in category.sub_types" :key="st.sub_type_code || st.sub_type_name_cn" class="sub-type-card" :class="{ selected: selectedSubType === st.sub_type_code }" @click="selectSubType(st)">
          <div class="card-header">
            <h4>{{ st.sub_type_name_cn }}</h4>
            <span v-if="st.sub_type_code" class="sub-code">{{ st.sub_type_code }}</span>
          </div>
          <div class="card-specs">
            <div class="spec"><span class="label">面积</span><span class="value">{{ st.area_sqm }}m²</span></div>
            <div class="spec"><span class="label">窗户</span><span class="value">{{ viewTypeLabel(st.view_type) }}</span></div>
            <div class="spec"><span class="label">容纳</span><span class="value">{{ st.max_occupancy }}人</span></div>
            <div v-if="st.has_balcony" class="spec"><span class="label">阳台</span><span class="value">{{ st.balcony_area_sqm || '-' }}m²</span></div>
          </div>
          <div class="card-price">
            <span class="price-label">起</span>
            <span class="price-value">{{ st.price_from_display }}</span>
            <span class="price-unit">/人</span>
          </div>
          <button class="select-btn" @click.stop="onSelect(st)">选择此舱型</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface SubType {
  sub_type_code: string
  sub_type_name_cn: string
  sub_type_name_en: string
  area_sqm: number
  has_balcony: boolean
  balcony_area_sqm?: number
  view_type: string
  max_occupancy: number
  bed_config: any
  facilities: any
  price_from_cents: number
  price_from_display: string
}

interface Category {
  code: string
  name_cn: string
  name_en: string
  sub_types: SubType[]
}

const props = defineProps<{ categories: Category[] }>()
const emit = defineEmits<{ select: [subType: SubType] }>()

const selectedSubType = ref('')

const viewTypeLabel = (vt: string) => {
  const map: Record<string, string> = { none: '无窗', window: '海景窗', balcony: '阳台', panoramic: '全景' }
  return map[vt] || vt
}

const selectSubType = (st: SubType) => {
  selectedSubType.value = st.sub_type_code
}

const onSelect = (st: SubType) => {
  emit('select', st)
}
</script>

<style scoped>
.cabin-comparison { padding: 2rem 0; }
.cabin-group { margin-bottom: 2rem; }
.group-title { font-size: 1.3rem; color: #1a1a2e; margin-bottom: 1rem; padding-bottom: 0.5rem; border-bottom: 2px solid #4a6cf7; display: inline-block; }
.sub-type-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 1.5rem; }
.sub-type-card { background: #fff; border: 2px solid #eef0f5; border-radius: 12px; padding: 1.5rem; cursor: pointer; transition: all 0.2s; }
.sub-type-card:hover { border-color: #4a6cf7; transform: translateY(-2px); box-shadow: 0 8px 24px rgba(74,108,247,0.1); }
.sub-type-card.selected { border-color: #4a6cf7; background: #f8faff; }
.card-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.card-header h4 { font-size: 1.1rem; color: #333; }
.sub-code { background: #eef0f5; padding: 2px 8px; border-radius: 4px; font-size: 0.8rem; color: #666; }
.card-specs { display: grid; grid-template-columns: 1fr 1fr; gap: 0.5rem; margin-bottom: 1rem; }
.spec { display: flex; justify-content: space-between; }
.spec .label { color: #999; font-size: 0.85rem; }
.spec .value { color: #333; font-size: 0.85rem; font-weight: 500; }
.card-price { text-align: center; margin-bottom: 1rem; padding: 0.75rem; background: #fff8f0; border-radius: 8px; }
.price-label { font-size: 0.8rem; color: #ff6b35; }
.price-value { font-size: 1.5rem; color: #ff6b35; font-weight: 700; }
.price-unit { font-size: 0.8rem; color: #999; }
.select-btn { width: 100%; padding: 0.75rem; background: #4a6cf7; color: #fff; border: none; border-radius: 8px; font-size: 1rem; cursor: pointer; transition: background 0.2s; }
.select-btn:hover { background: #3955d8; }
</style>
