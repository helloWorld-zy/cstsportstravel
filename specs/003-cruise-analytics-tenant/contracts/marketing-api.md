# Marketing Service API Contract

**Base Path**: `/api/v1/marketing`
**Service**: marketing-service
**Auth**: JWT Bearer Token

## Banner管理

### POST /banners
创建Banner

**Request Body**:
```json
{
  "position": "home_top",
  "title": "暑期邮轮特惠",
  "image_url": "https://...",
  "link_url": "/cruise?campaign=summer",
  "start_time": "2026-07-01T00:00:00+08:00",
  "end_time": "2026-08-31T23:59:59+08:00",
  "sort_order": 1
}
```

### GET /banners
获取Banner列表

**Query Params**: `position`, `status`, `page`, `page_size`

### PUT /banners/:id
更新Banner

### DELETE /banners/:id
删除Banner

### PUT /banners/sort
批量更新Banner排序

**Request Body**:
```json
{
  "items": [
    { "id": 1, "sort_order": 2 },
    { "id": 2, "sort_order": 1 }
  ]
}
```

## 推荐位管理

### POST /recommendations
创建推荐位

**Request Body**:
```json
{
  "type": "product",
  "name": "热门邮轮推荐",
  "target_ids": [1, 2, 3],
  "max_items": 6
}
```

**type枚举**: `product`(产品推荐), `category`(分类推荐), `activity`(活动推荐), `smart`(智能推荐)

### GET /recommendations
获取推荐位列表

### PUT /recommendations/:id
更新推荐位

## 专题活动页管理

### POST /campaign-pages
创建专题活动页

**Request Body**:
```json
{
  "name": "暑期邮轮嘉年华",
  "slug": "summer-cruise-2026",
  "components": [
    {
      "type": "banner",
      "order": 1,
      "props": {
        "image_url": "https://...",
        "title": "暑期邮轮嘉年华",
        "subtitle": "精选航线 限时特惠"
      }
    },
    {
      "type": "coupon_claim",
      "order": 2,
      "props": {
        "coupon_ids": [1, 2, 3],
        "layout": "horizontal"
      }
    },
    {
      "type": "product_list",
      "order": 3,
      "props": {
        "source": "manual",
        "product_ids": [10, 20, 30],
        "columns": 2,
        "show_price": true
      }
    },
    {
      "type": "countdown",
      "order": 4,
      "props": {
        "end_time": "2026-08-31T23:59:59+08:00",
        "title": "限时抢购倒计时"
      }
    },
    {
      "type": "rules",
      "order": 5,
      "props": {
        "content": "活动规则说明..."
      }
    },
    {
      "type": "share",
      "order": 6,
      "props": {
        "title": "分享给好友",
        "image_url": "https://..."
      }
    }
  ]
}
```

**Component Types**:
- `banner`: 顶部Banner（图片+标题+副标题）
- `coupon_claim`: 优惠券领取（关联优惠券ID列表）
- `product_list`: 产品列表（手动选择或智能推荐）
- `countdown`: 倒计时（配置结束时间）
- `rules`: 规则说明（富文本内容）
- `share`: 分享配置（标题+图片）

### GET /campaign-pages
获取专题页列表

**Query Params**: `status`, `page`, `page_size`

### GET /campaign-pages/:id
获取专题页详情（含组件配置）

### PUT /campaign-pages/:id
更新专题页（含组件配置）

### POST /campaign-pages/:id/publish
发布专题页

**Request Body**:
```json
{
  "publish_at": "2026-07-01T10:00:00+08:00"
}
```

**Response**:
```json
{
  "code": 0,
  "data": {
    "h5_url": "https://m.travel.com/campaign/summer-cruise-2026",
    "qr_code_url": "https://..."
  }
}
```

**Side Effects**:
- `publish_at` 为null时立即发布
- 非null时创建Asynq延迟任务，到达时间后自动发布
- 发布后生成H5链接和二维码

### POST /campaign-pages/:id/offline
下线专题页

### GET /campaign-pages/:id/preview
预览专题页（返回渲染后的HTML片段）

## C端接口

### GET /public/banners?position=home_top
获取C端Banner列表（公开接口，按展示时间和排序号返回active状态的Banner）

### GET /public/recommendations?type=smart&limit=8
获取C端推荐内容（公开接口）

### GET /public/campaign-pages/:slug
获取C端专题页（公开接口，返回组件配置JSON供前端渲染）

**Response**:
```json
{
  "code": 0,
  "data": {
    "name": "暑期邮轮嘉年华",
    "components": [...],
    "seo": {
      "title": "暑期邮轮嘉年华 - 限时特惠",
      "description": "...",
      "image": "https://..."
    }
  }
}
```

**Error**: 专题页未发布或已下线时返回 `404`
