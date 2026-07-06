<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="图片URL">
        <el-input v-model="form.image_url" placeholder="图片地址" @change="emitUpdate" />
      </el-form-item>
      <el-form-item label="标题">
        <el-input v-model="form.title" placeholder="Banner标题" @change="emitUpdate" />
      </el-form-item>
      <el-form-item label="副标题">
        <el-input v-model="form.subtitle" placeholder="Banner副标题" @change="emitUpdate" />
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { reactive, watch } from 'vue'

const props = defineProps({
  component: { type: Object, required: true }
})
const emit = defineEmits(['update'])

const form = reactive({ ...props.component.props })

watch(() => props.component.props, (newProps) => {
  Object.assign(form, newProps)
}, { deep: true })

const emitUpdate = () => {
  emit('update', { ...form })
}
</script>
