# Quickstart Validation Guide: 二期 — 邮轮游 + 数据分析 + 多租户 + 营销增强

**Date**: 2026-07-04
**Spec**: [spec.md](spec.md)
**Data Model**: [data-model.md](data-model.md)
**API Contracts**: [contracts/](contracts/)

## 前置条件

1. PostgreSQL 17.x 运行中，已创建 `cruise` schema
2. Redis/Memurai 7.2+ 运行中
3. Meilisearch 1.19+ 运行中
4. NATS 2.11+ 运行中
5. Consul 1.22+ 运行中
6. Go 1.26+ 已安装
7. Node.js 20+ 已安装（前端开发）

## 验证场景

### V1: 邮轮产品管理全流程

**目标**: 验证运营人员可以完成邮轮产品创建→航次配置→舱房管理→值船文档上传全流程

**步骤**:
```bash
# 1. 创建邮轮公司
curl -X POST http://localhost:8080/api/v1/cruise/cruise-lines \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name_cn":"皇家加勒比","name_en":"Royal Caribbean","brand_color":"#0055A4"}'

# 2. 创建船只
curl -X POST http://localhost:8080/api/v1/cruise/cruise-ships \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"cruise_line_id":1,"name_cn":"海洋光谱号","gross_tonnage":168666,"passenger_capacity":5622,"need_online_checkin":true,"need_manual_ticket":true}'

# 3. 创建航次（含停靠港口）
curl -X POST http://localhost:8080/api/v1/cruise/sailings \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"cruise_ship_id":1,"sailing_number":"DA20260901","route_name":"5晚冲绳航线","departure_date":"2026-09-01","return_date":"2026-09-06","ports_of_call":[...]}'

# 4. 配置舱房类型和价格
curl -X POST http://localhost:8080/api/v1/cruise/cabin-categories \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"cruise_ship_id":1,"code":"BAL","name_cn":"阳台房","min_area_sqm":19,"max_area_sqm":25,"max_occupancy":4}'

curl -X PUT http://localhost:8080/api/v1/cruise/cabin-prices \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"sailing_id":1,"cabin_category_id":1,"prices":[{"guest_ordinal":1,"price_cents":500000,"tax_cents":50000,"service_fee_cents":20000},{"guest_ordinal":2,"price_cents":500000,"tax_cents":50000,"service_fee_cents":20000},{"guest_ordinal":3,"price_cents":300000,"tax_cents":30000,"service_fee_cents":12000},{"guest_ordinal":4,"price_cents":300000,"tax_cents":30000,"service_fee_cents":12000}]}'

# 5. 上传值船文档
curl -X POST http://localhost:8080/api/v1/cruise/checkin-documents \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@checkin-guide.pdf" \
  -F "cruise_ship_id=1"
```

**预期结果**: 所有API返回201/200，数据可通过GET接口查询到

### V2: 邮轮C端搜索与预订

**目标**: 验证消费者可以搜索→筛选→查看详情→计算价格→预订

**步骤**:
```bash
# 1. 搜索邮轮产品
curl "http://localhost:8080/api/v1/cruise/search?route_area=东北亚&departure_port=上海&date_from=2026-09-01&date_to=2026-09-30"

# 2. 获取航次详情（含舱房对比）
curl "http://localhost:8080/api/v1/cruise/sailings/1/cabin-comparison"

# 3. 实时计算价格（3人入住阳台房）
curl -X POST "http://localhost:8080/api/v1/cruise/sailings/1/calculate-price" \
  -H "Content-Type: application/json" \
  -d '{"cabin_category_id":1,"guests":[{"ordinal":1},{"ordinal":2,"age":35},{"ordinal":3,"age":8}]}'
```

**预期结果**:
- 搜索返回符合条件的航次列表
- 舱房对比返回四种类型的面积/设施/价格数据
- 价格计算返回各序位独立配置的价格，总价正确

### V3: 值船提醒三节点

**目标**: 验证值船提醒在三个节点正确触发，跳过逻辑生效

**步骤**:
```bash
# 1. 模拟运营人员分配舱房号
curl -X PUT "http://localhost:8080/api/v1/cruise/cabin-rooms/1" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"order_id":100}'

# 2. 检查即时提醒是否发送
curl "http://localhost:8080/api/v1/cruise/checkin-reminders?order_id=100"
# 预期: reminder_type=instant, status=sent

# 3. 模拟用户下载船票
curl -X POST "http://localhost:8080/api/v1/cruise/ship-tickets" \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@ticket.pdf" \
  -F "order_id=100"

# 4. 检查后续提醒是否被跳过
# 预期: day30和day7的reminder记录status=skipped, skip_reason=ticket_downloaded
```

### V4: 多租户RLS数据隔离

**目标**: 验证不同租户的数据严格隔离，跨租户查询返回空结果

**步骤**:
```bash
# 1. 创建两个租户
curl -X POST "http://localhost:8080/api/v1/platform/tenants" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{"name":"租户A","code":"TENANT_A","plan_type":"basic",...}'

curl -X POST "http://localhost:8080/api/v1/platform/tenants" \
  -d '{"name":"租户B","code":"TENANT_B","plan_type":"basic",...}'

# 2. 租户A创建邮轮公司
curl -X POST "http://localhost:8080/api/v1/cruise/cruise-lines" \
  -H "Authorization: Bearer $TENANT_A_TOKEN" \
  -d '{"name_cn":"A的邮轮公司",...}'

# 3. 租户B查询邮轮公司列表
curl "http://localhost:8080/api/v1/cruise/cruise-lines" \
  -H "Authorization: Bearer $TENANT_B_TOKEN"

# 预期: 返回空列表，看不到租户A的数据

# 4. 验证数据库层RLS
psql -c "SET app.current_tenant = '2'; SELECT * FROM cruise_line;"
# 预期: 返回空（租户B看不到租户A的数据）
```

### V5: 资源配额校验

**目标**: 验证配额校验在关键操作节点生效，超限时正确拦截

**步骤**:
```bash
# 1. 设置基础版租户产品数量配额为2
curl -X PUT "http://localhost:8080/api/v1/platform/tenants/1/quotas/product_count" \
  -d '{"max_value":2}'

# 2. 创建第1个产品 → 成功
# 3. 创建第2个产品 → 成功
# 4. 创建第3个产品 → 失败，返回配额超限错误
curl -X POST "http://localhost:8080/api/v1/cruise/cruise-lines" \
  -H "Authorization: Bearer $TENANT_TOKEN" \
  -d '{"name_cn":"第3个邮轮公司",...}'
# 预期: 403 Forbidden, "产品数量已达配额上限，请升级套餐"
```

### V6: 数据分析看板

**目标**: 验证销售看板和RFM分析数据正确

**步骤**:
```bash
# 1. 获取销售看板
curl "http://localhost:8080/api/v1/analytics/sales/dashboard?date_from=2026-07-01&date_to=2026-07-31&granularity=day"

# 2. 获取转化率漏斗
curl "http://localhost:8080/api/v1/analytics/funnel?date_from=2026-07-01&date_to=2026-07-31"

# 3. 获取RFM分析
curl "http://localhost:8080/api/v1/analytics/users/rfm"

# 4. 导出报表
curl -X POST "http://localhost:8080/api/v1/analytics/export" \
  -d '{"report_type":"sales","date_from":"2026-07-01","date_to":"2026-07-31","format":"xlsx"}'
```

**预期结果**: 返回正确的聚合数据，导出返回task_id

### V7: 营销增强（Banner+专题页）

**目标**: 验证Banner管理和专题活动页创建→发布→C端访问

**步骤**:
```bash
# 1. 创建Banner
curl -X POST "http://localhost:8080/api/v1/marketing/banners" \
  -d '{"position":"home_top","title":"暑期特惠","image_url":"https://...","sort_order":1}'

# 2. 创建专题活动页
curl -X POST "http://localhost:8080/api/v1/marketing/campaign-pages" \
  -d '{"name":"暑期邮轮嘉年华","components":[{"type":"banner","order":1,"props":{...}}]}'

# 3. 发布专题页
curl -X POST "http://localhost:8080/api/v1/marketing/campaign-pages/1/publish"

# 4. C端访问专题页
curl "http://localhost:8080/api/v1/marketing/public/campaign-pages/summer-cruise-2026"
# 预期: 返回组件配置JSON
```

### V8: 等保三级合规检查

**目标**: 验证安全控制符合等保三级要求

**检查项**:
```bash
# 1. TLS 1.3
openssl s_client -connect localhost:443 -tls1_3

# 2. JWT RS256签名
curl -H "Authorization: Bearer invalid_token" http://localhost:8080/api/v1/cruise/cruise-lines
# 预期: 401 Unauthorized

# 3. RBAC权限控制
curl -H "Authorization: Bearer $USER_TOKEN" http://localhost:8080/api/v1/platform/tenants
# 预期: 403 Forbidden（普通用户无权访问）

# 4. 审计日志
curl "http://localhost:8080/api/v1/platform/tenants/1/audit-logs"
# 预期: 返回所有状态变更和配置变更记录

# 5. 敏感字段加密
psql -c "SELECT api_key_encrypted FROM tenant_payment_config WHERE tenant_id=1;"
# 预期: 返回AES-256-GCM加密后的密文，非明文
```

## 验证清单

| 编号 | 场景 | 预期 | 实际 | 状态 |
|------|------|------|------|------|
| V1 | 邮轮产品管理全流程 | CRUD正常，数据持久化 | | |
| V2 | C端搜索与预订 | 搜索/价格计算正确 | | |
| V3 | 值船提醒三节点 | 即时发送，已下载跳过 | | |
| V4 | 多租户RLS隔离 | 跨租户查询返回空 | | |
| V5 | 资源配额校验 | 超限拦截 | | |
| V6 | 数据分析看板 | 聚合数据正确 | | |
| V7 | 营销增强 | Banner/专题页CRUD正常 | | |
| V8 | 等保三级合规 | 安全控制生效 | | |
