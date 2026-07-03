<template>
  <div class="distributor-landing">
    <div class="hero">
      <h1>分销商中心</h1>
      <p>推广优质旅游产品，赚取丰厚佣金收益</p>
      <div class="hero-actions">
        <NuxtLink to="/distributor/login" class="btn-primary">登录中心</NuxtLink>
        <NuxtLink to="/distributor/apply" class="btn-secondary">申请入驻</NuxtLink>
      </div>
    </div>

    <div class="features">
      <div class="feature-card">
        <span class="feature-icon">🔗</span>
        <h3>推广赚钱</h3>
        <p>一键生成推广链接和二维码，分享即可赚佣金</p>
      </div>
      <div class="feature-card">
        <span class="feature-icon">💰</span>
        <h3>高额佣金</h3>
        <p>灵活佣金比例，最高可达50%，支持二级分销</p>
      </div>
      <div class="feature-card">
        <span class="feature-icon">📊</span>
        <h3>数据看板</h3>
        <p>实时查看推广数据、佣金明细、业绩趋势</p>
      </div>
      <div class="feature-card">
        <span class="feature-icon">👥</span>
        <h3>团队管理</h3>
        <p>邀请好友加入团队，享受团队佣金收益</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  layout: 'default',
})
</script>

<style scoped>
.distributor-landing {
  min-height: 100vh;
}

.hero {
  background: linear-gradient(135deg, #1e3a5f 0%, #0d2137 50%, #162033 100%);
  padding: 80px 24px;
  text-align: center;
}

.hero h1 {
  font-size: 40px;
  font-weight: 800;
  color: #fff;
  margin: 0 0 16px;
}

.hero p {
  font-size: 18px;
  color: #94a3b8;
  margin: 0 0 32px;
}

.hero-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
}

.btn-primary {
  padding: 14px 32px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  color: #fff;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  transition: all 0.2s;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 14px rgba(59, 130, 246, 0.3);
}

.btn-secondary {
  padding: 14px 32px;
  background: transparent;
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 8px;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  transition: all 0.2s;
}

.btn-secondary:hover {
  background: rgba(255, 255, 255, 0.1);
}

.features {
  max-width: 1000px;
  margin: -40px auto 0;
  padding: 0 24px;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.feature-card {
  background: #fff;
  border-radius: 16px;
  padding: 32px 24px;
  text-align: center;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  transition: transform 0.2s;
}

.feature-card:hover {
  transform: translateY(-4px);
}

.feature-icon {
  font-size: 40px;
  display: block;
  margin-bottom: 16px;
}

.feature-card h3 {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
  margin: 0 0 8px;
}

.feature-card p {
  font-size: 13px;
  color: #64748b;
  margin: 0;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .features {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
