import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

/**
 * Static routes — always available regardless of permissions.
 */
const staticRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login.vue'),
    meta: { requiresAuth: false, authType: 'admin' },
  },
  {
    path: '/supplier/login',
    name: 'SupplierLogin',
    component: () => import('@/views/supplier-workspace/Login.vue'),
    meta: { requiresAuth: false, authType: 'supplier' },
  },
]

/**
 * Dynamic routes — filtered by RBAC menu permissions.
 * In production, these are loaded from the admin menu API and
 * dynamically added via router.addRoute().
 */
const dynamicRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/products',
    meta: { authType: 'admin' },
    children: [
      {
        path: 'products',
        name: 'ProductList',
        component: () => import('@/views/product/ProductList.vue'),
        meta: { title: '产品管理', permission: 'product:list' },
      },
      {
        path: 'products/create',
        name: 'ProductCreate',
        component: () => import('@/views/product/ProductForm.vue'),
        meta: { title: '发布产品', permission: 'product:create' },
      },
      {
        path: 'products/edit/:id',
        name: 'ProductEdit',
        component: () => import('@/views/product/ProductForm.vue'),
        meta: { title: '编辑产品', permission: 'product:update' },
      },
      {
        path: 'products/review',
        name: 'ProductReview',
        component: () => import('@/views/product/ProductReview.vue'),
        meta: { title: '产品审核', permission: 'product:approve' },
      },
      {
        path: 'orders',
        name: 'OrderList',
        component: () => import('@/views/order/OrderList.vue'),
        meta: { title: '订单管理', permission: 'order:list' },
      },
      {
        path: 'orders/:id',
        name: 'OrderDetail',
        component: () => import('@/views/order/OrderDetail.vue'),
        meta: { title: '订单详情', permission: 'order:list' },
      },
      {
        path: 'refunds',
        name: 'RefundReview',
        component: () => import('@/views/order/RefundReview.vue'),
        meta: { title: '退款审核', permission: 'refund:list' },
      },
      {
        path: 'config/cancellation-rules',
        name: 'CancellationRule',
        component: () => import('@/views/config/CancellationRule.vue'),
        meta: { title: '退改规则', permission: 'cancel_rule:list' },
      },
      {
        path: 'system/users',
        name: 'UserManage',
        component: () => import('@/views/system/UserManage.vue'),
        meta: { title: '用户管理', permission: 'user:manage' },
      },
      {
        path: 'system/roles',
        name: 'RoleManage',
        component: () => import('@/views/system/RoleManage.vue'),
        meta: { title: '角色管理', permission: 'role:manage' },
      },
      {
        path: 'config/homepage',
        name: 'HomepageConfig',
        component: () => import('@/views/config/HomepageConfig.vue'),
        meta: { title: '首页配置', permission: 'config:manage' },
      },
      // Finance management routes (Phase 13 Convergence)
      {
        path: 'finance/payment-flows',
        name: 'PaymentFlow',
        component: () => import('@/views/finance/PaymentFlow.vue'),
        meta: { title: '支付流水', permission: 'finance:payment:list' },
      },
      {
        path: 'finance/refunds',
        name: 'FinanceRefundManage',
        component: () => import('@/views/finance/RefundManage.vue'),
        meta: { title: '退款管理', permission: 'finance:refund:list' },
      },
      {
        path: 'finance/settlements',
        name: 'FinanceSupplierSettlement',
        component: () => import('@/views/finance/SupplierSettlement.vue'),
        meta: { title: '供应商结算', permission: 'finance:settlement:list' },
      },
      {
        path: 'finance/invoices',
        name: 'InvoiceManage',
        component: () => import('@/views/finance/InvoiceManage.vue'),
        meta: { title: '发票管理', permission: 'finance:invoice:list' },
      },
      {
        path: 'finance/reports',
        name: 'FinanceReport',
        component: () => import('@/views/finance/FinanceReport.vue'),
        meta: { title: '财务报表', permission: 'finance:report' },
      },
      // Distribution management routes (Phase 13 Convergence)
      {
        path: 'distribution/distributors',
        name: 'DistributorList',
        component: () => import('@/views/distribution/DistributorList.vue'),
        meta: { title: '分销商管理', permission: 'distribution:distributor:list' },
      },
      {
        path: 'distribution/audit',
        name: 'DistributorAudit',
        component: () => import('@/views/distribution/DistributorAudit.vue'),
        meta: { title: '分销商审核', permission: 'distribution:distributor:audit' },
      },
      {
        path: 'distribution/commission-audit',
        name: 'CommissionAudit',
        component: () => import('@/views/distribution/CommissionAudit.vue'),
        meta: { title: '佣金结算审核', permission: 'distribution:commission:audit' },
      },
      {
        path: 'distribution/rules',
        name: 'CommissionRules',
        component: () => import('@/views/distribution/CommissionRules.vue'),
        meta: { title: '分销规则配置', permission: 'distribution:rule:manage' },
      },
      {
        path: 'distribution/reports',
        name: 'DistributionReport',
        component: () => import('@/views/distribution/DistributionReport.vue'),
        meta: { title: '分销数据报表', permission: 'distribution:report' },
      },
    ],
  },
]

/**
 * Supplier workspace routes — completely isolated from admin routes.
 * Separate login, layout, and data views. All data scoped by supplier_id via RLS.
 */
const supplierRoutes: RouteRecordRaw[] = [
  {
    path: '/supplier',
    component: () => import('@/views/supplier-workspace/Layout.vue'),
    redirect: '/supplier/dashboard',
    meta: { authType: 'supplier' },
    children: [
      {
        path: 'dashboard',
        name: 'SupplierDashboard',
        component: () => import('@/views/supplier-workspace/Statistics.vue'),
        meta: { title: '数据概览', permission: 'supplier:dashboard' },
      },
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
      {
        path: 'statistics',
        name: 'SupplierStatistics',
        component: () => import('@/views/supplier-workspace/Statistics.vue'),
        meta: { title: '数据统计', permission: 'supplier:statistics' },
      },
    ],
  },
]

/**
 * Distributor center routes — completely isolated from admin and supplier routes.
 * Separate login, layout, and data views. All data scoped by distributor_id.
 *
 * IMPORTANT: Team menu is only visible to level-1 distributors (handled in Layout.vue).
 */
const distributorRoutes: RouteRecordRaw[] = [
  {
    path: '/distributor/login',
    name: 'DistributorLogin',
    component: () => import('@/views/distributor-workspace/Login.vue'),
    meta: { requiresAuth: false, authType: 'distributor' },
  },
  {
    path: '/distributor/apply',
    name: 'DistributorApply',
    component: () => import('@/views/distributor-workspace/Apply.vue'),
    meta: { requiresAuth: false, authType: 'distributor' },
  },
  {
    path: '/distributor',
    component: () => import('@/views/distributor-workspace/Layout.vue'),
    redirect: '/distributor/dashboard',
    meta: { authType: 'distributor' },
    children: [
      {
        path: 'dashboard',
        name: 'DistributorDashboard',
        component: () => import('@/views/distributor-workspace/Overview.vue'),
        meta: { title: '首页', permission: 'distributor:dashboard' },
      },
      {
        path: 'promote',
        name: 'DistributorPromote',
        component: () => import('@/views/distributor-workspace/Promote.vue'),
        meta: { title: '我的推广', permission: 'distributor:promote' },
      },
      {
        path: 'team',
        name: 'DistributorTeam',
        component: () => import('@/views/distributor-workspace/Team.vue'),
        meta: { title: '我的团队', permission: 'distributor:team' },
      },
      {
        path: 'commission',
        name: 'DistributorCommission',
        component: () => import('@/views/distributor-workspace/Commission.vue'),
        meta: { title: '佣金明细', permission: 'distributor:commission' },
      },
      {
        path: 'withdraw',
        name: 'DistributorWithdraw',
        component: () => import('@/views/distributor-workspace/Withdraw.vue'),
        meta: { title: '佣金提现', permission: 'distributor:withdraw' },
      },
      {
        path: 'performance',
        name: 'DistributorPerformance',
        component: () => import('@/views/distributor-workspace/Performance.vue'),
        meta: { title: '业绩看板', permission: 'distributor:performance' },
      },
      {
        path: 'settings',
        name: 'DistributorSettings',
        component: () => import('@/views/distributor-workspace/Settings.vue'),
        meta: { title: '个人设置', permission: 'distributor:settings' },
      },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes: [...staticRoutes, ...dynamicRoutes, ...supplierRoutes, ...distributorRoutes],
})

/**
 * Auth guard — triple auth system:
 * - Admin routes (/) check admin_token
 * - Supplier routes (/supplier) check supplier_token
 * - Distributor routes (/distributor) check distributor_token
 * Completely isolated auth flows.
 */
router.beforeEach((to, _from, next) => {
  const isAdminRoute = !to.path.startsWith('/supplier') && !to.path.startsWith('/distributor')
  const isSupplierRoute = to.path.startsWith('/supplier')
  const isDistributorRoute = to.path.startsWith('/distributor')

  // Admin auth check
  if (isAdminRoute && to.meta.requiresAuth !== false) {
    const adminToken = localStorage.getItem('admin_token')
    if (!adminToken) {
      next({ name: 'Login', query: { redirect: to.fullPath } })
      return
    }
  }

  // Supplier auth check
  if (isSupplierRoute && to.meta.requiresAuth !== false) {
    const supplierToken = localStorage.getItem('supplier_token')
    if (!supplierToken) {
      next({ name: 'SupplierLogin', query: { redirect: to.fullPath } })
      return
    }
  }

  // Distributor auth check
  if (isDistributorRoute && to.meta.requiresAuth !== false) {
    const distributorToken = localStorage.getItem('distributor_token')
    if (!distributorToken) {
      next({ name: 'DistributorLogin', query: { redirect: to.fullPath } })
      return
    }
  }

  // Redirect authenticated users away from login pages
  if (to.name === 'Login' && localStorage.getItem('admin_token')) {
    next({ path: '/' })
    return
  }
  if (to.name === 'SupplierLogin' && localStorage.getItem('supplier_token')) {
    next({ path: '/supplier/dashboard' })
    return
  }
  if (to.name === 'DistributorLogin' && localStorage.getItem('distributor_token')) {
    next({ path: '/distributor/dashboard' })
    return
  }

  next()
})

/**
 * Load dynamic routes from RBAC menu permissions.
 * Called after successful admin login.
 *
 * In production, this fetches the menu tree from GET /api/v1/admin/menus
 * and registers routes dynamically based on the user's role permissions.
 */
export function loadDynamicRoutes(_permissions: string[]): void {
  // For MVP, all dynamic routes are registered statically.
  // In production, filter dynamicRoutes by permission and call router.addRoute()
  // for each accessible route.
}

export default router
