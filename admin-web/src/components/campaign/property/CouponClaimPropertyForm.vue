<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="优惠券ID">
        <el-select v-model="form.coupon_ids" multiple placeholder="选择优惠券" @change="emitUpdate">
          <el-option v-for="c in couponOptions" :key="c.id" :label="c.coupon_name" :value="c.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="布局">
        <el-radio-group v-model="form.layout" @change="emitUpdate">
          <el-radio value="horizontal">横向</el-radio>
          <el-radio value="vertical">纵向</el-radio>
        </el-radio-group>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { reactive, watch, ref, onMounted } from 'vue'
import axios from 'axios'

const props = defineProps({
  component: { type: Object, required: true }
})
const emit = defineEmits(['update'])

const form = reactive({ ...props.component.props })
const couponOptions = ref([])

watch(() => props.component.props, (newProps) => {
  Object.assign(form, newProps)
}, { deep: true })

const emitUpdate = () => {
  emit('update', { ...form })
}

const loadCoupons = async () => {
  try {
    const { data } = await axios.get('/api/v1/marketing/coupons', { params: { page_size: 100 } })
    couponOptions.value = data.data?.items || []
  } catch (e) { /* ignore */ }
}

onMounted(loadCoupons)
</script>
