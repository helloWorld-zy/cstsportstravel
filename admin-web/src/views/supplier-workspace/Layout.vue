<template>
  <el-container class="supplier-layout">
    <!-- Sidebar -->
    <el-aside :width="isCollapsed ? '64px' : '240px'" class="sidebar">
      <!-- Brand area with supplier info -->
      <div class="brand">
        <div class="brand-icon">供</div>
        <div v-if="!isCollapsed" class="brand-info">
          <span class="brand-name">供应商工作台</span>
          <span class="company-name">{{ companyName }}</span>
        </div>
      </div>

      <!-- Navigation menu — supplier-specific, isolated from admin menu -->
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
          <el-sub-menu v-if="item.children?.length" :index="item.path">
            <template #title>
              <el-icon v-if="item.icon && iconMap[item.icon]">
                <component :is="iconMap[item.icon]" />
              </el-icon>
              <span>{{ item.title }}</span>
            </template>
            <el-menu-item
              v-for="child in item.children"
              :key="child.path"
              :index="child.path"
            >
              {{ child.title }}
            </el-menu-item>
          </el-sub-menu>

          <el-menu-item v-else :index="item.path">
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
            <el-breadcrumb-item :to="{ path: '/supplier/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-for="item in breadcrumbs" :key="item.path">
              {{ item.title }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="header-right">
          <el-tag type="success" size="small" class="supplier-tag">
            {{ supplierNo }}
          </el-tag>

          <el-dropdown @command="handleCommand">
            <span class="user-info">
              <el-avatar :size="32" :style="{ background: '#0891b2' }">
                {{ contactName?.charAt(0) || '供' }}
              </el-avatar>
              <span class="username">{{ contactName }}</span>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">账户信息</el-dropdown-item>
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
  Fold, Expand, Goods, Document, Money, DataLine, Wallet,
} from '@element-plus/icons-vue'
import { useSupplierStore } from '@/stores/supplier'

const iconMap: Record<string, Component> = {
  Goods,
  Document,
  Money,
  DataLine,
  Wallet,
}

const route = useRoute()
const router = useRouter()
const supplierStore = useSupplierStore()
const isCollapsed = ref(false)

const companyName = computed(() => supplierStore.companyName)
const supplierNo = computed(() => supplierStore.supplierNo)
const contactName = computed(() => supplierStore.userInfo?.contact_name || '供应商')

/**
 * Supplier workspace menu structure.
 * Only shows supplier-relevant features — no admin/system menus.
 * Menu visibility is controlled by supplier permissions.
 */
const menuItems = computed(() => {
  const items = [
    {
      title: '数据概览',
      path: '/supplier/dashboard',
      icon: 'DataLine',
    },
    {
      title: '产品管理',
      path: '/supplier/products',
      icon: 'Goods',
      children: [
        { title: '产品列表', path: '/supplier/products' },
        { title: '发布产品', path: '/supplier/products/publish' },
      ],
    },
    {
      title: '订单处理',
      path: '/supplier/orders',
      icon: 'Document',
    },
    {
      title: '财务管理',
      path: '/supplier/finance',
      icon: 'Money',
      children: [
        { title: '结算对账', path: '/supplier/settlements' },
        { title: '提现管理', path: '/supplier/withdraw' },
        { title: '收支明细', path: '/supplier/income' },
      ],
    },
    {
      title: '数据统计',
      path: '/supplier/statistics',
      icon: 'DataLine',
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
      supplierStore.logout()
      router.push('/supplier/login')
      break
    case 'profile':
      // TODO: navigate to supplier profile
      break
  }
}
</script>

<style scoped>
.supplier-layout {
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
  background: linear-gradient(135deg, rgba(8, 145, 178, 0.15) 0%, rgba(5, 150, 105, 0.1) 100%);
}

.brand-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: linear-gradient(135deg, #0891b2 0%, #059669 100%);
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

.company-name {
  font-size: 11px;
  color: #64748b;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-top: 2px;
}

.sidebar-menu {
  border-right: none;
  padding: 16px 8px;
}

:deep(.el-menu-item),
:deep(.el-sub-menu__title) {
  height: 46px !important;
  line-height: 46px !important;
  border-radius: 8px !important;
  margin-bottom: 6px !important;
  color: #94a3b8 !important;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1) !important;
  font-weight: 500;
}

:deep(.el-menu-item:hover),
:deep(.el-sub-menu__title:hover) {
  background-color: rgba(255, 255, 255, 0.05) !important;
  color: #fff !important;
}

:deep(.el-menu-item.is-active) {
  background: linear-gradient(135deg, #0891b2 0%, #059669 100%) !important;
  color: #fff !important;
  font-weight: 600 !important;
  box-shadow: 0 4px 12px rgba(8, 145, 178, 0.25) !important;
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
  color: #0891b2;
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

.supplier-tag {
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
