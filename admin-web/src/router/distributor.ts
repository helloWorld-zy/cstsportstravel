import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

/**
 * Distributor center routes.
 * Completely isolated from admin and supplier routes — separate login, layout, and data views.
 * All routes are prefixed with /distributor/ to avoid collision with admin/supplier routes.
 *
 * SECURITY: Every route requires distributor auth token.
 * Backend enforces distributor_id isolation via middleware.
 *
 * MENU VISIBILITY: "team" menu is only visible to level-1 distributors.
 * Level-2 distributors have this menu hidden.
 */

const distributorStaticRoutes: RouteRecordRaw[] = [
  {
    path: '/distributor/login',
    name: 'DistributorLogin',
    component: () => import('@/views/distributor-workspace/Login.vue'),
    meta: { requiresAuth: false },
  },
  {
    path: '/distributor/apply',
    name: 'DistributorApply',
    component: () => import('@/views/distributor-workspace/Apply.vue'),
    meta: { requiresAuth: false },
  },
]

const distributorDynamicRoutes: RouteRecordRaw[] = [
  {
    path: '/distributor',
    component: () => import('@/views/distributor-workspace/Layout.vue'),
    redirect: '/distributor/dashboard',
    meta: { requiresAuth: true },
    children: [
      // Dashboard / Overview
      {
        path: 'dashboard',
        name: 'DistributorDashboard',
        component: () => import('@/views/distributor-workspace/Overview.vue'),
        meta: { title: '首页', permission: 'distributor:dashboard' },
      },

      // My Promotions
      {
        path: 'promote',
        name: 'DistributorPromote',
        component: () => import('@/views/distributor-workspace/Promote.vue'),
        meta: { title: '我的推广', permission: 'distributor:promote' },
      },

      // My Team (L1 only — hidden for L2 in layout menu)
      {
        path: 'team',
        name: 'DistributorTeam',
        component: () => import('@/views/distributor-workspace/Team.vue'),
        meta: { title: '我的团队', permission: 'distributor:team' },
      },

      // Commission Detail
      {
        path: 'commission',
        name: 'DistributorCommission',
        component: () => import('@/views/distributor-workspace/Commission.vue'),
        meta: { title: '佣金明细', permission: 'distributor:commission' },
      },

      // Withdrawal
      {
        path: 'withdraw',
        name: 'DistributorWithdraw',
        component: () => import('@/views/distributor-workspace/Withdraw.vue'),
        meta: { title: '佣金提现', permission: 'distributor:withdraw' },
      },

      // Performance Dashboard
      {
        path: 'performance',
        name: 'DistributorPerformance',
        component: () => import('@/views/distributor-workspace/Performance.vue'),
        meta: { title: '业绩看板', permission: 'distributor:performance' },
      },

      // Settings
      {
        path: 'settings',
        name: 'DistributorSettings',
        component: () => import('@/views/distributor-workspace/Settings.vue'),
        meta: { title: '个人设置', permission: 'distributor:settings' },
      },
    ],
  },
]

const distributorRouter = createRouter({
  history: createWebHistory(),
  routes: [...distributorStaticRoutes, ...distributorDynamicRoutes],
})

/**
 * Auth guard for distributor center.
 * Checks distributor_token — completely separate from admin_token and supplier_token.
 */
distributorRouter.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('distributor_token')

  // Protected routes require auth
  if (to.meta.requiresAuth !== false && !token) {
    next({ name: 'DistributorLogin', query: { redirect: to.fullPath } })
    return
  }

  // Redirect authenticated users away from login
  if (to.name === 'DistributorLogin' && token) {
    next({ path: '/distributor/dashboard' })
    return
  }

  next()
})

export default distributorRouter
