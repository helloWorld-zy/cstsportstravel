<template>
  <div class="product-preview">
    <div class="product-grid" :style="{ gridTemplateColumns: `repeat(${columns}, 1fr)` }">
      <div v-for="i in columns" :key="i" class="mini-product">
        <div class="mini-image" />
        <div class="mini-info">
          <div class="mini-name" />
          <div v-if="show_price" class="mini-price" />
        </div>
      </div>
    </div>
    <span class="product-count">{{ product_ids.length || 0 }} 个产品</span>
  </div>
</template>

<script setup>
defineProps({
  source: { type: String, default: 'manual' },
  product_ids: { type: Array, default: () => [] },
  columns: { type: Number, default: 2 },
  show_price: { type: Boolean, default: true }
})
</script>

<style scoped>
.product-preview { }
.product-grid { display: grid; gap: 6px; margin-bottom: 4px; }
.mini-product { border: 1px solid #f0f0f0; border-radius: 4px; overflow: hidden; }
.mini-image { height: 30px; background: #f5f5f5; }
.mini-info { padding: 4px; }
.mini-name { height: 8px; background: #e8e8e8; border-radius: 2px; margin-bottom: 3px; }
.mini-price { height: 8px; width: 40%; background: #ffccc7; border-radius: 2px; }
.product-count { font-size: 12px; color: #666; }
</style>
