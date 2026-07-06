/**
 * Cruise module API client for the mini program.
 *
 * Wraps the shared request utility with cruise-specific typed endpoints.
 * This file mirrors the Web API layer, ensuring feature parity.
 */

import { api, request } from '../shared/api/request'
import type {
  CruiseLine,
  CruiseSearchFilters,
  CruiseSearchResponse,
  ShipDetail,
  SailingDetail,
  CabinComparisonResponse,
  PriceCalculationRequest,
  PriceCalculationResponse,
  AddonService,
  CruiseOrderRequest,
  CruiseOrderResponse,
  CheckInDocument,
  ShipTicket,
  ShipCheckInConfig,
} from '../shared/types/cruise'

// ----------------------------------------------------------------
// Cruise Lines
// ----------------------------------------------------------------

/** Fetch all cruise lines (for filter dropdown). */
export function getCruiseLines(): Promise<CruiseLine[]> {
  return api.get<CruiseLine[]>('/cruise/cruise-lines')
}

// ----------------------------------------------------------------
// Cruise Search
// ----------------------------------------------------------------

/** Search sailings with filters. */
export function searchSailings(filters: CruiseSearchFilters): Promise<CruiseSearchResponse> {
  const params = new URLSearchParams()
  if (filters.route_area) params.append('route_area', filters.route_area)
  if (filters.departure_port) params.append('departure_port', filters.departure_port)
  if (filters.date_from) params.append('date_from', filters.date_from)
  if (filters.date_to) params.append('date_to', filters.date_to)
  if (filters.duration_days) params.append('duration_days', String(filters.duration_days))
  if (filters.cruise_line_id) params.append('cruise_line_id', String(filters.cruise_line_id))
  if (filters.price_min) params.append('price_min', String(filters.price_min))
  if (filters.price_max) params.append('price_max', String(filters.price_max))
  if (filters.sort_by) params.append('sort_by', filters.sort_by)
  params.append('page', String(filters.page || 1))
  params.append('page_size', String(filters.page_size || 20))

  return api.get<CruiseSearchResponse>(`/cruise/search?${params.toString()}`)
}

// ----------------------------------------------------------------
// Ship Detail
// ----------------------------------------------------------------

/** Get ship detail with profile, facilities, and upcoming sailings. */
export function getShipDetail(shipId: number): Promise<ShipDetail> {
  return api.get<ShipDetail>(`/cruise/ships/${shipId}`)
}

/** Get ship check-in configuration flags. */
export function getShipCheckInConfig(shipId: number): Promise<ShipCheckInConfig> {
  return api.get<ShipCheckInConfig>(`/cruise/ships/${shipId}`)
}

// ----------------------------------------------------------------
// Sailing Detail
// ----------------------------------------------------------------

/** Get sailing detail with ports of call. */
export function getSailingDetail(sailingId: number): Promise<SailingDetail> {
  return api.get<SailingDetail>(`/cruise/sailings/${sailingId}`)
}

/** Get cabin comparison data grouped by main type. */
export function getCabinComparison(sailingId: number): Promise<CabinComparisonResponse> {
  return api.get<CabinComparisonResponse>(`/cruise/sailings/${sailingId}/cabin-comparison`)
}

/** Calculate real-time price for selected cabin and guests. */
export function calculatePrice(
  sailingId: number,
  req: PriceCalculationRequest,
): Promise<PriceCalculationResponse> {
  return api.post<PriceCalculationResponse>(
    `/cruise/sailings/${sailingId}/calculate-price`,
    req,
  )
}

// ----------------------------------------------------------------
// Add-on Services
// ----------------------------------------------------------------

/** Get available add-on services for a sailing. */
export function getAddons(sailingId: number): Promise<AddonService[]> {
  return api.get<AddonService[]>(`/cruise/sailings/${sailingId}/addons`)
}

// ----------------------------------------------------------------
// Booking
// ----------------------------------------------------------------

/** Create a cruise booking order. */
export function createCruiseOrder(order: CruiseOrderRequest): Promise<CruiseOrderResponse> {
  return api.post<CruiseOrderResponse>('/cruise/orders', order)
}

// ----------------------------------------------------------------
// Check-In Documents
// ----------------------------------------------------------------

/** Get current check-in document for a ship. */
export function getCheckInDocuments(shipId: number): Promise<{ items: CheckInDocument[] }> {
  return api.get<{ items: CheckInDocument[] }>(
    `/cruise/checkin-documents?cruise_ship_id=${shipId}`,
  )
}

// ----------------------------------------------------------------
// Ship Tickets
// ----------------------------------------------------------------

/** Get ship ticket for an order. */
export function getMyTickets(orderId: number): Promise<{ items: ShipTicket[] }> {
  return api.get<{ items: ShipTicket[] }>(`/cruise/my-tickets?order_id=${orderId}`)
}

/** Record ticket download. */
export function recordTicketDownload(ticketId: number): Promise<void> {
  return api.post<void>(`/cruise/my-tickets/${ticketId}/download`)
}

// ----------------------------------------------------------------
// WeChat-specific helpers
// ----------------------------------------------------------------

/**
 * Download a file in the mini program environment.
 * Uses uni.downloadFile + uni.openDocument for PDF viewing.
 */
export function downloadAndOpenFile(url: string, fileName: string): Promise<void> {
  return new Promise((resolve, reject) => {
    // #ifdef MP-WEIXIN
    uni.downloadFile({
      url,
      success: (res) => {
        if (res.statusCode === 200) {
          uni.openDocument({
            filePath: res.tempFilePath,
            showMenu: true,
            success: () => resolve(),
            fail: (err) => reject(new Error(err.errMsg || '打开文件失败')),
          })
        } else {
          reject(new Error(`下载失败: ${res.statusCode}`))
        }
      },
      fail: (err) => reject(new Error(err.errMsg || '下载失败')),
    })
    // #endif

    // #ifdef H5
    const link = document.createElement('a')
    link.href = url
    link.download = fileName
    link.click()
    resolve()
    // #endif
  })
}
