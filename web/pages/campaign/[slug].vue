<template>
  <div class="campaign-page">
    <div v-if="loading" class="campaign-loading">
      <el-skeleton :rows="5" animated />
    </div>
    <div v-else-if="error" class="campaign-error">
      <el-result icon="warning" :title="error" sub-title="请检查链接是否正确">
        <template #extra>
          <el-button type="primary" @click="goHome">返回首页</el-button>
        </template>
      </el-result>
    </div>
    <div v-else class="campaign-content">
      <template v-for="comp in pageData.components" :key="comp.order">
        <div class="campaign-component">
          <CampaignBanner
            v-if="comp.type === 'banner'"
            v-bind="comp.props"
          />
          <CouponClaim
            v-else-if="comp.type === 'coupon_claim'"
            v-bind="comp.props"
            @claim="onCouponClaim"
          />
          <ProductList
            v-else-if="comp.type === 'product_list'"
            v-bind="comp.props"
          />
          <Countdown
            v-else-if="comp.type === 'countdown'"
            v-bind="comp.props"
          />
          <Rules
            v-else-if="comp.type === 'rules'"
            v-bind="comp.props"
          />
          <Share
            v-else-if="comp.type === 'share'"
            v-bind="comp.props"
          />
          <!-- Skip unknown component types (data source failure handling) -->
        </div>
      </template>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

import CampaignBanner from '@/components/campaign/CampaignBanner.vue'
import CouponClaim from '@/components/campaign/CouponClaim.vue'
import ProductList from '@/components/campaign/ProductList.vue'
import Countdown from '@/components/campaign/Countdown.vue'
import Rules from '@/components/campaign/Rules.vue'
import Share from '@/components/campaign/Share.vue'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const error = ref(null)
const pageData = ref({ name: '', components: [], seo: {} })

const slug = route.params.slug

const loadPage = async () => {
  loading.value = true
  error.value = null
  try {
    const resp = await fetch(`/api/v1/marketing/public/campaign-pages/${slug}`)
    if (!resp.ok) {
      if (resp.status === 404) {
        error.value = '专题页不存在或已下线'
      } else {
        error.value = '加载失败，请稍后重试'
      }
      return
    }
    const data = await resp.json()
    pageData.value = data.data

    // Update page title and meta for SEO
    if (data.data.seo?.title) {
      document.title = data.data.seo.title
    }
    if (data.data.seo?.description) {
      const meta = document.querySelector('meta[name="description"]')
      if (meta) {
        meta.setAttribute('content', data.data.seo.description)
      }
    }
  } catch (e) {
    error.value = '网络错误，请稍后重试'
    console.error('Failed to load campaign page:', e)
  } finally {
    loading.value = false
  }
}

const onCouponClaim = (coupon) => {
  ElMessage.success(`成功领取优惠券: ${coupon.coupon_name}`)
}

const goHome = () => {
  router.push('/')
}

onMounted(loadPage)

// SEO: Set page title
useHead({
  title: () => pageData.value.seo?.title || pageData.value.name || '专题活动',
  meta: [
    { name: 'description', content: () => pageData.value.seo?.description || '' },
    { property: 'og:title', content: () => pageData.value.seo?.title || '' },
    { property: 'og:image', content: () => pageData.value.seo?.image || '' }
  ]
})
</script>

<style scoped>
.campaign-page {
  min-height: 100vh;
  background: #f5f5f5;
}
.campaign-loading {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}
.campaign-error {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
}
.campaign-content {
  max-width: 800px;
  margin: 0 auto;
  padding: 0 0 40px;
}
.campaign-component {
  margin-bottom: 16px;
}

/* Responsive */
@media (max-width: 768px) {
  .campaign-content {
    max-width: 100%;
    padding: 0 0 24px;
  }
}
</style>
