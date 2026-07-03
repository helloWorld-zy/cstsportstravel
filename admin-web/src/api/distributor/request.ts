import axios from 'axios'
import type { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'

/**
 * Distributor center API client.
 * Base URL: /api/v2/distributor/*
 * Auth: Bearer token from distributor_token (localStorage).
 *
 * Completely isolated from admin and supplier API clients.
 */

const BASE_URL = '/api/v2/distributor'

const distributorClient: AxiosInstance = axios.create({
  baseURL: BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor — attach distributor auth token
distributorClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('distributor_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error),
)

// Response interceptor — handle errors globally
distributorClient.interceptors.response.use(
  (response: AxiosResponse) => {
    const data = response.data
    // API returns { code: 200, data: ..., message: ... }
    if (data.code && data.code !== 200) {
      ElMessage.error(data.message || '请求失败')
      return Promise.reject(new Error(data.message || '请求失败'))
    }
    return data.data ?? data
  },
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('distributor_token')
      localStorage.removeItem('distributor_info')
      window.location.href = '/distributor/login'
      return Promise.reject(new Error('登录已过期，请重新登录'))
    }
    if (error.response?.status === 403) {
      ElMessage.error('没有权限执行此操作')
      return Promise.reject(new Error('权限不足'))
    }
    const message = error.response?.data?.message || error.message || '网络错误'
    ElMessage.error(message)
    return Promise.reject(error)
  },
)

/**
 * Typed API wrapper for distributor center.
 */
export const distributorApi = {
  get<T = any>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return distributorClient.get(url, config) as unknown as Promise<T>
  },

  post<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return distributorClient.post(url, data, config) as unknown as Promise<T>
  },

  put<T = any>(url: string, data?: any, config?: AxiosRequestConfig): Promise<T> {
    return distributorClient.put(url, data, config) as unknown as Promise<T>
  },

  delete<T = any>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return distributorClient.delete(url, config) as unknown as Promise<T>
  },

  /**
   * Upload multipart form data (e.g. application documents).
   */
  upload<T = any>(url: string, formData: FormData): Promise<T> {
    return distributorClient.post(url, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }) as unknown as Promise<T>
  },

  /**
   * Download file (e.g. commission export Excel).
   */
  download(url: string, params?: any): Promise<Blob> {
    return distributorClient.get(url, {
      params,
      responseType: 'blob',
    }) as unknown as Promise<Blob>
  },
}
