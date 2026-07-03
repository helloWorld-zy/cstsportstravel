import { defineStore } from 'pinia'
import { distributorApi } from '@/api/distributor/request'

/**
 * Distributor center user info.
 * distributor_id is the core isolation key — all data queries are scoped to it.
 *
 * distributor_level: 1 = level-1 (direct promoter), 2 = level-2 (sub-distributor)
 * Level-1 distributors can see "My Team" menu; level-2 cannot.
 */
export interface DistributorUserInfo {
  id: number
  distributor_id: number
  distributor_code: string
  distributor_type: 'personal' | 'enterprise'
  distributor_level: 1 | 2
  grade: 'normal' | 'senior'
  status: 'pending' | 'active' | 'frozen' | 'cancelled' | 'deactivated'
  real_name: string
  phone: string
  enterprise_name?: string
  permissions: string[]
}

interface LoginResponse {
  user: DistributorUserInfo
  access_token: string
  permissions: string[]
}

interface MeResponse {
  user: DistributorUserInfo
  permissions: string[]
}

export const useDistributorStore = defineStore('distributor', {
  state: () => ({
    token: localStorage.getItem('distributor_token') || '',
    userInfo: JSON.parse(localStorage.getItem('distributor_info') || 'null') as DistributorUserInfo | null,
    permissions: [] as string[],
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
    distributorId: (state) => state.userInfo?.distributor_id || 0,
    distributorCode: (state) => state.userInfo?.distributor_code || '',
    distributorLevel: (state) => state.userInfo?.distributor_level || 0,
    isLevel1: (state) => state.userInfo?.distributor_level === 1,
    isLevel2: (state) => state.userInfo?.distributor_level === 2,
    isSenior: (state) => state.userInfo?.grade === 'senior',
    isActive: (state) => state.userInfo?.status === 'active',
    isFrozen: (state) => state.userInfo?.status === 'frozen',
    displayName: (state) => state.userInfo?.real_name || '分销商',
    userPermissions: (state) => state.permissions,
  },

  actions: {
    /**
     * Distributor login with phone + SMS code.
     * Completely isolated from admin and supplier login.
     */
    async login(phone: string, code: string) {
      const res = await distributorApi.post<LoginResponse>('/auth/login', { phone, code })

      this.token = res.access_token
      this.userInfo = res.user
      this.permissions = res.permissions || []

      localStorage.setItem('distributor_token', res.access_token)
      localStorage.setItem('distributor_info', JSON.stringify(res.user))
    },

    /**
     * Send SMS verification code.
     */
    async sendSmsCode(phone: string) {
      await distributorApi.post('/auth/sms-code', { phone })
    },

    /**
     * Logout and clear all distributor state.
     */
    logout() {
      this.token = ''
      this.userInfo = null
      this.permissions = []
      localStorage.removeItem('distributor_token')
      localStorage.removeItem('distributor_info')
    },

    /**
     * Fetch current distributor user info.
     */
    async fetchUserInfo() {
      try {
        const res = await distributorApi.get<MeResponse>('/auth/me')
        this.userInfo = res.user
        this.permissions = res.permissions || []
        localStorage.setItem('distributor_info', JSON.stringify(res.user))
      } catch {
        this.logout()
      }
    },
  },
})
