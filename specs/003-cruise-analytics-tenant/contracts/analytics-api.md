# Analytics Service API Contract

**Base Path**: `/api/v1/analytics`
**Service**: marketing-service (analytics module)
**Auth**: JWT Bearer Token + RBAC (运营人员/财务人员角色)
**Data Freshness**: 核心指标准实时(5min), 明细报表T+1

## 销售数据看板

### GET /analytics/sales/dashboard
获取销售数据看板

**Query Params**: `date_from`, `date_to`, `product_type`, `destination_id`, `supplier_id`, `granularity`(day/week/month/quarter)

**Response**:
```json
{
  "code": 0,
  "data": {
    "summary": {
      "order_count": 1250,
      "gmv_cents": 125000000,
      "paid_gmv_cents": 118000000,
      "refund_amount_cents": 5000000,
      "refund_rate": 0.04,
      "avg_order_cents": 94400
    },
    "trend": [
      { "date": "2026-07-01", "order_count": 42, "gmv_cents": 4200000 },
      { "date": "2026-07-02", "order_count": 38, "gmv_cents": 3800000 }
    ],
    "by_product_type": [
      { "product_type": "domestic_group", "order_count": 800, "gmv_cents": 60000000 },
      { "product_type": "outbound_group", "order_count": 300, "gmv_cents": 45000000 },
      { "product_type": "cruise", "order_count": 150, "gmv_cents": 20000000 }
    ]
  },
  "trace_id": "abc123"
}
```

### GET /analytics/sales/hot-products
热销/滞销产品分析

**Query Params**: `days`(默认30), `limit`(默认10)

**Response**: 产品排名列表，含销量、转化率、退款率、综合评分

## 转化率漏斗

### GET /analytics/funnel
获取转化率漏斗数据

**Query Params**: `date_from`, `date_to`, `channel`, `product_type`

**Response**:
```json
{
  "code": 0,
  "data": {
    "stages": [
      { "name": "曝光", "count": 100000, "rate": 1.0 },
      { "name": "点击", "count": 30000, "rate": 0.3 },
      { "name": "浏览详情", "count": 15000, "rate": 0.5 },
      { "name": "下单", "count": 3000, "rate": 0.2 },
      { "name": "支付", "count": 2500, "rate": 0.833 },
      { "name": "完成出行", "count": 2400, "rate": 0.96 }
    ]
  }
}
```

## 渠道流量分析

### GET /analytics/channels
获取渠道流量分析

**Query Params**: `date_from`, `date_to`

## 用户数据看板

### GET /analytics/users/dashboard
获取用户数据看板

**Response**: 注册量、DAU/MAU、复购率、用户画像分布

### GET /analytics/users/rfm
获取RFM用户分层分析

**Response**:
```json
{
  "code": 0,
  "data": {
    "segments": [
      { "segment": "high_value", "user_count": 500, "percentage": 0.15, "avg_recency_days": 12, "avg_frequency": 5.2, "avg_monetary_cents": 2500000 },
      { "segment": "medium_value", "user_count": 1200, "percentage": 0.35, "avg_recency_days": 35, "avg_frequency": 2.1, "avg_monetary_cents": 800000 },
      { "segment": "low_value", "user_count": 1700, "percentage": 0.50, "avg_recency_days": 90, "avg_frequency": 0.8, "avg_monetary_cents": 200000 }
    ],
    "matrix": [
      { "r_score": 5, "f_score": 5, "m_score": 5, "count": 120 },
      { "r_score": 5, "f_score": 4, "m_score": 4, "count": 200 }
    ]
  }
}
```

### GET /analytics/users/retention
获取用户留存分析

**Query Params**: `cohort_date_from`, `cohort_date_to`, `retention_days`(1/7/30)

## 财务报表

### GET /analytics/finance/revenue-report
获取营收报表

**Query Params**: `date_from`, `date_to`, `report_type`(daily/monthly/yearly)

**Response**: 收入明细、月度趋势（同比环比）、优惠成本、佣金统计

### GET /analytics/finance/gross-profit
获取毛利分析

**Query Params**: `date_from`, `date_to`, `dimension`(product_type/supplier/channel)

### GET /analytics/finance/refund-analysis
获取退改分析

**Query Params**: `date_from`, `date_to`

**Response**: 退改率、退改金额、退改原因分布、退改提前期

### GET /analytics/suppliers/performance
获取供应商绩效

**Query Params**: `date_from`, `date_to`

## 报表导出

### POST /analytics/export
导出报表

**Request Body**:
```json
{
  "report_type": "sales",
  "date_from": "2026-07-01",
  "date_to": "2026-07-31",
  "format": "xlsx",
  "filters": { "product_type": "cruise" }
}
```

**Response**: `202 Accepted`，返回 `task_id`，异步生成后通过站内信通知下载
