<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="数据源">
        <el-radio-group v-model="form.source" @change="emitUpdate">
          <el-radio value="manual">手动选择</el-radio>
          <el-radio value="smart">智能推荐</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="form.source === 'manual'" label="产品ID">
        <el-input v-model="productIdsStr" placeholder="逗号分隔的产品ID" @change="onProductIdsChange" />
      </el-form-item>
      <el-form-item label="列数">
        <el-input-number v-model="form.columns" :min="1" :max="4" @change="emitUpdate" />
      </el-form-item>
      <el-form-item label="显示价格">
        <el-switch v-model="form.show_price" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { reactive, watch, ref, computed } from 'vue'

const props = defineProps({
  component: { type: Object, required: true }
})
const emit = defineEmits(['update'])

const form = reactive({ ...props.component.props })
const productIdsStr = ref((props.component.props.product_ids || []).join(', '))

watch(() => props.component.props, (newProps) => {
  Object.assign(form, newProps)
  productIdsStr.value = (newProps.product_ids || []).join(', ')
}, { deep: true })

const onProductIdsChange = () => {
  form.product_ids = productIdsStr.value.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n))
  emitUpdate()
}

const emitUpdate = () => {
  emit('update', { ...form })
}
</script>
