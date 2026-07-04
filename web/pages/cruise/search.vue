<template>
  <div class="cruise-search-page">
    <div class="search-header">
      <h1>邮轮旅行</h1>
      <p>探索全球精选邮轮航线</p>
    </div>

    <!-- Filter Bar -->
    <div class="filter-bar">
      <div class="filter-group">
        <select v-model="filters.route_area">
          <option value="">航线区域</option>
          <option v-for="area in routeAreas" :key="area" :value="area">{{ area }}</option>
        </select>
        <select v-model="filters.departure_port">
          <option value="">出发港口</option>
          <option v-for="port in departurePorts" :key="port" :value="port">{{ port }}</option>
        </select>
        <input type="date" v-model="filters.date_from" placeholder="出发日期起" />
        <input type="date" v-model="filters.date_to" placeholder="出发日期止" />
        <select v-model.number="filters.duration_days">
          <option :value="0">行程天数</option>
          <option :value="3">2-4天</option>
          <option :value="6">5-7天</option>
          <option :value="10">8-14天</option>
          <option :value="15">15天以上</option>
        </select>
        <select v-model.number="filters.cruise_line_id">
          <option :value="0">邮轮公司</option>
          <option v-for="line in cruiseLines" :key="line.id" :value="line.id">{{ line.name_cn }}</option>
        </select>
      </div>
      <div class="filter-actions">
        <button class="btn-search" @click="doSearch">搜索</button>
        <button class="btn-reset" @click="resetFilters">重置</button>
      </div>
    </div>

    <!-- Sort & View Toggle -->
    <div class="sort-bar">
      <div class="sort-options">
        <button
          v-for="opt in sortOptions"
          :key="opt.value"
          :class="{ active: filters.sort_by === opt.value }"
          @click="filters.sort_by = opt.value; doSearch()"
        >
          {{ opt.label }}
        </button>
      </div>
      <div class="view-toggle">
        <button :class="{ active: viewMode === 'card' }" @click="viewMode = 'card'">卡片</button>
        <button :class="{ active: viewMode === 'calendar' }" @click="viewMode = 'calendar'">日历</button>
      </div>
    </div>

    <!-- Results -->
    <div v-if="isLoading" class="loading">
      <div class="spinner" />
      <span>加载中...</span>
    </div>

    <div v-else-if="viewMode === 'calendar'" class="calendar-view">
      <SailingCalendar :ship-id="selectedShipId" @select-sailing="onSelectSailing" />
    </div>

    <div v-else-if="results.items.length === 0" class="empty">
      <svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="11" cy="11" r="8" />
        <line x1="21" y1="21" x2="16.65" y2="16.65" />
      </svg>
      <p>暂无符合条件的邮轮航次</p>
    </div>

    <div v-else class="sailing-grid">
      <SailingCard
        v-for="item in results.items"
        :key="item.sailing_id"
        :sailing="item"
        @click="goToDetail(item)"
      />
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="pagination">
      <button :disabled="filters.page <= 1" @click="prevPage">上一页</button>
      <span>第 {{ filters.page }} / {{ totalPages }} 页</span>
      <button :disabled="filters.page >= totalPages" @click="nextPage">下一页</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SailingItem } from '~/components/cruise/SailingCard.vue'

// ------------------------------------------------------------------
// SEO
// ------------------------------------------------------------------
useHead({
  title: '邮轮旅行 - 搜索航线',
  meta: [
    { name: 'description', content: '搜索全球邮轮航线，东南亚、东北亚、地中海、加勒比海、北欧、阿拉斯加等热门邮轮旅行目的地' }
  ]
})

// ------------------------------------------------------------------
// Static option lists
// ------------------------------------------------------------------
const routeAreas = ['东南亚', '东北亚', '地中海', '加勒比海', '北欧', '阿拉斯加']
const departurePorts = ['上海', '天津', '深圳', '新加坡']
const sortOptions = [
  { label: '价格低→高', value: 'price_asc' },
  { label: '价格高→低', value: 'price_desc' },
  { label: '出发日期', value: 'date_asc' },
  { label: '行程天数', value: 'duration_asc' }
] as const

type SortBy = (typeof sortOptions)[number]['value']

interface CruiseLineOption {
  id: number
  name_cn: string
}

interface SailingSearchResponse {
  items: SailingItem[]
  total: number
  page: number
  page_size: number
}

// ------------------------------------------------------------------
// Filters (reactive state)
// ------------------------------------------------------------------
const filters = reactive({
  route_area: '',
  departure_port: '',
  date_from: '',
  date_to: '',
  duration_days: 0,
  cruise_line_id: 0,
  sort_by: 'price_asc' as SortBy,
  page: 1,
  page_size: 12
})

// ------------------------------------------------------------------
// UI state
// ------------------------------------------------------------------
const viewMode = ref<'card' | 'calendar'>('card')
const selectedShipId = ref<number>(0)
const isLoading = ref(false)

const results = ref<SailingSearchResponse>({
  items: [],
  total: 0,
  page: 1,
  page_size: 12
})

// ------------------------------------------------------------------
// Cruise lines fetched from API
// ------------------------------------------------------------------
const cruiseLines = ref<CruiseLineOption[]>([])

async function fetchCruiseLines() {
  try {
    const data = await $fetch<CruiseLineOption[]>('/api/v1/cruise/cruise-lines')
    cruiseLines.value = data
  } catch {
    // Non-critical — filter will still work, just without the dropdown
    console.warn('[cruise/search] Failed to load cruise lines')
  }
}

// ------------------------------------------------------------------
// Search
// ------------------------------------------------------------------
async function doSearch() {
  isLoading.value = true
  try {
    const params: Record<string, string | number> = {
      page: filters.page,
      page_size: filters.page_size,
      sort_by: filters.sort_by
    }
    if (filters.route_area) params.route_area = filters.route_area
    if (filters.departure_port) params.departure_port = filters.departure_port
    if (filters.date_from) params.date_from = filters.date_from
    if (filters.date_to) params.date_to = filters.date_to
    if (filters.duration_days) params.duration_days = filters.duration_days
    if (filters.cruise_line_id) params.cruise_line_id = filters.cruise_line_id

    const data = await $fetch<SailingSearchResponse>('/api/v1/cruise/search', { params })
    results.value = data
  } catch (err) {
    console.error('[cruise/search] Search failed', err)
    results.value = { items: [], total: 0, page: 1, page_size: 12 }
  } finally {
    isLoading.value = false
  }
}

function resetFilters() {
  filters.route_area = ''
  filters.departure_port = ''
  filters.date_from = ''
  filters.date_to = ''
  filters.duration_days = 0
  filters.cruise_line_id = 0
  filters.sort_by = 'price_asc'
  filters.page = 1
  doSearch()
}

// ------------------------------------------------------------------
// Pagination helpers
// ------------------------------------------------------------------
const totalPages = computed(() => Math.ceil(results.value.total / results.value.page_size))

function prevPage() {
  if (filters.page > 1) {
    filters.page--
    doSearch()
  }
}

function nextPage() {
  if (filters.page < totalPages.value) {
    filters.page++
    doSearch()
  }
}

// ------------------------------------------------------------------
// Navigation
// ------------------------------------------------------------------
const router = useRouter()

function goToDetail(item: SailingItem) {
  router.push(`/cruise/sailing-detail?id=${item.sailing_id}`)
}

function onSelectSailing(sailingId: number) {
  router.push(`/cruise/sailing-detail?id=${sailingId}`)
}

// ------------------------------------------------------------------
// Initialisation
// ------------------------------------------------------------------
onMounted(async () => {
  await Promise.all([fetchCruiseLines(), doSearch()])
})
</script>

<style scoped>
/* ----------------------------------------------------------------
   CSS Variables
   ---------------------------------------------------------------- */
.cruise-search-page {
  --color-primary: #0e7490;
  --color-primary-hover: #0891b2;
  --color-price: #dc2626;
  --color-text: #1e293b;
  --color-text-secondary: #64748b;
  --color-bg: #f8fafc;
  --color-bg-card: #ffffff;
  --color-border: #e2e8f0;
  --radius-sm: 6px;
  --radius-md: 10px;
  --radius-lg: 16px;
  --shadow-sm: 0 1px 3px rgba(0, 0, 0, 0.06);
  --shadow-md: 0 4px 12px rgba(0, 0, 0, 0.08);
  --max-width: 1280px;

  max-width: var(--max-width);
  margin: 0 auto;
  padding: 24px 16px 48px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',
    'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
  color: var(--color-text);
}

/* ----------------------------------------------------------------
   Header
   ---------------------------------------------------------------- */
.search-header {
  text-align: center;
  margin-bottom: 28px;
}

.search-header h1 {
  margin: 0;
  font-size: 32px;
  font-weight: 800;
  background: linear-gradient(135deg, var(--color-primary), #06b6d4);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.search-header p {
  margin: 6px 0 0;
  font-size: 15px;
  color: var(--color-text-secondary);
}

/* ----------------------------------------------------------------
   Filter Bar
   ---------------------------------------------------------------- */
.filter-bar {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: 20px;
  box-shadow: var(--shadow-sm);
  margin-bottom: 16px;
}

.filter-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.filter-group select,
.filter-group input[type='date'] {
  flex: 1 1 160px;
  min-width: 140px;
  height: 40px;
  padding: 0 12px;
  font-size: 14px;
  color: var(--color-text);
  background: var(--color-bg);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  outline: none;
  transition: border-color 0.2s;
}

.filter-group select:focus,
.filter-group input[type='date']:focus {
  border-color: var(--color-primary);
  box-shadow: 0 0 0 3px rgba(14, 116, 144, 0.12);
}

.filter-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 16px;
}

.btn-search,
.btn-reset {
  height: 40px;
  padding: 0 28px;
  font-size: 15px;
  font-weight: 600;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: background 0.2s, transform 0.1s;
  border: none;
}

.btn-search:active,
.btn-reset:active {
  transform: scale(0.97);
}

.btn-search {
  color: #fff;
  background: var(--color-primary);
}

.btn-search:hover {
  background: var(--color-primary-hover);
}

.btn-reset {
  color: var(--color-text-secondary);
  background: var(--color-bg);
  border: 1px solid var(--color-border);
}

.btn-reset:hover {
  background: var(--color-border);
}

/* ----------------------------------------------------------------
   Sort Bar
   ---------------------------------------------------------------- */
.sort-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
  padding: 12px 16px;
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
}

.sort-options {
  display: flex;
  gap: 4px;
}

.sort-options button {
  padding: 6px 14px;
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-secondary);
  background: transparent;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: all 0.2s;
}

.sort-options button:hover {
  color: var(--color-primary);
  background: rgba(14, 116, 144, 0.06);
}

.sort-options button.active {
  color: var(--color-primary);
  background: rgba(14, 116, 144, 0.1);
  border-color: var(--color-primary);
  font-weight: 600;
}

.view-toggle {
  display: flex;
  gap: 4px;
  background: var(--color-bg);
  border-radius: var(--radius-sm);
  padding: 3px;
}

.view-toggle button {
  padding: 5px 14px;
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-secondary);
  background: transparent;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s;
}

.view-toggle button.active {
  color: #fff;
  background: var(--color-primary);
}

/* ----------------------------------------------------------------
   Loading
   ---------------------------------------------------------------- */
.loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 60px 0;
  color: var(--color-text-secondary);
  font-size: 15px;
}

.spinner {
  width: 36px;
  height: 36px;
  border: 3px solid var(--color-border);
  border-top-color: var(--color-primary);
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* ----------------------------------------------------------------
   Empty State
   ---------------------------------------------------------------- */
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 80px 0;
  color: var(--color-text-secondary);
}

.empty svg {
  opacity: 0.35;
}

.empty p {
  margin: 0;
  font-size: 16px;
}

/* ----------------------------------------------------------------
   Calendar View
   ---------------------------------------------------------------- */
.calendar-view {
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  padding: 20px;
  min-height: 400px;
}

/* ----------------------------------------------------------------
   Sailing Grid
   ---------------------------------------------------------------- */
.sailing-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

/* ----------------------------------------------------------------
   Pagination
   ---------------------------------------------------------------- */
.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-top: 32px;
  padding: 16px 0;
}

.pagination button {
  padding: 8px 20px;
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text);
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  cursor: pointer;
  transition: all 0.2s;
}

.pagination button:hover:not(:disabled) {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.pagination button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.pagination span {
  font-size: 14px;
  color: var(--color-text-secondary);
}

/* ----------------------------------------------------------------
   Responsive
   ---------------------------------------------------------------- */
@media (max-width: 768px) {
  .cruise-search-page {
    padding: 16px 12px 40px;
  }

  .search-header h1 {
    font-size: 26px;
  }

  .filter-group {
    flex-direction: column;
  }

  .filter-group select,
  .filter-group input[type='date'] {
    flex: 1 1 auto;
    width: 100%;
  }

  .sort-bar {
    flex-direction: column;
    align-items: flex-start;
  }

  .sort-options {
    flex-wrap: wrap;
  }

  .sailing-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 480px) {
  .search-header h1 {
    font-size: 22px;
  }

  .filter-bar {
    padding: 14px;
  }

  .filter-actions {
    flex-direction: column;
  }

  .btn-search,
  .btn-reset {
    width: 100%;
  }

  .pagination {
    gap: 10px;
  }

  .pagination button {
    padding: 8px 14px;
    font-size: 13px;
  }
}
</style>
