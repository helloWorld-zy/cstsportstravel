<template>
  <div class="booking-page">
    <h1>邮轮预订</h1>

    <!-- Step Indicator -->
    <div class="steps">
      <div v-for="(step, i) in steps" :key="i" class="step" :class="{ active: currentStep === i, done: currentStep > i }">
        <span class="step-num">{{ i + 1 }}</span>
        <span class="step-label">{{ step }}</span>
      </div>
    </div>

    <!-- Step 1: Cabin Selection -->
    <div v-if="currentStep === 0" class="step-content">
      <h2>选择舱房类型</h2>
      <CabinComparison :categories="cabinCategories" @select="onCabinSelect" />
    </div>

    <!-- Step 2: Guest Information -->
    <div v-if="currentStep === 1" class="step-content">
      <h2>出游人信息</h2>
      <div v-for="(guest, i) in form.guests" :key="i" class="guest-form">
        <h3>{{ i === 0 ? '主要预订人' : `第${i+1}位出游人` }}</h3>
        <div class="form-grid">
          <div class="form-item">
            <label>中文姓名 *</label>
            <input v-model="guest.name_cn" placeholder="请输入中文姓名" />
          </div>
          <div class="form-item">
            <label>拼音 *</label>
            <input v-model="guest.name_pinyin" placeholder="护照拼音" />
          </div>
          <div class="form-item">
            <label>护照号码 *</label>
            <input v-model="guest.passport_number" placeholder="护照号码" />
          </div>
          <div class="form-item">
            <label>出生日期 *</label>
            <input type="date" v-model="guest.birth_date" />
          </div>
          <div class="form-item">
            <label>护照有效期 *</label>
            <input type="date" v-model="guest.passport_expiry" />
          </div>
          <div class="form-item">
            <label>国籍</label>
            <input v-model="guest.nationality" placeholder="国籍" />
          </div>
        </div>
      </div>

      <div class="emergency-contact">
        <h3>紧急联系人</h3>
        <p class="hint">紧急联系人不能是同行出游人</p>
        <div class="form-grid">
          <div class="form-item">
            <label>姓名 *</label>
            <input v-model="form.emergency_contact" placeholder="紧急联系人姓名" />
          </div>
          <div class="form-item">
            <label>电话 *</label>
            <input v-model="form.emergency_phone" placeholder="紧急联系人电话" />
          </div>
        </div>
      </div>
    </div>

    <!-- Step 3: Add-ons -->
    <div v-if="currentStep === 2" class="step-content">
      <h2>附加服务</h2>
      <div v-if="addons.length === 0" class="empty">暂无可用附加服务</div>
      <div v-else class="addon-list">
        <label v-for="addon in addons" :key="addon.id" class="addon-item">
          <input type="checkbox" :value="addon.id" v-model="form.addon_ids" />
          <div class="addon-info">
            <span class="addon-name">{{ addon.name_cn }}</span>
            <span class="addon-price">{{ formatCents(addon.price_cents) }}</span>
          </div>
        </label>
      </div>
    </div>

    <!-- Step 4: Confirm -->
    <div v-if="currentStep === 3" class="step-content">
      <h2>确认订单</h2>
      <div class="order-summary">
        <div class="summary-section">
          <h3>航次信息</h3>
          <p>{{ sailing?.route_name }} | {{ sailing?.departure_date }}出发</p>
        </div>
        <div class="summary-section">
          <h3>舱房类型</h3>
          <p>{{ selectedCabin?.sub_type_name_cn || selectedCabin?.name_cn }}</p>
        </div>
        <div class="summary-section">
          <h3>出游人</h3>
          <p v-for="(g, i) in form.guests" :key="i">{{ g.name_cn }} ({{ g.passport_number }})</p>
        </div>
        <PriceCalculator v-if="priceResult" :result="priceResult" :addons-total="addonsTotal" />
      </div>

      <label class="policy-agree">
        <input type="checkbox" v-model="form.agree_to_policy" />
        我已阅读并同意《退改政策》
      </label>
    </div>

    <!-- Navigation -->
    <div class="step-nav">
      <button v-if="currentStep > 0" class="btn-prev" @click="currentStep--">上一步</button>
      <button v-if="currentStep < 3" class="btn-next" @click="nextStep">下一步</button>
      <button v-if="currentStep === 3" class="btn-submit" :disabled="!form.agree_to_policy" @click="submitOrder">确认支付</button>
    </div>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()

const steps = ['选择舱房', '出游人信息', '附加服务', '确认订单']
const currentStep = ref(0)

const sailingId = computed(() => Number(route.query.sailing_id))
const guestCountFromQuery = computed(() => Number(route.query.guests) || 2)

const sailing = ref<any>(null)
const cabinCategories = ref<any[]>([])
const selectedCabin = ref<any>(null)
const addons = ref<any[]>([])
const priceResult = ref<any>(null)
const addonsTotal = ref(0)

const form = reactive({
  guests: [] as any[],
  addon_ids: [] as number[],
  emergency_contact: '',
  emergency_phone: '',
  agree_to_policy: false,
})

// Initialize guests
onMounted(() => {
  const count = guestCountFromQuery.value
  form.guests = Array.from({ length: count }, () => ({
    name_cn: '', name_pinyin: '', passport_number: '',
    birth_date: '', passport_expiry: '', nationality: '',
    is_primary_booker: false,
  }))
  if (form.guests.length > 0) form.guests[0].is_primary_booker = true
  fetchSailing()
  fetchCabinComparison()
  fetchAddons()
})

const fetchSailing = async () => {
  try { sailing.value = await $fetch(`/api/v1/cruise/sailings/${sailingId.value}`) } catch {}
}
const fetchCabinComparison = async () => {
  try {
    const data = await $fetch<any>(`/api/v1/cruise/sailings/${sailingId.value}/cabin-comparison`)
    cabinCategories.value = data?.categories || []
  } catch {}
}
const fetchAddons = async () => {
  try { addons.value = await $fetch<any[]>(`/api/v1/cruise/sailings/${sailingId.value}/addons`) || [] } catch {}
}

const onCabinSelect = async (st: any) => {
  selectedCabin.value = st
  await calculatePrice()
}

const calculatePrice = async () => {
  if (!selectedCabin.value) return
  try {
    const guests = form.guests.map((_, i) => ({ ordinal: i + 1 }))
    priceResult.value = await $fetch(`/api/v1/cruise/sailings/${sailingId.value}/calculate-price`, {
      method: 'POST',
      body: { cabin_category_id: selectedCabin.value.id || 1, guests }
    })
  } catch {}
}

const nextStep = async () => {
  if (currentStep.value === 0 && !selectedCabin.value) { alert('请先选择舱房类型'); return }
  if (currentStep.value === 1) {
    if (!form.guests[0].name_cn || !form.guests[0].passport_number) { alert('请填写主要预订人信息'); return }
    if (!form.emergency_contact) { alert('请填写紧急联系人'); return }
  }
  currentStep.value++
  if (currentStep.value === 2) {
    // Recalculate addons total
    addonsTotal.value = addons.value.filter(a => form.addon_ids.includes(a.id)).reduce((sum, a) => sum + a.price_cents, 0)
  }
}

const formatCents = (cents: number) => `¥${(cents / 100).toFixed(2)}`

const submitOrder = async () => {
  if (!form.agree_to_policy) { alert('请先同意退改政策'); return }
  try {
    const result = await $fetch<any>('/api/v1/cruise/orders', {
      method: 'POST',
      body: {
        sailing_id: sailingId.value,
        cabin_category_id: selectedCabin.value?.id || 1,
        guests: form.guests,
        addon_ids: form.addon_ids,
        emergency_contact: form.emergency_contact,
        emergency_phone: form.emergency_phone,
        agree_to_policy: form.agree_to_policy,
      }
    })
    alert(`订单创建成功！订单号: ${result.order_id}`)
    router.push(`/orders/${result.order_id}`)
  } catch (e: any) {
    alert(e?.data?.message || '订单创建失败')
  }
}
</script>

<style scoped>
.booking-page { max-width: 900px; margin: 0 auto; padding: 1rem; }
.booking-page h1 { font-size: 1.8rem; color: #1a1a2e; margin-bottom: 1.5rem; text-align: center; }
.steps { display: flex; justify-content: center; gap: 2rem; margin-bottom: 2rem; }
.step { display: flex; align-items: center; gap: 0.5rem; color: #ccc; }
.step.active { color: #4a6cf7; font-weight: 600; }
.step.done { color: #22c55e; }
.step-num { width: 28px; height: 28px; border-radius: 50%; border: 2px solid currentColor; display: flex; align-items: center; justify-content: center; font-size: 0.85rem; }
.step.active .step-num { background: #4a6cf7; color: #fff; border-color: #4a6cf7; }
.step.done .step-num { background: #22c55e; color: #fff; border-color: #22c55e; }
.step-content { margin-bottom: 2rem; }
.step-content h2 { font-size: 1.3rem; color: #1a1a2e; margin-bottom: 1.5rem; }
.guest-form { background: #f8f9ff; border-radius: 12px; padding: 1.5rem; margin-bottom: 1.5rem; }
.guest-form h3 { font-size: 1.1rem; color: #333; margin-bottom: 1rem; }
.form-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 1rem; }
.form-item label { display: block; font-size: 0.85rem; color: #666; margin-bottom: 0.25rem; }
.form-item input { width: 100%; padding: 0.6rem; border: 1px solid #ddd; border-radius: 6px; font-size: 0.95rem; }
.emergency-contact { margin-top: 1.5rem; }
.emergency-contact h3 { font-size: 1.1rem; color: #333; margin-bottom: 0.5rem; }
.hint { font-size: 0.85rem; color: #999; margin-bottom: 1rem; }
.addon-list { display: flex; flex-direction: column; gap: 0.75rem; }
.addon-item { display: flex; align-items: center; gap: 1rem; padding: 1rem; background: #f8f9ff; border-radius: 8px; cursor: pointer; }
.addon-info { display: flex; justify-content: space-between; flex: 1; }
.addon-price { color: #ff6b35; font-weight: 600; }
.policy-agree { display: flex; align-items: center; gap: 0.5rem; margin: 1.5rem 0; font-size: 0.95rem; }
.policy-agree a { color: #4a6cf7; text-decoration: underline; }
.step-nav { display: flex; justify-content: space-between; gap: 1rem; margin-top: 2rem; }
.btn-prev { padding: 0.75rem 2rem; border: 1px solid #ddd; border-radius: 8px; background: #fff; cursor: pointer; }
.btn-next, .btn-submit { padding: 0.75rem 2rem; border: none; border-radius: 8px; color: #fff; cursor: pointer; font-size: 1rem; }
.btn-next { background: #4a6cf7; }
.btn-submit { background: #ff6b35; }
.btn-submit:disabled { background: #ccc; cursor: not-allowed; }
.empty { text-align: center; color: #999; padding: 2rem; }
</style>
