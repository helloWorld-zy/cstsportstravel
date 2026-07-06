<template>
  <div class="property-form">
    <el-form label-width="80px" size="small">
      <el-form-item label="规则内容">
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="6"
          placeholder="输入活动规则内容，支持换行"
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
