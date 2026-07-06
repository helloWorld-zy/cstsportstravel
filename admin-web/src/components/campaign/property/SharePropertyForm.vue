<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="分享标题">
        <el-input v-model="form.title" placeholder="分享标题" @change="emitUpdate" />
      </el-form-item>
      <el-form-item label="分享图片">
        <el-input v-model="form.image_url" placeholder="分享图片URL" @change="emitUpdate" />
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
