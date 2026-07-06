<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="标题">
        <el-input v-model="form.title" placeholder="倒计时标题" @change="emitUpdate" />
      </el-form-item>
      <el-form-item label="结束时间">
        <el-date-picker
          v-model="form.end_time"
          type="datetime"
          placeholder="选择结束时间"
          format="YYYY-MM-DD HH:mm"
          value-format="YYYY-MM-DDTHH:mm:ss+08:00"
          @change="emitUpdate"
        />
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
