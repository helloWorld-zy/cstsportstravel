<template>
  <div class="sailing-calendar">
    <div class="calendar-header">
      <button @click="prevMonth">‹</button>
      <h3>{{ currentYear }}年{{ currentMonth + 1 }}月</h3>
      <button @click="nextMonth">›</button>
    </div>
    <div class="calendar-weekdays">
      <span v-for="d in weekdays" :key="d">{{ d }}</span>
    </div>
    <div class="calendar-grid">
      <div v-for="(cell, i) in calendarCells" :key="i" class="calendar-cell" :class="cellClasses(cell)" @click="cell.sailingId && $emit('selectSailing', cell.sailingId)">
        <span class="cell-date">{{ cell.day }}</span>
        <span v-if="cell.priceDisplay" class="cell-price">{{ cell.priceDisplay }}</span>
        <span v-if="cell.stockStatus === 'sold_out'" class="cell-status">售罄</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface CalendarEntry {
  date: string
  min_price_cents: number
  min_price_display: string
  stock_status: string
  sailing_id: number
}

const props = defineProps<{ shipId?: number }>()
defineEmits<{ selectSailing: [id: number] }>()

const weekdays = ['日', '一', '二', '三', '四', '五', '六']
const now = new Date()
const currentYear = ref(now.getFullYear())
const currentMonth = ref(now.getMonth())
const entries = ref<CalendarEntry[]>([])

const prevMonth = () => {
  if (currentMonth.value === 0) { currentMonth.value = 11; currentYear.value-- }
  else currentMonth.value--
}
const nextMonth = () => {
  if (currentMonth.value === 11) { currentMonth.value = 0; currentYear.value++ }
  else currentMonth.value++
}

const fetchCalendar = async () => {
  if (!props.shipId) return
  try {
    const data = await $fetch<CalendarEntry[]>(`/api/v1/cruise/calendar`, {
      params: { cruise_ship_id: props.shipId }
    })
    entries.value = data || []
  } catch (e) { console.error('fetch calendar error', e) }
}

watch([currentYear, currentMonth, () => props.shipId], fetchCalendar, { immediate: true })

interface CalendarCell {
  day: number | string
  date?: string
  priceDisplay?: string
  stockStatus?: string
  sailingId?: number
  isCurrentMonth: boolean
  isLowPrice: boolean
}

const calendarCells = computed<CalendarCell[]>(() => {
  const firstDay = new Date(currentYear.value, currentMonth.value, 1).getDay()
  const daysInMonth = new Date(currentYear.value, currentMonth.value + 1, 0).getDate()
  const cells: CalendarCell[] = []

  // Pad before
  for (let i = 0; i < firstDay; i++) cells.push({ day: '', isCurrentMonth: false, isLowPrice: false })

  const entryMap = new Map(entries.value.map(e => [e.date, e]))
  const prices = entries.value.map(e => e.min_price_cents).filter(p => p > 0)
  const minPrice = prices.length ? Math.min(...prices) : 0

  for (let d = 1; d <= daysInMonth; d++) {
    const dateStr = `${currentYear.value}-${String(currentMonth.value + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`
    const entry = entryMap.get(dateStr)
    cells.push({
      day: d,
      date: dateStr,
      priceDisplay: entry?.min_price_display,
      stockStatus: entry?.stock_status,
      sailingId: entry?.sailing_id,
      isCurrentMonth: true,
      isLowPrice: entry ? entry.min_price_cents === minPrice : false,
    })
  }
  return cells
})

const cellClasses = (cell: CalendarCell) => ({
  'other-month': !cell.isCurrentMonth,
  'sold-out': cell.stockStatus === 'sold_out',
  'tight': cell.stockStatus === 'tight',
  'low-price': cell.isLowPrice,
  'has-sailing': !!cell.sailingId,
})
</script>

<style scoped>
.sailing-calendar { background: #fff; border-radius: 12px; padding: 1.5rem; box-shadow: 0 2px 12px rgba(0,0,0,0.06); }
.calendar-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 1rem; }
.calendar-header button { background: none; border: 1px solid #ddd; border-radius: 6px; padding: 0.25rem 0.75rem; cursor: pointer; font-size: 1.2rem; }
.calendar-weekdays { display: grid; grid-template-columns: repeat(7, 1fr); text-align: center; font-size: 0.85rem; color: #999; margin-bottom: 0.5rem; }
.calendar-grid { display: grid; grid-template-columns: repeat(7, 1fr); gap: 4px; }
.calendar-cell { text-align: center; padding: 0.5rem 0.25rem; border-radius: 8px; min-height: 60px; cursor: default; transition: background 0.2s; }
.calendar-cell.has-sailing { cursor: pointer; background: #f0f5ff; }
.calendar-cell.has-sailing:hover { background: #e0ebff; }
.calendar-cell.other-month { opacity: 0.3; }
.calendar-cell.sold-out { background: #f5f5f5; color: #ccc; }
.calendar-cell.tight .cell-price { color: #ff6b35; font-weight: 600; }
.calendar-cell.low-price .cell-price { color: #22c55e; font-weight: 700; }
.cell-date { display: block; font-size: 0.85rem; color: #333; }
.cell-price { display: block; font-size: 0.75rem; color: #4a6cf7; margin-top: 2px; }
.cell-status { display: block; font-size: 0.7rem; color: #ccc; }
</style>
