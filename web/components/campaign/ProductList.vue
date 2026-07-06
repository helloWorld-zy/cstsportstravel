<template>
  <div class="product-list">
    <div v-if="loading" class="product-loading">加载中...</div>
    <div v-else-if="products.length === 0" class="product-empty">暂无产品</div>
    <div v-else class="product-grid" :style="{ gridTemplateColumns: `repeat(${columns}, 1fr)` }">
      <div v-for="product in products" :key="product.id" class="product-card" @click="goToProduct(product)">
        <div class="product-image-wrapper">
          <img :src="product.image_url" :alt="product.name" class="product-image" />
          <span v-if="product.tag" class="product-tag">{{ product.tag }}</span>
        </div>
        <div class="product-info">
          <h3 class="product-name">{{ product.name }}</h3>
          <p v-if="product.subtitle" class="product-subtitle">{{ product.subtitle }}</p>
          <div v-if="show_price" class="product-price">
            <span class="price-label">¥</span>
            <span class="price-value">{{ product.price }}</span>
            <span v-if="product.original_price" class="price-original">¥{{ product.original_price }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const props = defineProps({
  source: { type: String, default: 'manual' }, // manual | smart
  product_ids: { type: Array, default: () => [] },
  columns: { type: Number, default: 2 },
  show_price: { type: Boolean, default: true }
})

const loading = ref(false)
const products = ref([])

const loadProducts = async () => {
  if (!props.product_ids.length && props.source === 'manual') return
  loading.value = true
  try {
    const endpoint = props.source === 'manual'
      ? `/api/v1/products?ids=${props.product_ids.join(',')}`
      : `/api/v1/products/recommend?limit=${props.columns * 2}`
    const resp = await fetch(endpoint)
    const data = await resp.json()
    products.value = data.data?.items || []
  } catch (e) {
    console.error('Failed to load products:', e)
  } finally {
    loading.value = false
  }
}

const goToProduct = (product) => {
  window.location.href = `/products/${product.id}`
}

onMounted(loadProducts)
</script>

<style scoped>
.product-list {
  padding: 8px 0;
}
.product-grid {
  display: grid;
  gap: 12px;
}
.product-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  cursor: pointer;
  transition: transform 0.2s;
}
.product-card:hover {
  transform: translateY(-2px);
}
.product-image-wrapper {
  position: relative;
  aspect-ratio: 16 / 10;
  overflow: hidden;
}
.product-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.product-tag {
  position: absolute;
  top: 8px;
  left: 8px;
  padding: 2px 8px;
  background: #ff4d4f;
  color: #fff;
  font-size: 12px;
  border-radius: 4px;
}
.product-info {
  padding: 10px 12px;
}
.product-name {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.product-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  color: #999;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.product-price {
  margin-top: 8px;
  display: flex;
  align-items: baseline;
  gap: 4px;
}
.price-label {
  font-size: 12px;
  color: #ff4d4f;
}
.price-value {
  font-size: 20px;
  font-weight: 700;
  color: #ff4d4f;
}
.price-original {
  font-size: 12px;
  color: #999;
  text-decoration: line-through;
}
.product-loading, .product-empty {
  text-align: center;
  padding: 20px;
  color: #999;
}
</style>
