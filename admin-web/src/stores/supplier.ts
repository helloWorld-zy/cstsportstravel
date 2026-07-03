import { defineStore } from 'pinia'
import { supplierApi } from '@/api/supplier/request'

/**
 * Supplier workspace user info.
 * supplier_id is the core isolation key — all data queries are scoped to it.
 */
export interface SupplierUserInfo {
  id: number
  supplier_id: number
  supplier_no: string
  company_name: string
  contact_name: string
  contact_phone: string
  status: string
  permissions: string[]
}

interface LoginResponse {
  user: SupplierUserInfo
  access_token: string
  permissions: string[]
}

interface MeResponse {
  user: SupplierUserInfo
  permissions: string[]
}

export const useSupplierStore = defineStore('supplier', {
  state: () => ({
    token: localStorage.getItem('supplier_token') || '',
    userInfo: JSON.parse(localStorage.getItem('supplier_info') || 'null') as SupplierUserInfo | null,
    permissions: [] as string[],
  }),

  getters: {
    isLoggedIn: (state) => !!state.token,
    supplierId: (state) => state.userInfo?.supplier_id || 0,
    supplierNo: (state) => state.userInfo?.supplier_no || '',
    companyName: (state) => state.userInfo?.company_name || '',
    userPermissions: (state) => state.permissions,
  },

  actions: {
    /**
     * Supplier login with phone + SMS code.
     * Completely isolated from admin login.
     */
    async login(phone: string, code: string) {
      const res = await supplierApi.post<LoginResponse>('/auth/login', { phone, code })

      this.token = res.access_token
      this.userInfo = res.user
      this.permissions = res.permissions || []

      localStorage.setItem('supplier_token', res.access_token)
      localStorage.setItem('supplier_info', JSON.stringify(res.user))
    },

    /**
     * Send SMS verification code.
     */
    async sendSmsCode(phone: string) {
      await supplierApi.post('/auth/sms-code', { phone })
    },

    /**
     * Logout and clear all supplier state.
     */
    logout() {
      this.token = ''
      this.userInfo = null
      this.permissions = []
      localStorage.removeItem('supplier_token')
      localStorage.removeItem('supplier_info')
    },

    /**
     * Fetch current supplier user info.
     */
    async fetchUserInfo() {
      try {
        const res = await supplierApi.get<MeResponse>('/auth/me')
        this.userInfo = res.user
        this.permissions = res.permissions || []
        localStorage.setItem('supplier_info', JSON.stringify(res.user))
      } catch {
        this.logout()
      }
    },
  },
})
