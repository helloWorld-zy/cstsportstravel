<template>
  <div class="sailing-card" @click="$emit('click')">
    <div class="card-map">
      <img
        :src="sailing.route_map_url || '/static/images/default-route-map.png'"
        :alt="sailing.route_name"
        loading="lazy"
      />
    </div>
    <div class="card-body">
      <h3 class="ship-name">{{ sailing.ship_name_cn }}</h3>
      <p class="route-name">{{ sailing.route_name }}</p>
      <div class="card-info">
        <span class="date">{{ sailing.departure_date }} 出发</span>
        <span class="duration">{{ sailing.duration_days }}天</span>
        <span class="port">{{ sailing.departure_port }}</span>
      </div>
      <div class="card-footer">
        <div class="price">
          <span class="price-label">起</span>
          <span class="price-value">{{ sailing.min_price_display }}</span>
          <span class="price-unit">/人</span>
        </div>
        <span v-if="sailing.promo_tag" class="promo-tag">{{ sailing.promo_tag }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
export interface SailingItem {
  sailing_id: number
  sailing_number: string
  route_name: string
  ship_name_cn: string
  ship_name_en: string
  departure_date: string
  return_date: string
  duration_days: number
  departure_port: string
  min_price_cents: number
  min_price_display: string
  route_map_url?: string
  promo_tag?: string
}

defineProps<{
  sailing: SailingItem
}>()

defineEmits<{
  click: []
}>()
</script>

<style scoped>
.sailing-card {
  --card-radius: 12px;
  --shadow-sm: 0 2px 8px rgba(0, 0, 0, 0.08);
  --shadow-md: 0 8px 24px rgba(0, 0, 0, 0.12);
  --color-primary: #0e7490;
  --color-price: #dc2626;
  --color-promo: #f59e0b;
  --color-text: #1e293b;
  --color-text-secondary: #64748b;
  --color-bg: #ffffff;
  --color-border: #e2e8f0;

  display: flex;
  flex-direction: column;
  border-radius: var(--card-radius);
  background: var(--color-bg);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
  cursor: pointer;
  transition: transform 0.25s ease, box-shadow 0.25s ease;
  border: 1px solid var(--color-border);
}

.sailing-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-md);
}

.card-map {
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: #f1f5f9;
}

.card-map img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.sailing-card:hover .card-map img {
  transform: scale(1.05);
}

.card-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 16px;
}

.ship-name {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  color: var(--color-text);
  line-height: 1.3;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.route-name {
  margin: 0;
  font-size: 14px;
  color: var(--color-text-secondary);
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-info {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: 13px;
  color: var(--color-text-secondary);
}

.card-info span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.card-info .duration {
  color: var(--color-primary);
  font-weight: 600;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 4px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border);
}

.price {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
}

.price-label {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.price-value {
  font-size: 22px;
  font-weight: 800;
  color: var(--color-price);
  line-height: 1;
}

.price-unit {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-left: 2px;
}

.promo-tag {
  display: inline-block;
  padding: 2px 10px;
  font-size: 12px;
  font-weight: 600;
  color: #fff;
  background: linear-gradient(135deg, var(--color-price), var(--color-promo));
  border-radius: 20px;
  white-space: nowrap;
}

/* Responsive */
@media (max-width: 480px) {
  .card-body {
    padding: 12px;
  }

  .ship-name {
    font-size: 16px;
  }

  .price-value {
    font-size: 18px;
  }

  .card-info {
    gap: 8px;
    font-size: 12px;
  }
}
</style>
