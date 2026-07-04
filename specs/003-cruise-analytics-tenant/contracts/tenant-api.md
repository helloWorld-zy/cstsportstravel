# Tenant Management API Contract

**Base Path**: `/api/v1/platform/tenants`
**Service**: platform/tenant
**Auth**: JWT Bearer Token + RBAC (系统管理员角色)

## 租户生命周期管理

### POST /tenants
创建租户

**Request Body**:
```json
{
  "name": "星辰旅行社",
  "code": "STAR_TRAVEL",
  "industry": "旅游",
  "contact_name": "张三",
  "contact_phone": "13800138000",
  "contact_email": "zhangsan@startravel.com",
  "plan_type": "standard",
  "domain": "star.travel-platform.com",
  "effective_from": "2026-07-01",
  "effective_until": "2027-06-30"
}
```

**Response**: `201 Created`
```json
{
  "code": 0,
  "data": {
    "id": 1,
    "status": "initializing",
    "estimated_ready_at": "2026-07-01T10:05:00Z"
  },
  "trace_id": "abc123"
}
```

**Side Effects**:
1. 创建租户级数据库Schema（shared模式）或分配独立实例（dedicated模式）
2. 初始化Redis Key前缀命名空间
3. 生成租户级JWT签名密钥对
4. 创建默认管理员账号并发送激活邮件
5. 初始化资源配额（按plan_type）

### GET /tenants
获取租户列表

**Query Params**: `status`, `plan_type`, `keyword`, `page`, `page_size`

### GET /tenants/:id
获取租户详情（含配额使用情况、品牌配置、支付配置摘要）

### PUT /tenants/:id
更新租户基础信息

### POST /tenants/:id/status
变更租户状态

**Request Body**:
```json
{
  "action": "suspend",
  "reason": "违规操作"
}
```

**Status Transitions**:
- `initializing` → `active` (自动，初始化完成)
- `active` → `expired` (自动，到期未续费)
- `active` → `suspended` (手动，需7天申诉期)
- `active` → `cancelled` (手动，需7天申诉期+90天冷冻期)
- `expired` → `active` (续费后)
- `suspended` → `active` (解冻)
- `cancelled` → 终态（不可逆）

### POST /tenants/:id/renew
续租

**Request Body**:
```json
{
  "effective_until": "2028-06-30",
  "plan_type": "enterprise"
}
```

## 资源配额管理

### GET /tenants/:id/quotas
获取租户资源配额使用情况

**Response**:
```json
{
  "code": 0,
  "data": {
    "quotas": [
      { "type": "product_count", "max": 1000, "current": 350, "percentage": 35, "warn_at": 80 },
      { "type": "supplier_count", "max": 50, "current": 12, "percentage": 24, "warn_at": 80 },
      { "type": "storage_mb", "max": 51200, "current": 18432, "percentage": 36, "warn_at": 80 },
      { "type": "admin_concurrent", "max": 20, "current": 5, "percentage": 25, "warn_at": 80 },
      { "type": "monthly_orders", "max": 20000, "current": 4500, "percentage": 22, "warn_at": 80 },
      { "type": "api_qps", "max": 500, "current": 120, "percentage": 24, "warn_at": 80 },
      { "type": "domain_count", "max": 3, "current": 1, "percentage": 33, "warn_at": 80 }
    ]
  }
}
```

### PUT /tenants/:id/quotas/:type
调整租户配额

**Request Body**:
```json
{
  "max_value": 2000,
  "reason": "业务增长需要"
}
```

## 品牌配置

### GET /tenants/:id/brand
获取租户品牌配置

### PUT /tenants/:id/brand
更新租户品牌配置

**Request Body**:
```json
{
  "logo_url": "https://...",
  "primary_color": "#FF6600",
  "secondary_color": "#3366CC",
  "button_border_radius": 8,
  "font_family": "PingFang SC",
  "banner_config": {
    "items": [
      { "image_url": "https://...", "title": "暑期特惠", "link_url": "/campaign/summer", "sort_order": 1 }
    ]
  },
  "recommendation_config": {
    "type": "smart",
    "max_items": 8
  },
  "footer_config": {
    "company_name": "星辰旅行社",
    "icp_number": "京ICP备xxxxx号",
    "phone": "400-xxx-xxxx"
  }
}
```

**Side Effects**: 发布NATS消息 `tenant.brand.updated`，触发C端缓存刷新，30秒内生效

## 支付配置

### GET /tenants/:id/payment-configs
获取租户支付配置列表

**Response**: 敏感字段（api_key）显示掩码 `sk-1234****5678`

### PUT /tenants/:id/payment-configs/:channel
更新租户支付渠道配置

**Request Body**:
```json
{
  "is_enabled": true,
  "merchant_id": "1234567890",
  "api_key": "sk-1234567890abcdef",
  "app_id": "wx1234567890",
  "settlement_account": "6222xxxxxx"
}
```

**Side Effects**: api_key使用AES-256-GCM加密存储，配置变更需平台运营审核后生效

### POST /tenants/:id/payment-configs/:channel/review
审核支付配置变更

**Request Body**:
```json
{
  "action": "approve",
  "comment": "审核通过"
}
```

## 域名配置

### PUT /tenants/:id/domain
更新租户域名配置

**Request Body**:
```json
{
  "domain": "custom.startravel.com",
  "ssl_auto_renew": true
}
```

**Side Effects**: 自动申请SSL证书，域名唯一性校验，需平台运营审核

## 审计日志

### GET /tenants/:id/audit-logs
获取租户操作审计日志

**Query Params**: `action_type`, `date_from`, `date_to`, `page`, `page_size`

**Response**: 审计日志列表，含变更前状态、变更后状态、操作人、操作时间、变更原因

## 租户管理员接口（租户管理员角色）

### GET /tenant/brand
获取当前租户品牌配置（租户管理员）

### PUT /tenant/brand
更新当前租户品牌配置（租户管理员）

### GET /tenant/payment-configs
获取当前租户支付配置（租户管理员）

### PUT /tenant/payment-configs/:channel
更新当前租户支付渠道配置（租户管理员，提交后需审核）

### GET /tenant/quotas
获取当前租户配额使用情况（租户管理员）

### GET /tenant/audit-logs
获取当前租户审计日志（租户管理员）
