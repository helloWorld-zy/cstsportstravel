import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

/**
 * Supplier workspace routes.
 * Completely isolated from admin routes — separate login, layout, and data views.
 * All routes are prefixed with /supplier/ to avoid collision with admin routes.
 *
 * SECURITY: Every route requires supplier auth token.
 * Backend enforces supplier_id isolation via RLS middleware.
 */

const supplierStaticRoutes: RouteRecordRaw[] = [
  {
    path: '/supplier/login',
    name: 'SupplierLogin',
    component: () => import('@/views/supplier-workspace/Login.vue'),
    meta: { requiresAuth: false },
  },
]

const supplierDynamicRoutes: RouteRecordRaw[] = [
  {
    path: '/supplier',
    component: () => import('@/views/supplier-workspace/Layout.vue'),
    redirect: '/supplier/dashboard',
    meta: { requiresAuth: true },
    children: [
      // Dashboard / Statistics overview
      {
        path: 'dashboard',
        name: 'SupplierDashboard',
        component: () => import('@/views/supplier-workspace/Statistics.vue'),
        meta: { title: '数据概览', permission: 'supplier:dashboard' },
      },

      // Product management
      {
        path: 'products',
        name: 'SupplierProductList',
        component: () => import('@/views/supplier-workspace/ProductManage.vue'),
        meta: { title: '产品管理', permission: 'supplier:product:list' },
      },
      {
        path: 'products/publish',
        name: 'SupplierProductPublish',
        component: () => import('@/views/supplier-workspace/ProductPublish.vue'),
        meta: { title: '发布产品', permission: 'supplier:product:create' },
      },
      {
        path: 'products/edit/:id',
        name: 'SupplierProductEdit',
        component: () => import('@/views/supplier-workspace/ProductPublish.vue'),
        meta: { title: '编辑产品', permission: 'supplier:product:update' },
      },

      // Order handling
      {
        path: 'orders',
        name: 'SupplierOrders',
        component: () => import('@/views/supplier-workspace/OrderHandle.vue'),
        meta: { title: '订单处理', permission: 'supplier:order:list' },
      },
      {
        path: 'orders/:id',
        name: 'SupplierOrderDetail',
        component: () => import('@/views/supplier-workspace/OrderHandle.vue'),
        meta: { title: '订单详情', permission: 'supplier:order:list' },
      },

      // Settlement & finance
      {
        path: 'settlements',
        name: 'SupplierSettlements',
        component: () => import('@/views/supplier-workspace/Settlement.vue'),
        meta: { title: '结算对账', permission: 'supplier:settlement:list' },
      },
      {
        path: 'withdraw',
        name: 'SupplierWithdraw',
        component: () => import('@/views/supplier-workspace/Withdraw.vue'),
        meta: { title: '提现管理', permission: 'supplier:withdraw:list' },
      },
      {
        path: 'income',
        name: 'SupplierIncome',
        component: () => import('@/views/supplier-workspace/IncomeDetail.vue'),
        meta: { title: '收支明细', permission: 'supplier:income:list' },
      },

      // Statistics
      {
        path: 'statistics',
        name: 'SupplierStatistics',
        component: () => import('@/views/supplier-workspace/Statistics.vue'),
        meta: { title: '数据统计', permission: 'supplier:statistics' },
      },
    ],
  },
]

const supplierRouter = createRouter({
  history: createWebHistory(),
  routes: [...supplierStaticRoutes, ...supplierDynamicRoutes],
})

/**
 * Auth guard for supplier workspace.
 * Checks supplier_token — completely separate from admin_token.
 */
supplierRouter.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('supplier_token')

  // Protected routes require auth
  if (to.meta.requiresAuth !== false && !token) {
    next({ name: 'SupplierLogin', query: { redirect: to.fullPath } })
    return
  }

  // Redirect authenticated users away from login
  if (to.name === 'SupplierLogin' && token) {
    next({ path: '/supplier/dashboard' })
    return
  }

  next()
})

export default supplierRouter
