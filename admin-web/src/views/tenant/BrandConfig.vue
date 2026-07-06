<template>
  <div class="brand-config">
    <div class="page-header">
      <h2>品牌配置</h2>
    </div>

    <el-row :gutter="24">
      <!-- Editor Panel -->
      <el-col :span="14">
        <el-card>
          <template #header>品牌编辑器</template>

          <!-- Logo & Colors -->
          <el-form :model="brandForm" label-width="120px">
            <el-form-item label="Logo URL">
              <el-input v-model="brandForm.logo_url" placeholder="https://..." />
            </el-form-item>
            <el-form-item label="主题色">
              <el-color-picker v-model="brandForm.primary_color" show-alpha />
              <el-input v-model="brandForm.primary_color" style="width: 120px; margin-left: 12px" placeholder="#FF6600" />
            </el-form-item>
            <el-form-item label="辅助色">
              <el-color-picker v-model="brandForm.secondary_color" show-alpha />
              <el-input v-model="brandForm.secondary_color" style="width: 120px; margin-left: 12px" placeholder="#3366CC" />
            </el-form-item>
            <el-form-item label="按钮圆角(px)">
              <el-input-number v-model="brandForm.button_border_radius" :min="0" :max="50" />
            </el-form-item>
            <el-form-item label="字体">
              <el-select v-model="brandForm.font_family" allow-create filterable>
                <el-option label="PingFang SC" value="PingFang SC" />
                <el-option label="Microsoft YaHei" value="Microsoft YaHei" />
                <el-option label="Helvetica Neue" value="Helvetica Neue" />
              </el-select>
            </el-form-item>

            <el-divider>页脚信息</el-divider>
            <el-form-item label="公司名称">
              <el-input v-model="footer.company_name" />
            </el-form-item>
            <el-form-item label="备案号">
              <el-input v-model="footer.icp_number" />
            </el-form-item>
            <el-form-item label="联系电话">
              <el-input v-model="footer.phone" />
            </el-form-item>

            <el-form-item>
              <el-button type="primary" @click="saveBrand" :loading="saving">保存配置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <!-- Preview Panel -->
      <el-col :span="10">
        <el-card>
          <template #header>实时预览</template>
          <div class="preview-container">
            <!-- Header Preview -->
            <div class="preview-header" :style="{ backgroundColor: brandForm.primary_color || '#409EFF' }">
              <div class="preview-logo">
                <img v-if="brandForm.logo_url" :src="brandForm.logo_url" alt="Logo" />
                <span v-else>LOGO</span>
              </div>
              <div class="preview-nav">
                <span>首页</span><span>产品</span><span>关于</span>
              </div>
            </div>

            <!-- Banner Preview -->
            <div class="preview-banner" :style="{ backgroundColor: brandForm.secondary_color || '#66B1FF' }">
              <h3>{{ footer.company_name || '您的品牌名称' }}</h3>
              <p>品质旅游，从这里开始</p>
            </div>

            <!-- Content Preview -->
            <div class="preview-content">
              <div class="preview-card" v-for="i in 3" :key="i">
                <div class="card-img" :style="{ backgroundColor: brandForm.primary_color || '#409EFF', opacity: 0.7 }"></div>
                <div class="card-text">产品推荐 {{ i }}</div>
              </div>
            </div>

            <!-- Footer Preview -->
            <div class="preview-footer">
              <p>{{ footer.company_name || '公司名称' }}</p>
              <p>{{ footer.icp_number || '备案号' }} | {{ footer.phone || '联系电话' }}</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const tenantId = computed(() => route.params.id as string || 'current')
const saving = ref(false)

const brandForm = reactive({
  logo_url: '', primary_color: '#409EFF', secondary_color: '#66B1FF',
  button_border_radius: 4, font_family: 'PingFang SC'
})

const footer = reactive({ company_name: '', icp_number: '', phone: '' })

const fetchBrand = async () => {
  const url = tenantId.value === 'current'
    ? '/api/v1/platform/tenant/brand'
    : `/api/v1/platform/tenants/${tenantId.value}/brand`
  const res = await fetch(url)
  const data = await res.json()
  if (data.data) {
    Object.assign(brandForm, {
      logo_url: data.data.logo_url || '',
      primary_color: data.data.primary_color || '#409EFF',
      secondary_color: data.data.secondary_color || '#66B1FF',
      button_border_radius: data.data.button_border_radius || 4,
      font_family: data.data.font_family || 'PingFang SC'
    })
    if (data.data.footer_config) {
      try { Object.assign(footer, JSON.parse(data.data.footer_config)) } catch {}
    }
  }
}

const saveBrand = async () => {
  saving.value = true
  try {
    const url = tenantId.value === 'current'
      ? '/api/v1/platform/tenant/brand'
      : `/api/v1/platform/tenants/${tenantId.value}/brand`
    await fetch(url, {
      method: 'PUT', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        ...brandForm,
        footer_config: footer
      })
    })
  } finally { saving.value = false }
}

onMounted(fetchBrand)
</script>

<style scoped>
.page-header { margin-bottom: 20px; }
.preview-container { border: 1px solid #eee; border-radius: 8px; overflow: hidden; }
.preview-header { color: #fff; padding: 12px 20px; display: flex; justify-content: space-between; align-items: center; }
.preview-logo img { height: 32px; }
.preview-nav span { margin-left: 16px; font-size: 14px; }
.preview-banner { color: #fff; padding: 40px 20px; text-align: center; }
.preview-banner h3 { font-size: 20px; margin-bottom: 8px; }
.preview-content { display: flex; gap: 12px; padding: 16px; }
.preview-card { flex: 1; border: 1px solid #eee; border-radius: 4px; overflow: hidden; }
.card-img { height: 60px; }
.card-text { padding: 8px; font-size: 12px; text-align: center; }
.preview-footer { background: #333; color: #999; padding: 16px; text-align: center; font-size: 12px; }
.preview-footer p { margin: 4px 0; }
</style>
