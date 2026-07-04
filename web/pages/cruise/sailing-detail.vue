<template>
  <div class="sailing-detail-page">
    <div v-if="!sailing" class="loading">加载中...</div>
    <template v-else>
      <div class="sailing-header">
        <h1>{{ sailing.route_name }}</h1>
        <div class="header-info">
          <span>{{ sailing.ship_name_cn || '' }}</span>
          <span>{{ sailing.departure_date }} - {{ sailing.return_date }}</span>
          <span>{{ sailing.duration_days }}天</span>
          <span>{{ sailing.departure_port }}出发</span>
        </div>
      </div>

      <!-- Day-by-Day Timeline -->
      <div v-if="sailing.ports_of_call?.length" class="timeline-section">
        <h2>行程安排</h2>
        <div class="timeline">
          <div v-for="(port, i) in sailing.ports_of_call" :key="i" class="timeline-item" :class="port.stop_type">
            <div class="timeline-marker" />
            <div class="timeline-content">
              <h4>Day {{ port.port_order }} - {{ port.port_name }}</h4>
              <p v-if="port.stop_type === 'port_day'">到港: {{ formatTime(port.arrival_time) }} | 离港: {{ formatTime(port.departure_time) }}</p>
              <p v-else>海上航行日</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Route Map -->
      <div v-if="sailing.route_map_url" class="route-map">
        <img :src="sailing.route_map_url" :alt="sailing.route_name" />
      </div>

      <!-- Cabin Comparison -->
      <div class="cabin-section">
        <h2>选择舱房</h2>
        <CabinComparison :categories="cabinCategories" @select="onCabinSelect" />
      </div>

      <!-- Guest Count -->
      <div v-if="selectedCabin" class="guest-section">
        <h2>入住人数</h2>
        <div class="guest-selector">
          <button v-for="n in selectedCabin.max_occupancy" :key="n" :class="{ active: guestCount === n }" @click="guestCount = n">{{ n }}人</button>
        </div>
        <PriceCalculator v-if="priceResult" :result="priceResult" />
        <button class="btn-book" @click="goToBooking">立即预订</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const sailingId = computed(() => Number(route.query.id))

const sailing = ref<any>(null)
const cabinCategories = ref<any[]>([])
const selectedCabin = ref<any>(null)
const guestCount = ref(2)
const priceResult = ref<any>(null)

const formatTime = (t?: string) => {
  if (!t) return ''
  try { return new Date(t).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' }) } catch { return t }
}

const fetchSailing = async () => {
  try {
    const data = await $fetch<any>(`/api/v1/cruise/sailings/${sailingId.value}`)
    sailing.value = data
  } catch (e) { console.error(e) }
}

const fetchCabinComparison = async () => {
  try {
    const data = await $fetch<any>(`/api/v1/cruise/sailings/${sailingId.value}/cabin-comparison`)
    cabinCategories.value = data?.categories || []
  } catch (e) { console.error(e) }
}

const onCabinSelect = async (subType: any) => {
  selectedCabin.value = subType
  await calculatePrice()
}

const calculatePrice = async () => {
  if (!selectedCabin.value) return
  try {
    const guests = Array.from({ length: guestCount.value }, (_, i) => ({ ordinal: i + 1 }))
    const data = await $fetch<any>(`/api/v1/cruise/sailings/${sailingId.value}/calculate-price`, {
      method: 'POST',
      body: { cabin_category_id: selectedCabin.value.id || 1, guests }
    })
    priceResult.value = data
  } catch (e) { console.error(e) }
}

watch(guestCount, calculatePrice)

const goToBooking = () => {
  router.push(`/cruise/booking?sailing_id=${sailingId.value}&cabin_category_id=${selectedCabin.value?.id || ''}&guests=${guestCount.value}`)
}

onMounted(() => {
  fetchSailing()
  fetchCabinComparison()
})
</script>

<style scoped>
.sailing-detail-page { max-width: 1200px; margin: 0 auto; padding: 1rem; }
.sailing-header { margin-bottom: 2rem; }
.sailing-header h1 { font-size: 1.8rem; color: #1a1a2e; margin-bottom: 0.5rem; }
.header-info { display: flex; gap: 1.5rem; color: #666; flex-wrap: wrap; }
.timeline-section { margin-bottom: 2rem; }
.timeline-section h2 { font-size: 1.5rem; color: #1a1a2e; margin-bottom: 1rem; }
.timeline { position: relative; padding-left: 2rem; }
.timeline::before { content: ''; position: absolute; left: 8px; top: 0; bottom: 0; width: 2px; background: #4a6cf7; }
.timeline-item { position: relative; margin-bottom: 1.5rem; }
.timeline-marker { position: absolute; left: -2rem; top: 4px; width: 16px; height: 16px; border-radius: 50%; background: #4a6cf7; border: 3px solid #fff; box-shadow: 0 0 0 2px #4a6cf7; }
.timeline-item.sea_day .timeline-marker { background: #93c5fd; box-shadow: 0 0 0 2px #93c5fd; }
.timeline-content h4 { font-size: 1.1rem; color: #333; }
.timeline-content p { color: #666; font-size: 0.9rem; }
.route-map { margin-bottom: 2rem; text-align: center; }
.route-map img { max-width: 100%; border-radius: 12px; }
.cabin-section h2 { font-size: 1.5rem; color: #1a1a2e; margin-bottom: 1rem; }
.guest-section { margin-top: 2rem; padding: 2rem; background: #f8f9ff; border-radius: 12px; }
.guest-section h2 { font-size: 1.3rem; color: #1a1a2e; margin-bottom: 1rem; }
.guest-selector { display: flex; gap: 1rem; margin-bottom: 1.5rem; }
.guest-selector button { padding: 0.75rem 1.5rem; border: 2px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; font-size: 1rem; }
.guest-selector button.active { border-color: #4a6cf7; background: #4a6cf7; color: #fff; }
.btn-book { width: 100%; padding: 1rem; background: #ff6b35; color: #fff; border: none; border-radius: 8px; font-size: 1.2rem; cursor: pointer; margin-top: 1rem; }
.btn-book:hover { background: #e55a25; }
</style>
