<template>
  <div class="ship-profile-editor">
    <el-page-header @back="$router.back()">
      <template #content>
        <span>船舶Profile编辑器 — {{ shipInfo?.name_cn || '加载中...' }}</span>
      </template>
    </el-page-header>

    <div class="editor-sections">
      <!-- Hero Media Section -->
      <el-card class="section-card" shadow="hover">
        <template #header>
          <div class="section-header">
            <span>📷 首页媒体区 (Hero Media)</span>
            <el-button type="primary" size="small" :loading="saving.hero" @click="saveSection('hero')">保存</el-button>
          </div>
        </template>
        <el-form label-width="80px">
          <el-form-item label="图片URL">
            <div v-for="(url, i) in heroForm.images" :key="i" class="media-url-row">
              <el-input v-model="heroForm.images[i]" placeholder="https://cdn.example.com/hero1.jpg" />
              <el-button type="danger" :icon="Delete" circle size="small" @click="heroForm.images.splice(i, 1)" />
            </div>
            <el-button size="small" @click="heroForm.images.push('')">+ 添加图片</el-button>
          </el-form-item>
          <el-form-item label="视频URL">
            <el-input v-model="heroForm.video_url" placeholder="https://cdn.example.com/promo.mp4" />
          </el-form-item>
        </el-form>
      </el-card>

      <!-- Promo Headline Section -->
      <el-card class="section-card" shadow="hover">
        <template #header>
          <div class="section-header">
            <span>💬 宣传标语区</span>
            <el-button type="primary" size="small" :loading="saving.promo" @click="saveSection('promo')">保存</el-button>
          </div>
        </template>
        <el-form label-width="80px">
          <el-form-item label="主标题">
            <el-input v-model="promoForm.promo_headline" placeholder="开启您的海上理想之旅" maxlength="100" show-word-limit />
          </el-form-item>
          <el-form-item label="副标题">
            <el-input v-model="promoForm.promo_subheadline" placeholder="理想号邮轮，畅享海上梦想之旅" maxlength="200" show-word-limit />
          </el-form-item>
        </el-form>
      </el-card>

      <!-- Highlights Section -->
      <el-card class="section-card" shadow="hover">
        <template #header>
          <div class="section-header">
            <span>✨ 亮点卡片区 (Highlights)</span>
            <div>
              <el-dropdown @command="addPresetHighlight" style="margin-right: 8px">
                <el-button size="small">预设模板 <el-icon><ArrowDown /></el-icon></el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="cabin">奢华客房</el-dropdown-item>
                    <el-dropdown-item command="dining">环球美食</el-dropdown-item>
                    <el-dropdown-item command="fitness">活力运动</el-dropdown-item>
                    <el-dropdown-item command="entertainment">缤纷娱乐</el-dropdown-item>
                    <el-dropdown-item command="spa">水疗养生</el-dropdown-item>
                    <el-dropdown-item command="kids">亲子乐园</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <el-button type="primary" size="small" :loading="saving.highlights" @click="saveSection('highlights')">保存</el-button>
            </div>
          </div>
        </template>
        <div v-for="(card, i) in highlightsForm" :key="i" class="highlight-card-editor">
          <el-row :gutter="12">
            <el-col :span="4">
              <el-select v-model="card.icon" placeholder="图标">
                <el-option label="客房" value="cabin" />
                <el-option label="美食" value="dining" />
                <el-option label="运动" value="fitness" />
                <el-option label="娱乐" value="entertainment" />
                <el-option label="水疗" value="spa" />
                <el-option label="亲子" value="kids" />
                <el-option label="购物" value="shopping" />
                <el-option label="风景" value="scenic" />
              </el-select>
            </el-col>
            <el-col :span="5">
              <el-input v-model="card.label" placeholder="标签" />
            </el-col>
            <el-col :span="13">
              <el-input v-model="card.value" placeholder="描述" />
            </el-col>
            <el-col :span="2">
              <el-button type="danger" :icon="Delete" circle size="small" @click="highlightsForm.splice(i, 1)" />
            </el-col>
          </el-row>
        </div>
        <el-button size="small" @click="highlightsForm.push({ icon: 'cabin', label: '', value: '' })">+ 添加亮点卡片</el-button>
      </el-card>

      <!-- Company Background Section -->
      <el-card class="section-card" shadow="hover">
        <template #header>
          <div class="section-header">
            <span>📖 品牌故事区 (Company Background)</span>
            <el-button type="primary" size="small" :loading="saving.background" @click="saveSection('background')">保存</el-button>
          </div>
        </template>
        <el-input
          v-model="backgroundForm.company_background"
          type="textarea"
          :rows="10"
          placeholder="支持HTML富文本，如 <p>邮轮公司介绍...</p>"
        />
        <div class="form-hint">支持HTML标签：&lt;p&gt;, &lt;strong&gt;, &lt;em&gt;, &lt;br&gt;等</div>
      </el-card>

      <!-- Deck Plan Section -->
      <el-card class="section-card" shadow="hover">
        <template #header>
          <div class="section-header">
            <span>🗺️ 甲板平面图区</span>
            <el-button type="primary" size="small" :loading="saving.deck" @click="saveSection('deck')">保存</el-button>
          </div>
        </template>
        <el-form label-width="100px">
          <el-form-item label="甲板图URL">
            <el-input v-model="deckForm.deck_plan_url" placeholder="https://cdn.example.com/deck_plan.jpg" />
          </el-form-item>
          <el-form-item v-if="deckForm.deck_plan_url" label="预览">
            <el-image :src="deckForm.deck_plan_url" style="max-width: 400px; max-height: 300px" fit="contain" :preview-src-list="[deckForm.deck_plan_url]" />
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Delete, ArrowDown } from '@element-plus/icons-vue'
import request from '@/utils/request'

const route = useRoute()
const shipId = Number(route.params.id)

const shipInfo = ref<any>(null)

const heroForm = reactive({ images: [] as string[], video_url: '' })
const promoForm = reactive({ promo_headline: '', promo_subheadline: '' })
const highlightsForm = ref<Array<{ icon: string; label: string; value: string }>>([])
const backgroundForm = reactive({ company_background: '' })
const deckForm = reactive({ deck_plan_url: '' })

const saving = reactive({
  hero: false,
  promo: false,
  highlights: false,
  background: false,
  deck: false,
})

const presetHighlights: Record<string, { icon: string; label: string; value: string }> = {
  cabin: { icon: 'cabin', label: '奢华客房', value: '宽敞舒适的海上之家，多种房型满足不同需求' },
  dining: { icon: 'dining', label: '环球美食', value: '多个主题餐厅与特色酒吧，尽享世界风味' },
  fitness: { icon: 'fitness', label: '活力运动', value: '健身中心、泳池、运动场，海上活力无限' },
  entertainment: { icon: 'entertainment', label: '缤纷娱乐', value: '剧场、赌场、派对，日夜精彩不停' },
  spa: { icon: 'spa', label: '水疗养生', value: '专业水疗中心，海上放松身心' },
  kids: { icon: 'kids', label: '亲子乐园', value: '儿童俱乐部与家庭活动，全家共享欢乐' },
}

function addPresetHighlight(key: string) {
  const preset = presetHighlights[key]
  if (preset) {
    highlightsForm.value.push({ ...preset })
  }
}

async function loadShipInfo() {
  try {
    const { data } = await request.get(`/api/v1/admin/cruise-ships/${shipId}`)
    shipInfo.value = data.data

    // Populate forms from existing data
    if (data.data.hero_media) {
      const hm = typeof data.data.hero_media === 'string' ? JSON.parse(data.data.hero_media) : data.data.hero_media
      heroForm.images = hm.images || []
      heroForm.video_url = hm.video_url || ''
    }
    promoForm.promo_headline = data.data.promo_headline || ''
    promoForm.promo_subheadline = data.data.promo_subheadline || ''
    if (data.data.highlights) {
      const hl = typeof data.data.highlights === 'string' ? JSON.parse(data.data.highlights) : data.data.highlights
      highlightsForm.value = Array.isArray(hl) ? hl : []
    }
    backgroundForm.company_background = data.data.company_background || ''
    deckForm.deck_plan_url = data.data.deck_plan_url || ''
  } catch {
    ElMessage.error('加载船舶信息失败')
  }
}

async function saveSection(section: string) {
  const key = section as keyof typeof saving
  saving[key] = true
  try {
    let payload: any = {}
    switch (section) {
      case 'hero':
        payload = { hero_media: { images: heroForm.images.filter(u => u), video_url: heroForm.video_url } }
        break
      case 'promo':
        payload = { promo_headline: promoForm.promo_headline, promo_subheadline: promoForm.promo_subheadline }
        break
      case 'highlights':
        payload = { highlights: highlightsForm.value }
        break
      case 'background':
        payload = { company_background: backgroundForm.company_background }
        break
      case 'deck':
        payload = { deck_plan_url: deckForm.deck_plan_url }
        break
    }
    await request.put(`/api/v1/admin/cruise-ships/${shipId}/profile`, payload)
    ElMessage.success('保存成功')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + (e.response?.data?.message || e.message))
  } finally {
    saving[key] = false
  }
}

onMounted(() => { loadShipInfo() })
</script>

<style scoped>
.editor-sections {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.section-card {
  border-left: 4px solid #409eff;
}
.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.media-url-row {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
  align-items: center;
}
.highlight-card-editor {
  padding: 8px 0;
  border-bottom: 1px solid #ebeef5;
}
.highlight-card-editor:last-of-type {
  border-bottom: none;
  margin-bottom: 8px;
}
.form-hint {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
