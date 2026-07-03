<template>
  <el-container class="distributor-layout">
    <!-- Sidebar -->
    <el-aside :width="isCollapsed ? '64px' : '240px'" class="sidebar">
      <!-- Brand area with distributor info -->
      <div class="brand">
        <div class="brand-icon">分</div>
        <div v-if="!isCollapsed" class="brand-info">
          <span class="brand-name">分销商中心</span>
          <span class="distributor-code">{{ distributorCode }}</span>
        </div>
      </div>

      <!-- Navigation menu — distributor-specific, isolated from admin/supplier menus -->
      <el-menu
        :default-active="activeMenu"
        :collapse="isCollapsed"
        :router="true"
        background-color="#0f172a"
        text-color="#94a3b8"
        active-text-color="#ffffff"
        class="sidebar-menu"
      >
        <template v-for="item in menuItems" :key="item.path">
          <el-menu-item :index="item.path">
            <el-icon v-if="item.icon && iconMap[item.icon]">
              <component :is="iconMap[item.icon]" />
            </el-icon>
            <template #title>{{ item.title }}</template>
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>

    <!-- Main content -->
    <el-container>
      <!-- Header -->
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="isCollapsed = !isCollapsed">
            <Fold v-if="!isCollapsed" />
            <Expand v-else />
          </el-icon>

          <el-breadcrumb separator="/" class="breadcrumb">
            <el-breadcrumb-item :to="{ path: '/distributor/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-for="item in breadcrumbs" :key="item.path">
              {{ item.title }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="header-right">
          <el-tag :type="gradeTagType" size="small" class="grade-tag">
            {{ isSenior ? '高级分销商' : '普通分销商' }}
          </el-tag>
          <el-tag type="info" size="small" class="level-tag">
            {{ isLevel1 ? '一级' : '二级' }}
          </el-tag>

          <el-dropdown @command="handleCommand">
            <span class="user-info">
              <el-avatar :size="32" :style="{ background: '#3b82f6' }">
                {{ displayName?.charAt(0) || '分' }}
              </el-avatar>
              <span class="username">{{ displayName }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="settings">个人设置</el-dropdown-item>
                <el-dropdown-item divided command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- Content area -->
      <el-main class="content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Fold, Expand, HomeFilled, Link, UserFilled, Money, Wallet,
  DataLine, Setting,
} from '@element-plus/icons-vue'
import { useDistributorStore } from '@/stores/distributor'

const iconMap: Record<string, Component> = {
  HomeFilled,
  Link,
  UserFilled,
  Money,
  Wallet,
  DataLine,
  Setting,
}

const route = useRoute()
const router = useRouter()
const distributorStore = useDistributorStore()
const isCollapsed = ref(false)

const distributorCode = computed(() => distributorStore.distributorCode)
const displayName = computed(() => distributorStore.displayName)
const isLevel1 = computed(() => distributorStore.isLevel1)
const isLevel2 = computed(() => distributorStore.isLevel2)
const isSenior = computed(() => distributorStore.isSenior)
const gradeTagType = computed(() => isSenior.value ? 'warning' : 'info')

/**
 * Distributor center menu structure.
 * Only shows distributor-relevant features — no admin/supplier menus.
 *
 * IMPORTANT: "我的团队" (team) menu is ONLY visible to level-1 distributors.
 * Level-2 distributors cannot see or access this menu.
 */
const menuItems = computed(() => {
  const items = [
    {
      title: '首页',
      path: '/distributor/dashboard',
      icon: 'HomeFilled',
    },
    {
      title: '我的推广',
      path: '/distributor/promote',
      icon: 'Link',
    },
    // Team menu — only visible to level-1 distributors
    ...(isLevel1.value
      ? [{
          title: '我的团队',
          path: '/distributor/team',
          icon: 'UserFilled',
        }]
      : []),
    {
      title: '佣金明细',
      path: '/distributor/commission',
      icon: 'Money',
    },
    {
      title: '佣金提现',
      path: '/distributor/withdraw',
      icon: 'Wallet',
    },
    {
      title: '业绩看板',
      path: '/distributor/performance',
      icon: 'DataLine',
    },
    {
      title: '个人设置',
      path: '/distributor/settings',
      icon: 'Setting',
    },
  ]
  return items
})

const activeMenu = computed(() => route.path)

const breadcrumbs = computed(() => {
  const crumbs: Array<{ path: string; title: string }> = []
  if (route.meta?.title) {
    crumbs.push({ path: route.path, title: route.meta.title as string })
  }
  return crumbs
})

function handleCommand(command: string) {
  switch (command) {
    case 'logout':
      distributorStore.logout()
      router.push('/distributor/login')
      break
    case 'settings':
      router.push('/distributor/settings')
      break
  }
}
</script>

<style scoped>
.distributor-layout {
  height: 100vh;
}

.sidebar {
  background-color: #0f172a;
  transition: width 0.3s;
  overflow: hidden;
  box-shadow: 4px 0 24px rgba(15, 23, 42, 0.05);
  z-index: 100;
}

.brand {
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 0 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  background: linear-gradient(135deg, rgba(59, 130, 246, 0.15) 0%, rgba(99, 102, 241, 0.1) 100%);
}

.brand-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 18px;
  font-weight: 800;
  flex-shrink: 0;
}

.brand-info {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.brand-name {
  font-size: 15px;
  font-weight: 700;
  color: #e2e8f0;
  white-space: nowrap;
}

.distributor-code {
  font-size: 11px;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 2px;
  font-family: monospace;
}

.sidebar-menu {
  border-right: none;
  padding: 16px 8px;
}

:deep(.el-menu-item) {
  height: 46px !important;
  line-height: 46px !important;
  border-radius: 8px !important;
  margin-bottom: 6px !important;
  color: #94a3b8 !important;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1) !important;
  font-weight: 500;
}

:deep(.el-menu-item:hover) {
  background-color: rgba(255, 255, 255, 0.05) !important;
  color: #fff !important;
}

:deep(.el-menu-item.is-active) {
  background: linear-gradient(135deg, #3b82f6 0%, #6366f1 100%) !important;
  color: #fff !important;
  font-weight: 600 !important;
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.25) !important;
}

.header {
  height: 70px !important;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #f1f5f9;
  padding: 0 24px;
  box-shadow: 0 1px 3px 0 rgba(0, 0, 0, 0.01);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.collapse-btn {
  font-size: 20px;
  cursor: pointer;
  color: #475569;
  transition: color 0.2s;
}

.collapse-btn:hover {
  color: #3b82f6;
}

.breadcrumb {
  font-size: 14px;
  font-weight: 500;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.grade-tag,
.level-tag {
  font-family: monospace;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 6px 12px;
  border-radius: 20px;
  transition: background-color 0.2s;
}

.user-info:hover {
  background-color: #f1f5f9;
}

.username {
  font-size: 14px;
  font-weight: 600;
  color: #334155;
}

.content {
  background: #f8fafc;
  padding: 24px;
  overflow-y: auto;
}
</style>
