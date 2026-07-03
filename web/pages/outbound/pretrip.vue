<template>
  <div class="pretrip-page">
    <div class="page-container">
      <!-- Page Header -->
      <div class="page-header">
        <h1 class="page-title">行前信息服务</h1>
        <p class="page-subtitle" v-if="destination">{{ destination }} · 出发日期 {{ departureDate }}</p>
      </div>

      <!-- Quick Nav -->
      <nav class="quick-nav">
        <a v-for="section in sections" :key="section.id" :href="'#' + section.id" class="nav-chip">
          {{ section.icon }} {{ section.label }}
        </a>
      </nav>

      <!-- Loading -->
      <div v-if="isLoading" class="loading-state">
        <div v-for="i in 4" :key="i" class="skeleton-card" />
      </div>

      <template v-else-if="pretrip">
        <!-- Entry Policy -->
        <section id="entry-policy" class="content-card">
          <h2 class="card-title">🛂 入境政策</h2>
          <div class="policy-grid">
            <div class="policy-item">
              <span class="policy-label">签证要求</span>
              <span class="policy-value">{{ pretrip.entry_policy?.visa_requirement || '--' }}</span>
            </div>
            <div class="policy-item">
              <span class="policy-label">护照有效期要求</span>
              <span class="policy-value">{{ pretrip.entry_policy?.passport_validity || '回程后6个月以上' }}</span>
            </div>
            <div class="policy-item" v-if="pretrip.entry_policy?.max_stay">
              <span class="policy-label">最长停留</span>
              <span class="policy-value">{{ pretrip.entry_policy.max_stay }}</span>
            </div>
            <div class="policy-item" v-if="pretrip.entry_policy?.notes">
              <span class="policy-label">特别说明</span>
              <span class="policy-value">{{ pretrip.entry_policy.notes }}</span>
            </div>
          </div>
        </section>

        <!-- Entry Materials -->
        <section id="materials" class="content-card">
          <h2 class="card-title">📋 入境材料清单</h2>
          <ul class="checklist">
            <li v-for="(item, idx) in pretrip.entry_materials" :key="idx" class="checklist-item">
              <span class="check-icon">☐</span>
              <span>{{ item }}</span>
            </li>
          </ul>
        </section>

        <!-- Cash Rules -->
        <section id="cash-rules" class="content-card">
          <h2 class="card-title">💰 现金携带规定</h2>
          <div class="info-block">
            <p v-if="pretrip.cash_rules?.max_amount" class="info-line">
              <strong>携带上限:</strong> {{ pretrip.cash_rules.max_amount }}
            </p>
            <p v-if="pretrip.cash_rules?.declaration_threshold" class="info-line">
              <strong>申报门槛:</strong> {{ pretrip.cash_rules.declaration_threshold }}
            </p>
            <p v-if="pretrip.cash_rules?.currency" class="info-line">
              <strong>当地货币:</strong> {{ pretrip.cash_rules.currency }}
            </p>
            <p v-if="pretrip.cash_rules?.tips" class="info-line">
              <strong>温馨提示:</strong> {{ pretrip.cash_rules.tips }}
            </p>
          </div>
        </section>

        <!-- Prohibited Items -->
        <section id="prohibited" class="content-card">
          <h2 class="card-title">🚫 违禁品清单</h2>
          <div class="warning-box">
            <ul class="prohibited-list">
              <li v-for="(item, idx) in pretrip.prohibited_items" :key="idx" class="prohibited-item">
                <span class="prohibit-icon">✕</span>
                {{ item }}
              </li>
            </ul>
          </div>
        </section>

        <!-- Entry Card Template -->
        <section id="entry-card" class="content-card">
          <h2 class="card-title">📝 入境卡中英文对照模板</h2>
          <div class="entry-card-template" v-if="pretrip.entry_card_template">
            <div class="card-row" v-for="(field, idx) in pretrip.entry_card_template" :key="idx">
              <span class="field-en">{{ field.en }}</span>
              <span class="field-cn">{{ field.cn }}</span>
              <span class="field-note" v-if="field.note">{{ field.note }}</span>
            </div>
          </div>
          <p class="hint-text" v-else>该目的地入境卡模板暂未提供</p>
        </section>

        <!-- Customs Guide -->
        <section id="customs" class="content-card">
          <h2 class="card-title">🧳 海关申报指引</h2>
          <div class="guide-content">
            <div v-for="(item, idx) in pretrip.customs_guide" :key="idx" class="guide-item">
              <h4 class="guide-title">{{ item.title }}</h4>
              <p class="guide-desc">{{ item.description }}</p>
            </div>
          </div>
        </section>

        <!-- Flight Tracking -->
        <section id="flight" class="content-card" v-if="pretrip.flight_info">
          <h2 class="card-title">✈️ 航班动态</h2>
          <div class="flight-card">
            <div class="flight-header">
              <span class="flight-airline">{{ pretrip.flight_info.airline }}</span>
              <span class="flight-no">{{ pretrip.flight_info.flight_no }}</span>
            </div>
            <div class="flight-route">
              <div class="flight-point">
                <span class="flight-code">{{ pretrip.flight_info.departure_code }}</span>
                <span class="flight-time">{{ pretrip.flight_info.departure_time }}</span>
              </div>
              <div class="flight-line">
                <span class="flight-duration">{{ pretrip.flight_info.duration }}</span>
              </div>
              <div class="flight-point">
                <span class="flight-code">{{ pretrip.flight_info.arrival_code }}</span>
                <span class="flight-time">{{ pretrip.flight_info.arrival_time }}</span>
              </div>
            </div>
            <div class="flight-status" :class="'status-' + pretrip.flight_info.status">
              {{ flightStatusLabel(pretrip.flight_info.status) }}
            </div>
          </div>
        </section>

        <!-- Weather -->
        <section id="weather" class="content-card" v-if="pretrip.weather">
          <h2 class="card-title">🌤 目的地天气预报</h2>
          <div class="weather-grid">
            <div class="weather-item" v-for="(day, idx) in pretrip.weather.forecast" :key="idx">
              <span class="weather-date">{{ day.date }}</span>
              <span class="weather-icon">{{ weatherIcon(day.condition) }}</span>
              <span class="weather-temp">{{ day.low }}° ~ {{ day.high }}°</span>
              <span class="weather-desc">{{ day.condition }}</span>
            </div>
          </div>
          <div class="timezone-info" v-if="pretrip.weather.timezone">
            <span>🕐 当地时差: {{ pretrip.weather.timezone }}</span>
          </div>
        </section>

        <!-- Checklist -->
        <section id="checklist" class="content-card">
          <h2 class="card-title">✅ 行前准备清单</h2>
          <div class="prep-checklist">
            <label v-for="(item, idx) in pretrip.preparation_checklist" :key="idx" class="prep-item" :class="{ checked: checkedItems.includes(idx) }">
              <input type="checkbox" :checked="checkedItems.includes(idx)" @change="toggleCheck(idx)" class="prep-checkbox" />
              <span class="prep-text">{{ item }}</span>
            </label>
          </div>
          <div class="checklist-progress">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: checklistProgress + '%' }" />
            </div>
            <span class="progress-text">{{ checkedItems.length }}/{{ pretrip.preparation_checklist?.length || 0 }} 已准备</span>
          </div>
        </section>

        <!-- Emergency Contacts -->
        <section id="emergency" class="content-card emergency-card">
          <h2 class="card-title">🆘 紧急联系信息</h2>
          <div class="emergency-grid">
            <div class="emergency-item" v-if="pretrip.emergency_contacts?.embassy">
              <span class="emergency-label">中国驻当地大使馆</span>
              <a :href="'tel:' + pretrip.emergency_contacts.embassy.phone" class="emergency-value">
                {{ pretrip.emergency_contacts.embassy.phone }}
              </a>
              <span class="emergency-address" v-if="pretrip.emergency_contacts.embassy.address">
                {{ pretrip.emergency_contacts.embassy.address }}
              </span>
            </div>
            <div class="emergency-item">
              <span class="emergency-label">外交部全球领事保护</span>
              <a href="tel:+861012308" class="emergency-value">+86-10-12308</a>
            </div>
            <div class="emergency-item">
              <span class="emergency-label">当地报警电话</span>
              <span class="emergency-value">{{ pretrip.emergency_contacts?.police || '--' }}</span>
            </div>
            <div class="emergency-item">
              <span class="emergency-label">当地急救电话</span>
              <span class="emergency-value">{{ pretrip.emergency_contacts?.ambulance || '--' }}</span>
            </div>
            <div class="emergency-item">
              <span class="emergency-label">平台客服热线</span>
              <a href="tel:4008889999" class="emergency-value">400-888-9999</a>
            </div>
          </div>
        </section>
      </template>

      <!-- Empty State -->
      <div v-else class="empty-state">
        <p>暂无该目的地的行前信息</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const isLoading = ref(true)
const pretrip = ref<any>(null)
const destination = ref('')
const departureDate = ref('')
const checkedItems = ref<number[]>([])

const sections = [
  { id: 'entry-policy', label: '入境政策', icon: '🛂' },
  { id: 'materials', label: '材料清单', icon: '📋' },
  { id: 'cash-rules', label: '现金规定', icon: '💰' },
  { id: 'prohibited', label: '违禁品', icon: '🚫' },
  { id: 'entry-card', label: '入境卡', icon: '📝' },
  { id: 'customs', label: '海关指引', icon: '🧳' },
  { id: 'flight', label: '航班动态', icon: '✈️' },
  { id: 'weather', label: '天气预报', icon: '🌤' },
  { id: 'checklist', label: '行前清单', icon: '✅' },
  { id: 'emergency', label: '紧急联系', icon: '🆘' },
]

const checklistProgress = computed(() => {
  const total = pretrip.value?.preparation_checklist?.length || 0
  if (!total) return 0
  return Math.round((checkedItems.value.length / total) * 100)
})

function toggleCheck(idx: number) {
  const pos = checkedItems.value.indexOf(idx)
  if (pos >= 0) checkedItems.value.splice(pos, 1)
  else checkedItems.value.push(idx)
}

function flightStatusLabel(status: string): string {
  const map: Record<string, string> = {
    on_time: '准点', delayed: '延误', cancelled: '取消', landed: '已到达',
  }
  return map[status] || status || '查询中'
}

function weatherIcon(condition: string): string {
  if (!condition) return '🌤'
  if (condition.includes('晴')) return '☀️'
  if (condition.includes('云') || condition.includes('阴')) return '⛅'
  if (condition.includes('雨')) return '🌧'
  if (condition.includes('雪')) return '❄️'
  if (condition.includes('雷')) return '⛈'
  if (condition.includes('雾') || condition.includes('霾')) return '🌫'
  return '🌤'
}

onMounted(async () => {
  const country = route.query.country as string
  const date = route.query.departureDate as string
  if (country) destination.value = country
  if (date) departureDate.value = date

  if (country) {
    try {
      const { $fetch } = await import('#app')
      pretrip.value = await $fetch(`/api/v2/products/outbound/pretrip`, {
        params: { country, departure_date: date },
      })
    } catch (err) {
      console.error('Failed to load pretrip info:', err)
    }
  }
  isLoading.value = false
})

useHead({ title: computed(() => `行前服务 - ${destination.value || '出境游'}`) })
</script>

<style scoped>
.pretrip-page {
  background: #f8fafc;
  min-height: 100vh;
  padding-top: 24px;
}

.page-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
}

.page-header {
  margin-bottom: 32px;
}

.page-title {
  font-size: 36px;
  font-weight: 700;
  color: #0f172a;
  margin: 0 0 8px;
}

.page-subtitle {
  font-size: 16px;
  color: #64748b;
  margin: 0;
}

/* Quick Nav */
.quick-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 32px;
  position: sticky;
  top: 0;
  background: rgba(248, 250, 252, 0.95);
  backdrop-filter: blur(8px);
  padding: 12px 0;
  z-index: 10;
}

.nav-chip {
  padding: 8px 16px;
  background: #fff;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  font-size: 14px;
  color: #475569;
  text-decoration: none;
  transition: all 0.2s;
  white-space: nowrap;
}

.nav-chip:hover {
  background: #eff6ff;
  border-color: #2563eb;
  color: #2563eb;
}

/* Content Card */
.content-card {
  background: #fff;
  border-radius: 16px;
  padding: 32px;
  margin-bottom: 24px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.card-title {
  font-size: 22px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 24px;
}

/* Policy Grid */
.policy-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.policy-item {
  background: #f8fafc;
  border-radius: 12px;
  padding: 16px;
}

.policy-label {
  display: block;
  font-size: 13px;
  color: #94a3b8;
  margin-bottom: 4px;
}

.policy-value {
  font-size: 15px;
  color: #1e293b;
  font-weight: 500;
}

/* Checklist */
.checklist {
  list-style: none;
  padding: 0;
  margin: 0;
}

.checklist-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid #f1f5f9;
  font-size: 15px;
  color: #334155;
}

.checklist-item:last-child { border-bottom: none; }
.check-icon { color: #94a3b8; font-size: 18px; }

/* Warning Box */
.warning-box {
  background: #fff2f0;
  border: 1px solid #ffccc7;
  border-radius: 12px;
  padding: 20px;
}

.prohibited-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.prohibited-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  font-size: 15px;
  color: #874d00;
}

.prohibit-icon {
  color: #ff4d4f;
  font-weight: 700;
  font-size: 14px;
}

/* Entry Card Template */
.entry-card-template {
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  overflow: hidden;
}

.card-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 16px;
  padding: 12px 16px;
  border-bottom: 1px solid #f1f5f9;
  font-size: 14px;
}

.card-row:last-child { border-bottom: none; }
.card-row:nth-child(odd) { background: #f8fafc; }

.field-en { color: #475569; font-weight: 500; }
.field-cn { color: #0f172a; }
.field-note { color: #94a3b8; font-size: 12px; }

/* Guide */
.guide-item {
  padding: 16px 0;
  border-bottom: 1px solid #f1f5f9;
}

.guide-item:last-child { border-bottom: none; }

.guide-title {
  font-size: 16px;
  font-weight: 600;
  color: #1e293b;
  margin: 0 0 8px;
}

.guide-desc {
  font-size: 14px;
  color: #64748b;
  margin: 0;
  line-height: 1.6;
}

/* Flight Card */
.flight-card {
  background: linear-gradient(135deg, #1e3a5f, #0f172a);
  border-radius: 16px;
  padding: 32px;
  color: #fff;
}

.flight-header {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  font-size: 18px;
  font-weight: 600;
}

.flight-route {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.flight-point { text-align: center; }
.flight-code { display: block; font-size: 32px; font-weight: 700; }
.flight-time { display: block; font-size: 14px; opacity: 0.8; margin-top: 4px; }

.flight-line {
  flex: 1;
  text-align: center;
  position: relative;
}

.flight-line::before {
  content: '';
  position: absolute;
  top: 50%;
  left: 20px;
  right: 20px;
  height: 1px;
  background: rgba(255, 255, 255, 0.3);
}

.flight-duration {
  position: relative;
  background: #1e3a5f;
  padding: 0 12px;
  font-size: 13px;
  opacity: 0.8;
}

.flight-status {
  text-align: center;
  padding: 8px 20px;
  border-radius: 20px;
  font-size: 14px;
  font-weight: 500;
  display: inline-block;
}

.status-on_time { background: rgba(82, 196, 26, 0.2); color: #52c41a; }
.status-delayed { background: rgba(250, 173, 20, 0.2); color: #faad14; }
.status-cancelled { background: rgba(255, 77, 79, 0.2); color: #ff4d4f; }

/* Weather */
.weather-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.weather-item {
  text-align: center;
  padding: 16px;
  background: #f8fafc;
  border-radius: 12px;
}

.weather-date { display: block; font-size: 13px; color: #94a3b8; }
.weather-icon { display: block; font-size: 32px; margin: 8px 0; }
.weather-temp { display: block; font-size: 15px; color: #1e293b; font-weight: 600; }
.weather-desc { display: block; font-size: 12px; color: #94a3b8; }

.timezone-info {
  text-align: center;
  font-size: 14px;
  color: #64748b;
}

/* Prep Checklist */
.prep-checklist {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.prep-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.2s;
}

.prep-item:hover { background: #f8fafc; }
.prep-item.checked .prep-text { text-decoration: line-through; color: #94a3b8; }
.prep-checkbox { width: 18px; height: 18px; accent-color: #2563eb; }
.prep-text { font-size: 15px; color: #334155; }

.checklist-progress {
  margin-top: 16px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background: #e2e8f0;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #52c41a, #2563eb);
  border-radius: 4px;
  transition: width 0.3s;
}

.progress-text {
  font-size: 13px;
  color: #94a3b8;
  white-space: nowrap;
}

/* Emergency */
.emergency-card {
  border: 2px solid #ff4d4f;
}

.emergency-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.emergency-item {
  background: #fff2f0;
  border-radius: 12px;
  padding: 16px;
}

.emergency-label {
  display: block;
  font-size: 13px;
  color: #874d00;
  margin-bottom: 4px;
}

.emergency-value {
  font-size: 18px;
  font-weight: 700;
  color: #cf1322;
  text-decoration: none;
}

.emergency-address {
  display: block;
  font-size: 12px;
  color: #999;
  margin-top: 4px;
}

/* Skeleton */
.loading-state { display: flex; flex-direction: column; gap: 24px; }

.skeleton-card {
  height: 200px;
  background: linear-gradient(90deg, #f0f0f0 25%, #e0e0e0 50%, #f0f0f0 75%);
  background-size: 200% 100%;
  border-radius: 16px;
  animation: shimmer 1.5s infinite;
}

@keyframes shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

.empty-state {
  text-align: center;
  padding: 80px 0;
  color: #94a3b8;
  font-size: 16px;
}

.hint-text {
  text-align: center;
  color: #94a3b8;
  font-size: 14px;
}

.info-block { line-height: 1.8; }
.info-line { margin: 0 0 8px; font-size: 15px; color: #334155; }
.info-line strong { color: #0f172a; }
</style>
