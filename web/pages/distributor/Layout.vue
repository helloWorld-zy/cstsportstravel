<template>
  <div class="distributor-layout">
    <aside class="sidebar">
      <div class="sidebar-brand">
        <div class="brand-icon">分</div>
        <div class="brand-text">
          <div class="brand-name">分销商中心</div>
          <div class="brand-sub" v-if="distributorInfo">{{ distributorInfo.distributor_no }}</div>
        </div>
      </div>

      <nav class="sidebar-nav">
        <NuxtLink
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          :class="{ active: isActive(item.path) }"
        >
          <span class="nav-icon">{{ item.icon }}</span>
          <span class="nav-label">{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <div class="sidebar-footer">
        <button class="logout-btn" @click="handleLogout">退出登录</button>
      </div>
    </aside>

    <main class="main-content">
      <header class="top-bar">
        <div class="page-title">{{ currentPageTitle }}</div>
        <div class="user-info" v-if="distributorInfo">
          <span class="user-grade" :class="distributorInfo.grade">
            {{ distributorInfo.grade === 'senior' ? '高级分销商' : '普通分销商' }}
          </span>
          <span class="user-name">{{ distributorInfo.nickname || distributorInfo.phone }}</span>
        </div>
      </header>

      <div class="page-content">
        <slot />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

const route = useRoute()

const distributorInfo = ref<any>(null)

const navItems = [
  { path: '/distributor/dashboard', icon: '📊', label: '数据概览' },
  { path: '/distributor/promote', icon: '🔗', label: '我的推广' },
  { path: '/distributor/team', icon: '👥', label: '我的团队' },
  { path: '/distributor/commission', icon: '💰', label: '佣金明细' },
  { path: '/distributor/withdraw', icon: '🏦', label: '佣金提现' },
  { path: '/distributor/performance', icon: '📈', label: '业绩看板' },
]

const currentPageTitle = computed(() => {
  const item = navItems.find(n => route.path.startsWith(n.path))
  return item?.label || '分销商中心'
})

function isActive(path: string) {
  return route.path.startsWith(path)
}

function handleLogout() {
  localStorage.removeItem('distributor_token')
  localStorage.removeItem('distributor_info')
  navigateTo('/distributor/login')
}

onMounted(() => {
  const info = localStorage.getItem('distributor_info')
  if (info) {
    try {
      distributorInfo.value = JSON.parse(info)
    } catch {}
  }
})
</script>

<style scoped>
.distributor-layout {
  display: flex;
  min-height: 100vh;
  background: #f8fafc;
}

/* Sidebar */
.sidebar {
  width: 240px;
  background: linear-gradient(180deg, #0f172a 0%, #1e293b 100%);
  color: #fff;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.sidebar-brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 24px 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.brand-icon {
  width: 42px;
  height: 42px;
  border-radius: 10px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 800;
  flex-shrink: 0;
}

.brand-name {
  font-size: 15px;
  font-weight: 700;
}

.brand-sub {
  font-size: 12px;
  color: #94a3b8;
  margin-top: 2px;
}

/* Navigation */
.sidebar-nav {
  flex: 1;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 10px;
  color: #94a3b8;
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}

.nav-item:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #e2e8f0;
}

.nav-item.active {
  background: rgba(59, 130, 246, 0.15);
  color: #60a5fa;
}

.nav-icon {
  font-size: 18px;
  width: 24px;
  text-align: center;
}

/* Footer */
.sidebar-footer {
  padding: 16px 20px;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.logout-btn {
  width: 100%;
  padding: 10px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  color: #94a3b8;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.logout-btn:hover {
  background: rgba(239, 68, 68, 0.15);
  color: #fca5a5;
  border-color: rgba(239, 68, 68, 0.3);
}

/* Main Content */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.top-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 32px;
  background: #fff;
  border-bottom: 1px solid #e2e8f0;
  flex-shrink: 0;
}

.page-title {
  font-size: 18px;
  font-weight: 700;
  color: #1e293b;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-grade {
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
}

.user-grade.normal {
  background: #eff6ff;
  color: #3b82f6;
}

.user-grade.senior {
  background: #fef3c7;
  color: #d97706;
}

.user-name {
  font-size: 14px;
  color: #64748b;
}

.page-content {
  flex: 1;
  padding: 24px 32px;
  overflow-y: auto;
}

@media (max-width: 768px) {
  .sidebar {
    width: 64px;
  }

  .brand-text,
  .nav-label,
  .logout-btn {
    display: none;
  }

  .sidebar-brand {
    justify-content: center;
    padding: 16px;
  }

  .nav-item {
    justify-content: center;
    padding: 12px;
  }

  .page-content {
    padding: 16px;
  }
}
</style>
