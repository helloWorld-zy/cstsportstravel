# Cruise Service API Contract

**Base Path**: `/api/v1/cruise`
**Service**: cruise-service
**Auth**: JWT Bearer Token (tenant_id from token claims)

## 邮轮公司管理

### POST /cruise-lines
创建邮轮公司

**Request Body**:
```json
{
  "name_cn": "皇家加勒比国际邮轮",
  "name_en": "Royal Caribbean International",
  "brand_color": "#0055A4",
  "logo_url": "https://...",
  "parent_id": null,
  "imo_number": "IMO 1234567",
  "customer_service_phone": "400-xxx-xxxx",
  "customer_service_email": "service@rccl.com"
}
```

**Response**: `201 Created`
```json
{
  "code": 0,
  "message": "success",
  "data": { "id": 1 },
  "trace_id": "abc123"
}
```

### GET /cruise-lines
获取邮轮公司列表

**Query Params**: `page`, `page_size`, `status`, `keyword`
**Response**: 分页列表，包含 `id`, `name_cn`, `name_en`, `brand_color`, `logo_url`, `status`

### PUT /cruise-lines/:id
更新邮轮公司

### DELETE /cruise-lines/:id
停用邮轮公司（软删除，status=disabled）

## 邮轮船只管理

### POST /cruise-ships
创建邮轮船只

**Request Body**:
```json
{
  "cruise_line_id": 1,
  "name_cn": "海洋光谱号",
  "name_en": "Spectrum of the Seas",
  "gross_tonnage": 168666,
  "passenger_capacity": 5622,
  "crew_count": 1551,
  "cabin_count": 2137,
  "maiden_year": 2019,
  "deck_count": 16,
  "length_meters": 347.1,
  "speed_knots": 22,
  "port_of_registry": "Nassau",
  "need_online_checkin": true,
  "need_manual_ticket": true
}
```

### GET /cruise-ships
获取船只列表（按公司/状态筛选）

### PUT /cruise-ships/:id
更新船只信息

### PUT /cruise-ships/:id/checkin-config
配置值船选项

**Request Body**:
```json
{
  "need_online_checkin": true,
  "need_manual_ticket": true
}
```

### PUT /cruise-ships/:id/profile
更新船舶Profile展示内容（独立于基础参数CRUD）

**Request Body**:
```json
{
  "hero_media": {
    "images": [
      "https://cdn.example.com/ship/ideal/hero1.jpg",
      "https://cdn.example.com/ship/ideal/hero2.jpg",
      "https://cdn.example.com/ship/ideal/hero3.jpg"
    ],
    "video_url": "https://cdn.example.com/ship/ideal/promo.mp4"
  },
  "promo_headline": "开启您的海上理想之旅",
  "promo_subheadline": "理想号邮轮，畅享海上梦想之旅",
  "company_background": "<p>成真邮轮（香港）2023年成立，是中国最大民营邮轮公司。旗下7.75万吨梦想号可载2200人，2025年购入的10.5万吨理想号前身为歌诗达命运女神号，船内以意大利风景为灵感打造艺术化空间。</p>",
  "highlights": [
    {"icon": "cabin", "label": "奢华客房", "value": "1358间客房，含464间带阳台房及58间豪华套房"},
    {"icon": "dining", "label": "环球美食", "value": "4个主题餐厅与11个特色酒吧，尽享世界风味"},
    {"icon": "fitness", "label": "活力运动", "value": "1300㎡健身中心、室外慢跑道及综合运动场"},
    {"icon": "entertainment", "label": "缤纷娱乐", "value": "泳池、滑水道、剧场、赌场等，日夜精彩不停"}
  ],
  "deck_plan_url": "https://cdn.example.com/ship/ideal/deck_plan.jpg"
}
```

**Response**: `200 OK`
```json
{
  "code": 0,
  "message": "success",
  "data": null,
  "trace_id": "abc123"
}
```

## 航次管理

### POST /sailings
创建航次

**Request Body**:
```json
{
  "cruise_ship_id": 1,
  "sailing_number": "DA20260301",
  "route_name": "5晚冲绳航线",
  "departure_date": "2026-09-01",
  "return_date": "2026-09-06",
  "departure_port": "上海",
  "arrival_port": "上海",
  "route_map_url": "https://...",
  "ports_of_call": [
    {
      "port_order": 1,
      "port_name": "上海吴淞口",
      "country": "中国",
      "arrival_time": "2026-09-01T14:00:00+08:00",
      "departure_time": "2026-09-01T18:00:00+08:00",
      "stop_type": "port_day"
    },
    {
      "port_order": 2,
      "port_name": "海上航行",
      "country": "",
      "arrival_time": "2026-09-02T00:00:00+00:00",
      "departure_time": "2026-09-02T23:59:00+00:00",
      "stop_type": "sea_day"
    }
  ]
}
```

### GET /sailings
获取航次列表

**Query Params**: `cruise_ship_id`, `status`, `departure_date_from`, `departure_date_to`, `page`, `page_size`

### GET /sailings/:id
获取航次详情（含停靠港口、舱房价格、库存）

### POST /sailings/from-template
从模板批量生成航次

## 舱房管理

### POST /cabin-categories
创建舱房类型

### GET /cabin-categories
获取船只的舱房类型列表

### PUT /cabin-categories/:id
更新舱房类型

### POST /cabin-rooms/import
批量导入舱房房号（Excel上传）

### PUT /cabin-prices
配置舱房价格（按航次×舱房类型×客人序位，各序位价格手动设置）

**Request Body**:
```json
{
  "sailing_id": 1,
  "cabin_category_id": 1,
  "prices": [
    { "guest_ordinal": 1, "price_cents": 500000, "tax_cents": 50000, "service_fee_cents": 20000 },
    { "guest_ordinal": 2, "price_cents": 500000, "tax_cents": 50000, "service_fee_cents": 20000 },
    { "guest_ordinal": 3, "price_cents": 300000, "tax_cents": 30000, "service_fee_cents": 12000 },
    { "guest_ordinal": 4, "price_cents": 300000, "tax_cents": 30000, "service_fee_cents": 12000 }
  ],
  "age_range_prices": [
    {
      "guest_ordinal": 2,
      "ranges": [
        { "age_min": 0, "age_max": 2, "price_cents": 50000, "tax_cents": 50000, "service_fee_cents": 0, "label": "婴儿" },
        { "age_min": 3, "age_max": 11, "price_cents": 250000, "tax_cents": 25000, "service_fee_cents": 10000, "label": "儿童" }
      ]
    },
    {
      "guest_ordinal": 3,
      "ranges": [
        { "age_min": 0, "age_max": 2, "price_cents": 50000, "tax_cents": 50000, "service_fee_cents": 0, "label": "婴儿" },
        { "age_min": 3, "age_max": 11, "price_cents": 150000, "tax_cents": 15000, "service_fee_cents": 6000, "label": "儿童" }
      ]
    }
  ]
}
```

> `age_range_prices` 为可选字段，仅在船方做促销活动时需要配置。未配置时各年龄段价格与 `prices` 中的默认价格相同。

### GET /cabin-prices?sailing_id=X&cabin_category_id=Y
获取舱房价格（含各序位价格和可选年龄段差异化定价）

## 值船文档管理

### POST /checkin-documents
上传值船流程说明文档

**Request**: `multipart/form-data`，字段 `file`（PDF，≤20MB），`cruise_ship_id`

### GET /checkin-documents
获取值船文档列表

### GET /checkin-documents/:id/versions
获取文档版本历史

## 船票管理

### POST /ship-tickets
单条上传船票

**Request**: `multipart/form-data`，字段 `file`（PDF，≤10MB），`order_id`

### POST /ship-tickets/batch
批量上传船票（ZIP打包）

**Request**: `multipart/form-data`，字段 `file`（ZIP），`sailing_id`

### GET /ship-tickets/pending?sailing_id=X
获取待上传船票的订单列表

## 值船提醒

### POST /checkin-reminders/trigger
手动触发值船提醒

**Request Body**:
```json
{
  "order_ids": [1, 2, 3],
  "reminder_type": "instant"
}
```

### GET /checkin-reminders?sailing_id=X
获取值船提醒记录

## C端搜索与浏览

### GET /search
邮轮产品搜索

**Query Params**: `route_area`, `departure_port`, `date_from`, `date_to`, `duration_days`, `cruise_line_id`, `price_min`, `price_max`, `sort_by`, `page`, `page_size`

**Response**: 航次列表，每条含航线地图、船只名称、出发日期、天数、起价、促销标签

### GET /calendar?sailing_id=X
获取航次日历视图

**Response**: 日期→{起价, 库存状态}映射

### GET /ships/:id
获取邮轮详情（展示字段+参数+设施+航次列表）

**Response**:
```json
{
  "code": 0,
  "data": {
    "id": 1,
    "name_cn": "理想号",
    "name_en": "Ideal",
    "gross_tonnage": 105000,
    "passenger_capacity": 3400,
    "crew_count": 1200,
    "cabin_count": 1358,
    "maiden_year": 2004,
    "deck_count": 14,
    "length_meters": 294.0,
    "speed_knots": 22.0,
    "hero_media": {
      "images": ["https://..."],
      "video_url": "https://..."
    },
    "promo_headline": "开启您的海上理想之旅",
    "promo_subheadline": "理想号邮轮，畅享海上梦想之旅",
    "company_background": "<p>成真邮轮（香港）2023年成立...</p>",
    "highlights": [
      {"icon": "cabin", "label": "奢华客房", "value": "1358间客房，含464间带阳台房及58间豪华套房"},
      {"icon": "dining", "label": "环球美食", "value": "4个主题餐厅与11个特色酒吧"}
    ],
    "deck_plan_url": "https://...",
    "facilities": [
      {"category_code": "DIN", "name_cn": "Ristorante Portofino", "name_en": "Ristorante Portofino", "deck_location": "3-4层", "max_capacity": 1084, "charge_type": "free"}
    ],
    "upcoming_sailings": [...]
  },
  "trace_id": "abc123"
}
```

### GET /sailings/:id/cabin-comparison
获取舱房类型对比数据

**Response**: 按主类型分组的子类型对比数据（面积/窗户/床型/容纳人数/设施/起价）
```json
{
  "code": 0,
  "data": {
    "categories": [
      {
        "code": "INT",
        "name_cn": "内舱房",
        "sub_types": [
          {"sub_type_code": "IC", "name_cn": "标准内舱房", "area_sqm": 15, "max_occupancy": 4, "view_type": "none", "bed_config": {...}, "facilities": [...], "price_from_cents": 300000},
          {"sub_type_code": "IP", "name_cn": "高级内舱房", "area_sqm": 15, "max_occupancy": 4, "view_type": "none", "bed_config": {...}, "facilities": [...], "price_from_cents": 350000}
        ]
      },
      {
        "code": "BAL",
        "name_cn": "阳台房",
        "sub_types": [
          {"sub_type_code": "BC", "name_cn": "标准全景阳台房", "area_sqm": 21, "max_occupancy": 4, "view_type": "balcony", ...},
          {"sub_type_code": "BP", "name_cn": "高级全景阳台房", "area_sqm": 21, "max_occupancy": 4, "view_type": "balcony", ...}
        ]
      }
    ]
  },
  "trace_id": "abc123"
}
```

### POST /sailings/:id/calculate-price
实时计算舱房价格

**Request Body**:
```json
{
  "cabin_category_id": 1,
  "guests": [
    { "ordinal": 1 },
    { "ordinal": 2, "age": 35 },
    { "ordinal": 3, "age": 8 }
  ]
}
```

> `age` 字段为可选，仅在启用了年龄段差异化定价时需要传入。未传入时使用该序位的默认价格。

**Response**:
```json
{
  "code": 0,
  "data": {
    "cabin_category_id": 1,
    "guests": [
      { "ordinal": 1, "price_cents": 500000, "tax_cents": 50000, "service_fee_cents": 20000 },
      { "ordinal": 2, "price_cents": 500000, "tax_cents": 50000, "service_fee_cents": 20000, "age_range_label": null },
      { "ordinal": 3, "price_cents": 150000, "tax_cents": 15000, "service_fee_cents": 6000, "age_range_label": "儿童" }
    ],
    "total_cents": 835000,
    "total_display": "¥8,350.00"
  },
  "trace_id": "abc123"
}
```

## 设施管理

### POST /facilities
创建邮轮设施

### GET /facilities?cruise_ship_id=X&category_code=DIN
获取设施列表（按分类筛选）

### PUT /facilities/:id
更新设施信息
