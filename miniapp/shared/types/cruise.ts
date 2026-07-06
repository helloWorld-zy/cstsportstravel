/**
 * Shared TypeScript types for the Cruise module.
 *
 * These types are used by both Web and mini program clients,
 * ensuring a unified type contract across platforms.
 */

// ----------------------------------------------------------------
// Cruise Line
// ----------------------------------------------------------------

export interface CruiseLine {
  id: number
  name_cn: string
  name_en: string
  brand_color?: string
  logo_url?: string
  parent_id?: number
  imo_number?: string
  customer_service_phone?: string
  customer_service_email?: string
  status: 'enabled' | 'disabled'
}

// ----------------------------------------------------------------
// Cruise Ship
// ----------------------------------------------------------------

export interface HeroMedia {
  images: string[]
  video_url?: string
}

export interface ShipHighlight {
  icon: string
  label: string
  value: string
}

export interface CruiseShip {
  id: number
  cruise_line_id: number
  name_cn: string
  name_en: string
  gross_tonnage: number
  passenger_capacity: number
  crew_count: number
  cabin_count: number
  maiden_year: number
  deck_count: number
  length_meters?: number
  speed_knots?: number
  port_of_registry?: string
  status: 'active' | 'dry_dock' | 'decommissioned' | 'building'
  need_online_checkin: boolean
  need_manual_ticket: boolean
  // Profile display fields
  hero_media?: HeroMedia | string
  company_background?: string
  highlights?: ShipHighlight[] | string
  promo_headline?: string
  promo_subheadline?: string
  deck_plan_url?: string
}

// ----------------------------------------------------------------
// Sailing (Voyage)
// ----------------------------------------------------------------

export interface PortOfCall {
  port_order: number
  port_name: string
  port_code?: string
  country: string
  arrival_time?: string
  departure_time?: string
  stay_hours?: number
  stop_type: 'sea_day' | 'port_day' | 'half_day'
  timezone?: string
}

export interface SailingItem {
  sailing_id: number
  sailing_number: string
  route_name: string
  ship_name_cn: string
  ship_name_en?: string
  departure_date: string
  return_date: string
  duration_days: number
  departure_port: string
  arrival_port?: string
  min_price_cents: number
  min_price_display: string
  route_map_url?: string
  promo_tag?: string
}

export interface SailingDetail {
  id: number
  sailing_number: string
  route_name: string
  cruise_ship_id: number
  ship_name_cn?: string
  departure_date: string
  return_date: string
  duration_days: number
  departure_port: string
  arrival_port: string
  route_map_url?: string
  min_price_cents: number
  status: string
  sales_status: string
  ports_of_call: PortOfCall[]
}

// ----------------------------------------------------------------
// Cabin Category & Sub Types
// ----------------------------------------------------------------

export interface CabinSubType {
  id: number
  sub_type_code: string
  sub_type_name_cn: string
  sub_type_name_en: string
  name_cn: string
  name_en: string
  area_sqm: number
  has_balcony: boolean
  balcony_area_sqm?: number
  view_type: 'none' | 'window' | 'balcony' | 'panoramic'
  max_occupancy: number
  bed_config: unknown
  facilities: unknown
  price_from_cents: number
  price_from_display: string
}

export interface CabinCategory {
  code: string
  name_cn: string
  name_en: string
  sub_types: CabinSubType[]
}

export interface CabinComparisonResponse {
  categories: CabinCategory[]
}

// ----------------------------------------------------------------
// Price Calculation
// ----------------------------------------------------------------

export interface GuestPriceInput {
  ordinal: number
  age?: number
}

export interface GuestPriceResult {
  ordinal: number
  price_cents: number
  tax_cents: number
  service_fee_cents: number
  age_range_label?: string | null
}

export interface PriceCalculationRequest {
  cabin_category_id: number
  guests: GuestPriceInput[]
}

export interface PriceCalculationResponse {
  cabin_category_id: number
  guests: GuestPriceResult[]
  total_cents: number
  total_display: string
}

// ----------------------------------------------------------------
// Add-on Services
// ----------------------------------------------------------------

export interface AddonService {
  id: number
  name_cn: string
  name_en?: string
  description?: string
  price_cents: number
  category?: string
}

// ----------------------------------------------------------------
// Guest (Traveller)
// ----------------------------------------------------------------

export interface GuestInfo {
  name_cn: string
  name_pinyin: string
  passport_number: string
  birth_date: string
  passport_expiry: string
  nationality?: string
  is_primary_booker: boolean
}

// ----------------------------------------------------------------
// Booking Order
// ----------------------------------------------------------------

export interface CruiseOrderRequest {
  sailing_id: number
  cabin_category_id: number
  guests: GuestInfo[]
  addon_ids: number[]
  emergency_contact: string
  emergency_phone: string
  agree_to_policy: boolean
}

export interface CruiseOrderResponse {
  order_id: number
  status: string
  total_cents: number
  total_display: string
}

// ----------------------------------------------------------------
// Check-In Document
// ----------------------------------------------------------------

export interface CheckInDocument {
  id: number
  cruise_ship_id: number
  file_url: string
  file_size_bytes: number
  version: number
  is_current: boolean
  created_at: string
}

// ----------------------------------------------------------------
// Ship Ticket
// ----------------------------------------------------------------

export interface ShipTicket {
  id: number
  order_id: number
  cabin_room_id?: number
  file_url: string
  file_size_bytes: number
  version: number
  is_current: boolean
  download_time: string | null
  created_at: string
}

// ----------------------------------------------------------------
// Search Filters
// ----------------------------------------------------------------

export interface CruiseSearchFilters {
  route_area?: string
  departure_port?: string
  date_from?: string
  date_to?: string
  duration_days?: number
  cruise_line_id?: number
  price_min?: number
  price_max?: number
  sort_by?: 'price_asc' | 'price_desc' | 'date_asc' | 'duration_asc'
  page?: number
  page_size?: number
}

export interface CruiseSearchResponse {
  items: SailingItem[]
  total: number
  page: number
  page_size: number
}

// ----------------------------------------------------------------
// Ship Detail (combined profile + params + facilities + sailings)
// ----------------------------------------------------------------

export interface CruiseFacility {
  id: number
  category_code: string
  name_cn: string
  name_en: string
  deck_location?: string
  max_capacity?: number
  charge_type: 'free' | 'paid' | 'included' | 'members_only'
  description_cn?: string
  images?: string[]
}

export interface ShipDetail extends CruiseShip {
  facilities: CruiseFacility[]
  upcoming_sailings: SailingItem[]
}

// ----------------------------------------------------------------
// Ship Config (check-in / ticket flags)
// ----------------------------------------------------------------

export interface ShipCheckInConfig {
  need_online_checkin: boolean
  need_manual_ticket: boolean
}
