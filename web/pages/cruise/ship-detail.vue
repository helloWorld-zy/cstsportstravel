<template>
  <div class="ship-detail-page">
    <div v-if="!ship" class="loading">加载中...</div>
    <template v-else>
      <!-- 1. ShipHero -->
      <ShipHero :media="ship.hero_media" />

      <!-- 2. Promo Headline -->
      <div v-if="ship.promo_headline" class="promo-section">
        <h1>{{ ship.promo_headline }}</h1>
        <p v-if="ship.promo_subheadline">{{ ship.promo_subheadline }}</p>
      </div>

      <!-- 3. ShipHighlights -->
      <ShipHighlights :highlights="ship.highlights" />

      <!-- 4. ShipStory -->
      <ShipStory :background="ship.company_background" />

      <!-- 5. Core Parameters -->
      <div class="core-params">
        <h2>船舶参数</h2>
        <div class="params-grid">
          <div class="param"><span class="label">总吨位</span><span class="value">{{ ship.gross_tonnage?.toLocaleString() }}吨</span></div>
          <div class="param"><span class="label">载客量</span><span class="value">{{ ship.passenger_capacity?.toLocaleString() }}人</span></div>
          <div class="param"><span class="label">船员数</span><span class="value">{{ ship.crew_count?.toLocaleString() }}人</span></div>
          <div class="param"><span class="label">舱房数</span><span class="value">{{ ship.cabin_count?.toLocaleString() }}间</span></div>
          <div class="param"><span class="label">首航年份</span><span class="value">{{ ship.maiden_year }}年</span></div>
          <div class="param"><span class="label">甲板层数</span><span class="value">{{ ship.deck_count }}层</span></div>
          <div v-if="ship.length_meters" class="param"><span class="label">船长</span><span class="value">{{ ship.length_meters }}米</span></div>
          <div v-if="ship.speed_knots" class="param"><span class="label">航速</span><span class="value">{{ ship.speed_knots }}节</span></div>
        </div>
      </div>

      <!-- 6. Facilities Tab -->
      <div class="facilities-section">
        <h2>船上设施</h2>
        <div class="facility-tabs">
          <button v-for="cat in ship.facilities" :key="cat.category_code" :class="{ active: activeFacilityTab === cat.category_code }" @click="activeFacilityTab = cat.category_code">{{ cat.category_name }}</button>
        </div>
        <div v-if="activeFacilityGroup" class="facility-list">
          <div v-for="f in activeFacilityGroup.facilities" :key="f.id" class="facility-item">
            <h4>{{ f.name_cn }}</h4>
            <p v-if="f.deck_location">{{ f.deck_location }}</p>
            <p v-if="f.description_cn">{{ f.description_cn }}</p>
          </div>
        </div>
        <div v-if="ship.deck_plan_url" class="deck-plan">
          <a :href="ship.deck_plan_url" target="_blank">查看甲板平面图</a>
        </div>
      </div>

      <!-- 7. Cabin Comparison -->
      <div v-if="selectedSailingId" class="cabin-section">
        <h2>舱房类型</h2>
        <CabinComparison :categories="cabinCategories" @select="onCabinSelect" />
      </div>

      <!-- 8. Upcoming Sailings -->
      <div class="sailings-section">
        <h2>可预订航次</h2>
        <div class="sailing-list">
          <div v-for="s in ship.upcoming_sailings" :key="s.sailing_id" class="sailing-item" @click="goToSailingDetail(s.sailing_id)">
            <span class="sailing-date">{{ s.departure_date }}</span>
            <span class="sailing-route">{{ s.route_name }}</span>
            <span class="sailing-duration">{{ s.duration_days }}天</span>
            <span class="sailing-price">{{ s.min_price_display }}起</span>
            <button class="btn-detail">查看详情</button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const shipId = computed(() => Number(route.params.id || route.query.id))

const ship = ref<any>(null)
const cabinCategories = ref<any[]>([])
const activeFacilityTab = ref('')
const selectedSailingId = ref<number | null>(null)

const activeFacilityGroup = computed(() => {
  return ship.value?.facilities?.find((f: any) => f.category_code === activeFacilityTab.value)
})

const fetchShip = async () => {
  try {
    const data = await $fetch<any>(`/api/v1/cruise/ships/${shipId.value}`)
    ship.value = data
    if (data?.facilities?.length) {
      activeFacilityTab.value = data.facilities[0].category_code
    }
  } catch (e) { console.error('fetch ship error', e) }
}

const fetchCabinComparison = async (sailingId: number) => {
  try {
    const data = await $fetch<any>(`/api/v1/cruise/sailings/${sailingId}/cabin-comparison`)
    cabinCategories.value = data?.categories || []
    selectedSailingId.value = sailingId
  } catch (e) { console.error('fetch cabin comparison error', e) }
}

const onCabinSelect = (subType: any) => {
  if (selectedSailingId.value) {
    router.push(`/cruise/booking?sailing_id=${selectedSailingId.value}&cabin_category_id=${subType.id || ''}`)
  }
}

const goToSailingDetail = (id: number) => {
  router.push(`/cruise/sailing-detail?id=${id}`)
}

onMounted(fetchShip)
</script>

<style scoped>
.ship-detail-page { max-width: 1200px; margin: 0 auto; padding: 1rem; }
.promo-section { text-align: center; padding: 2rem 0; }
.promo-section h1 { font-size: 2rem; color: #1a1a2e; margin-bottom: 0.5rem; }
.promo-section p { font-size: 1.1rem; color: #666; }
.core-params { padding: 2rem 0; }
.core-params h2, .facilities-section h2, .cabin-section h2, .sailings-section h2 { font-size: 1.5rem; color: #1a1a2e; margin-bottom: 1rem; }
.params-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 1rem; }
.param { background: #f8f9ff; border-radius: 8px; padding: 1rem; text-align: center; }
.param .label { display: block; font-size: 0.85rem; color: #999; margin-bottom: 0.25rem; }
.param .value { display: block; font-size: 1.1rem; font-weight: 600; color: #333; }
.facility-tabs { display: flex; gap: 0.5rem; flex-wrap: wrap; margin-bottom: 1.5rem; }
.facility-tabs button { padding: 0.5rem 1rem; border: 1px solid #ddd; border-radius: 20px; background: #fff; cursor: pointer; font-size: 0.9rem; }
.facility-tabs button.active { background: #4a6cf7; color: #fff; border-color: #4a6cf7; }
.facility-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 1rem; }
.facility-item { background: #fff; border: 1px solid #eef0f5; border-radius: 8px; padding: 1rem; }
.facility-item h4 { font-size: 1rem; color: #333; margin-bottom: 0.25rem; }
.facility-item p { font-size: 0.85rem; color: #666; }
.deck-plan { margin-top: 1rem; }
.deck-plan a { color: #4a6cf7; text-decoration: underline; }
.sailing-list { display: flex; flex-direction: column; gap: 0.75rem; }
.sailing-item { display: flex; align-items: center; gap: 1.5rem; padding: 1rem 1.5rem; background: #fff; border: 1px solid #eef0f5; border-radius: 8px; cursor: pointer; transition: border-color 0.2s; }
.sailing-item:hover { border-color: #4a6cf7; }
.sailing-date { font-weight: 600; color: #333; min-width: 100px; }
.sailing-route { flex: 1; color: #666; }
.sailing-duration { color: #999; }
.sailing-price { color: #ff6b35; font-weight: 600; min-width: 100px; text-align: right; }
.btn-detail { padding: 0.5rem 1rem; background: #4a6cf7; color: #fff; border: none; border-radius: 6px; cursor: pointer; }
@media (max-width: 768px) { .params-grid { grid-template-columns: repeat(2, 1fr); } }
</style>
