<template>
  <div class="campaign-editor" :class="{ 'mobile-preview': previewMode === 'mobile' }">
    <!-- Toolbar -->
    <div class="editor-toolbar">
      <div class="toolbar-left">
        <el-button @click="goBack" text>
          <el-icon><ArrowLeft /></el-icon> 返回
        </el-button>
        <el-divider direction="vertical" />
        <el-input v-model="pageName" placeholder="页面名称" style="width: 200px;" />
      </div>
      <div class="toolbar-center">
        <el-radio-group v-model="previewMode" size="small">
          <el-radio-button value="pc">
            <el-icon><Monitor /></el-icon> PC
          </el-radio-button>
          <el-radio-button value="mobile">
            <el-icon><Iphone /></el-icon> 移动端
          </el-radio-button>
        </el-radio-group>
      </div>
      <div class="toolbar-right">
        <el-button @click="previewPage" :loading="previewing">
          <el-icon><View /></el-icon> 预览
        </el-button>
        <el-button type="primary" @click="savePage" :loading="saving">
          <el-icon><Check /></el-icon> 保存
        </el-button>
        <el-button type="success" @click="publishPage" :loading="publishing">
          <el-icon><Promotion /></el-icon> 发布
        </el-button>
      </div>
    </div>

    <div class="editor-main">
      <!-- Left Panel: Component List -->
      <div class="component-panel">
        <div class="panel-title">组件库</div>
        <div class="component-list">
          <div
            v-for="comp in componentLibrary"
            :key="comp.type"
            class="component-item"
            draggable="true"
            @dragstart="onDragStart($event, comp)"
          >
            <el-icon :size="24"><component :is="comp.icon" /></el-icon>
            <span>{{ comp.label }}</span>
          </div>
        </div>
      </div>

      <!-- Center: Canvas -->
      <div class="canvas-area">
        <div class="canvas-container" :class="previewMode">
          <div
            class="canvas-drop-zone"
            @dragover.prevent
            @drop="onDrop($event)"
          >
            <div v-if="components.length === 0" class="empty-canvas">
              <el-icon :size="48"><Plus /></el-icon>
              <p>拖拽组件到此处</p>
            </div>
            <div
              v-for="(comp, index) in components"
              :key="comp._key"
              class="canvas-component"
              :class="{ selected: selectedIndex === index }"
              @click="selectComponent(index)"
              draggable="true"
              @dragstart="onCanvasDragStart($event, index)"
              @dragover.prevent
              @drop.stop="onCanvasDrop($event, index)"
            >
              <div class="component-header">
                <span class="component-type-label">{{ componentLabel(comp.type) }}</span>
                <div class="component-actions">
                  <el-button size="small" text @click.stop="moveComponent(index, -1)" :disabled="index === 0">
                    <el-icon><Top /></el-icon>
                  </el-button>
                  <el-button size="small" text @click.stop="moveComponent(index, 1)" :disabled="index === components.length - 1">
                    <el-icon><Bottom /></el-icon>
                  </el-button>
                  <el-button size="small" text type="danger" @click.stop="removeComponent(index)">
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </div>
              </div>
              <div class="component-preview">
                <component :is="getPreviewComponent(comp.type)" v-bind="comp.props" />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Panel: Properties -->
      <div class="property-panel">
        <div class="panel-title">属性配置</div>
        <div v-if="selectedIndex >= 0 && selectedIndex < components.length" class="property-form">
          <component
            :is="getPropertyFormComponent(components[selectedIndex].type)"
            :component="components[selectedIndex]"
            @update="onPropertyUpdate"
          />
        </div>
        <div v-else class="no-selection">
          <el-icon :size="32"><Setting /></el-icon>
          <p>选择组件以编辑属性</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  ArrowLeft, Monitor, Iphone, View, Check, Promotion, Plus,
  Top, Bottom, Delete, Setting, Picture, Ticket, Goods, Timer, Document, Share
} from '@element-plus/icons-vue'
import axios from 'axios'

import BannerPreview from '@/components/campaign/preview/BannerPreview.vue'
import CouponClaimPreview from '@/components/campaign/preview/CouponClaimPreview.vue'
import ProductListPreview from '@/components/campaign/preview/ProductListPreview.vue'
import CountdownPreview from '@/components/campaign/preview/CountdownPreview.vue'
import RulesPreview from '@/components/campaign/preview/RulesPreview.vue'
import SharePreview from '@/components/campaign/preview/SharePreview.vue'

import BannerPropertyForm from '@/components/campaign/property/BannerPropertyForm.vue'
import CouponClaimPropertyForm from '@/components/campaign/property/CouponClaimPropertyForm.vue'
import ProductListPropertyForm from '@/components/campaign/property/ProductListPropertyForm.vue'
import CountdownPropertyForm from '@/components/campaign/property/CountdownPropertyForm.vue'
import RulesPropertyForm from '@/components/campaign/property/RulesPropertyForm.vue'
import SharePropertyForm from '@/components/campaign/property/SharePropertyForm.vue'

const route = useRoute()
const router = useRouter()

const pageId = computed(() => route.params.id)
const isNew = computed(() => !pageId.value || pageId.value === 'new')

const pageName = ref('')
const previewMode = ref('pc')
const components = ref([])
const selectedIndex = ref(-1)
const saving = ref(false)
const publishing = ref(false)
const previewing = ref(false)

let keyCounter = 0
const genKey = () => `comp_${++keyCounter}`

const componentLibrary = [
  { type: 'banner', label: '顶部Banner', icon: Picture, defaultProps: { image_url: '', title: '', subtitle: '' } },
  { type: 'coupon_claim', label: '优惠券领取', icon: Ticket, defaultProps: { coupon_ids: [], layout: 'horizontal' } },
  { type: 'product_list', label: '产品列表', icon: Goods, defaultProps: { source: 'manual', product_ids: [], columns: 2, show_price: true } },
  { type: 'countdown', label: '倒计时', icon: Timer, defaultProps: { end_time: '', title: '' } },
  { type: 'rules', label: '规则说明', icon: Document, defaultProps: { content: '' } },
  { type: 'share', label: '分享配置', icon: Share, defaultProps: { title: '', image_url: '' } }
]

const componentLabel = (type) => componentLibrary.find(c => c.type === type)?.label || type

const getPreviewComponent = (type) => {
  const map = {
    banner: BannerPreview,
    coupon_claim: CouponClaimPreview,
    product_list: ProductListPreview,
    countdown: CountdownPreview,
    rules: RulesPreview,
    share: SharePreview
  }
  return map[type] || null
}

const getPropertyFormComponent = (type) => {
  const map = {
    banner: BannerPropertyForm,
    coupon_claim: CouponClaimPropertyForm,
    product_list: ProductListPropertyForm,
    countdown: CountdownPropertyForm,
    rules: RulesPropertyForm,
    share: SharePropertyForm
  }
  return map[type] || null
}

// Drag from component library to canvas
const onDragStart = (event, comp) => {
  event.dataTransfer.setData('new-component', JSON.stringify(comp))
}

const onDrop = (event) => {
  const data = event.dataTransfer.getData('new-component')
  if (data) {
    const comp = JSON.parse(data)
    components.value.push({
      _key: genKey(),
      type: comp.type,
      order: components.value.length + 1,
      props: { ...comp.defaultProps }
    })
    selectedIndex.value = components.value.length - 1
    updateOrder()
  }
}

// Drag within canvas to reorder
let dragIndex = -1
const onCanvasDragStart = (event, index) => {
  dragIndex = index
  event.dataTransfer.setData('canvas-reorder', 'true')
}

const onCanvasDrop = (event, targetIndex) => {
  if (event.dataTransfer.getData('canvas-reorder')) {
    if (dragIndex >= 0 && dragIndex !== targetIndex) {
      const item = components.value.splice(dragIndex, 1)[0]
      components.value.splice(targetIndex, 0, item)
      selectedIndex.value = targetIndex
      updateOrder()
    }
    dragIndex = -1
  } else {
    onDrop(event)
  }
}

const moveComponent = (index, direction) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= components.value.length) return
  const temp = components.value[index]
  components.value[index] = components.value[newIndex]
  components.value[newIndex] = temp
  selectedIndex.value = newIndex
  updateOrder()
}

const removeComponent = (index) => {
  components.value.splice(index, 1)
  if (selectedIndex.value >= components.value.length) {
    selectedIndex.value = components.value.length - 1
  }
  updateOrder()
}

const selectComponent = (index) => {
  selectedIndex.value = index
}

const onPropertyUpdate = (updatedProps) => {
  if (selectedIndex.value >= 0) {
    components.value[selectedIndex.value].props = { ...updatedProps }
  }
}

const updateOrder = () => {
  components.value.forEach((c, i) => { c.order = i + 1 })
}

const loadPage = async () => {
  if (isNew.value) return
  try {
    const { data } = await axios.get(`/api/v1/marketing/campaign-pages/${pageId.value}`)
    const page = data.data
    pageName.value = page.name
    components.value = (page.components || []).map((c, i) => ({ ...c, _key: genKey() }))
  } catch (e) {
    ElMessage.error('加载页面失败')
    router.back()
  }
}

const savePage = async () => {
  if (!pageName.value) {
    ElMessage.warning('请输入页面名称')
    return
  }
  saving.value = true
  try {
    const payload = {
      name: pageName.value,
      components: components.value.map(({ _key, ...c }) => c)
    }
    if (isNew.value) {
      await axios.post('/api/v1/marketing/campaign-pages', payload)
      ElMessage.success('页面创建成功')
    } else {
      await axios.put(`/api/v1/marketing/campaign-pages/${pageId.value}`, payload)
      ElMessage.success('页面保存成功')
    }
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const publishPage = async () => {
  if (isNew.value) {
    ElMessage.warning('请先保存页面')
    return
  }
  try {
    await ElMessageBox.confirm('确定发布此专题页？', '发布确认')
    publishing.value = true
    const { data } = await axios.post(`/api/v1/marketing/campaign-pages/${pageId.value}/publish`)
    ElMessage.success('发布成功')
    if (data.data?.h5_url) {
      ElMessage.info(`H5链接: ${data.data.h5_url}`)
    }
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(e.response?.data?.message || '发布失败')
    }
  } finally {
    publishing.value = false
  }
}

const previewPage = async () => {
  if (isNew.value) {
    ElMessage.warning('请先保存页面')
    return
  }
  previewing.value = true
  try {
    const { data } = await axios.get(`/api/v1/marketing/campaign-pages/${pageId.value}/preview`)
    // Open preview in new window
    const previewWindow = window.open('', '_blank')
    previewWindow.document.write(`<html><head><title>预览 - ${data.data.name}</title></head><body>`)
    previewWindow.document.write('<div id="preview-root"></div>')
    previewWindow.document.write('</body></html>')
    previewWindow.document.close()
  } catch (e) {
    ElMessage.error('预览失败')
  } finally {
    previewing.value = false
  }
}

const goBack = () => {
  router.push('/marketing/campaign-pages')
}

onMounted(loadPage)
</script>

<style scoped>
.campaign-editor {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: #f0f2f5;
}

.editor-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  background: #fff;
  border-bottom: 1px solid #e8e8e8;
  z-index: 10;
}

.toolbar-left, .toolbar-center, .toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.editor-main {
  display: flex;
  flex: 1;
  overflow: hidden;
}

.component-panel {
  width: 200px;
  background: #fff;
  border-right: 1px solid #e8e8e8;
  padding: 16px;
  overflow-y: auto;
}

.panel-title {
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.component-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.component-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 12px;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: grab;
  transition: all 0.2s;
}

.component-item:hover {
  border-color: #409eff;
  background: #ecf5ff;
}

.canvas-area {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  display: flex;
  justify-content: center;
}

.canvas-container {
  width: 100%;
  max-width: 800px;
  min-height: 600px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.canvas-container.mobile {
  max-width: 375px;
}

.canvas-drop-zone {
  min-height: 600px;
  padding: 16px;
}

.empty-canvas {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 400px;
  color: #999;
}

.canvas-component {
  margin-bottom: 12px;
  border: 2px solid transparent;
  border-radius: 6px;
  transition: all 0.2s;
  cursor: pointer;
}

.canvas-component:hover {
  border-color: #c6e2ff;
}

.canvas-component.selected {
  border-color: #409eff;
}

.component-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 10px;
  background: #f5f7fa;
  border-radius: 4px 4px 0 0;
}

.component-type-label {
  font-size: 12px;
  color: #666;
}

.component-actions {
  display: flex;
  gap: 4px;
}

.component-preview {
  padding: 12px;
  min-height: 60px;
}

.property-panel {
  width: 300px;
  background: #fff;
  border-left: 1px solid #e8e8e8;
  padding: 16px;
  overflow-y: auto;
}

.no-selection {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #999;
}

.property-form {
  padding: 0;
}
</style>
