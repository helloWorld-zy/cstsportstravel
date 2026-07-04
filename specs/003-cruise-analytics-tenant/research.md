# Research: 二期 — 邮轮游 + 数据分析 + 多租户 + 营销增强

**Date**: 2026-07-04
**Spec**: [spec.md](spec.md)

## R1: 邮轮舱房按人计价模型

**Decision**: 采用按人独立手动定价模型。第1/2/3/4人价格均由运营人员在后台手动设置（按航次×舱房类型×客人序位），各序位价格独立，不使用预设折扣比例或公式。可选支持为第2/3/4人配置按年龄段差异化价格（通过 `cabin_price_age_range` 表），用于船方促销活动场景。

**Rationale**: 邮轮行业舱房定价方式多样，不同船方、不同航次的定价策略差异较大。采用手动设置价格的方式可以灵活适配各种定价场景，避免预设折扣比例无法覆盖实际需求的问题。按年龄段差异化定价作为可选功能，仅在船方做促销活动时启用（如"儿童半价""婴儿仅收税费"），正常情况下所有年龄段价格相同。

**Alternatives considered**:
- 按间计价：不符合邮轮行业惯例，无法体现按人计价
- 固定折扣比例（原方案）：无法适应不同航次/舱房的差异化定价需求，且预设比例往往与实际不符
- 按人统一价格：失去不同序位的定价灵活性

**Implementation notes**:
- `cabin_price` 表存储 `sailing_id + cabin_category_id + guest_ordinal (1/2/3/4)` 的四行价格记录，每行价格由运营人员手动输入
- `cabin_price_age_range` 表（可选）存储第2/3/4人的年龄段差异化价格，用于船方促销活动
- 前端实时计算总价：`sum(guest_price[i]) + tax + service_fee`（如启用年龄段定价，则按出游人年龄匹配对应档位）

## R2: 值船流程三个节点的通知机制

**Decision**: 采用NATS JetStream持久化消息 + Asynq延迟任务的组合方案，三个节点分别在舱房号分配后即时、出发前30天、出发前7天触发。

**Rationale**: 值船提醒是邮轮业务特有的关键用户触达点。PRD §6.1.7明确定义了三个时间节点和跳过逻辑（已下载船票/已完成值船）。

**Alternatives considered**:
- 纯定时任务轮询：延迟高，资源浪费
- 纯NATS消息：不支持精确的未来时间触发
- Cron定时扫描：不适合大量个性化时间点

**Implementation notes**:
- 舱房号分配后：NATS发布 `cabin.assigned` 事件，marketing-service订阅后即时发送通知
- 出发前30天/7天：Asynq延迟任务，任务payload包含 `order_id + reminder_type`
- 跳过逻辑：任务执行前查询 `ship_ticket.download_time IS NOT NULL` 或 `check_in_status = 'completed'`
- 通知渠道：短信 + 站内信双通道，模板按邮轮/航次维度可配置

## R3: 多租户RLS策略实现

**Decision**: 使用PostgreSQL原生RLS + GORM Scope自动注入 + 连接池Hook三重保障。

**Rationale**: PRD §9.2.1和§12.3.2明确定义了RLS策略SQL和应用层注入机制。PostgreSQL原生RLS提供数据库层安全兜底，即使应用代码遗漏租户条件也无法跨租户访问。

**Alternatives considered**:
- 纯应用层过滤：无数据库层安全兜底，代码遗漏即泄露
- Schema级隔离：每个租户一个Schema，管理复杂度高
- 独立数据库实例：成本高，仅适用于大客户

**Implementation notes**:
```sql
-- 为每张业务表启用RLS
ALTER TABLE {table} ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON {table}
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);
```

- GORM Scope: `func TenantScope(tenantID int64) func(db *gorm.DB) *gorm.DB` 自动注入 `WHERE tenant_id = ?`
- 连接池Hook: `database/sql` 的 `Connector` 包装器，在 `Connect()` 时执行 `SET LOCAL app.current_tenant`
- 连接归还时自动 `RESET app.current_tenant`，防止连接池复用泄露
- 超级管理员通过 `bypass_rls` 属性绕过RLS（平台级运营分析场景）

## R4: 数据分析准实时指标实现

**Decision**: 采用NATS事件驱动 + Redis准实时聚合 + 批处理T+1的双层架构，核心指标5分钟延迟，明细报表T+1。

**Rationale**: PRD §6.6定义了四维报表（销售/运营/用户/财务），核心指标需准实时（5-15分钟延迟），明细数据T+1更新。

**Alternatives considered**:
- 纯定时ETL：延迟高（小时级），无法满足准实时需求
- 流式计算（Flink）：运维复杂度高，Windows兼容性差
- 纯数据库查询：大表聚合性能差，影响业务库

**Implementation notes**:
- 事件源：订单/支付/退款状态变更通过NATS发布事件
- 准实时层：NATS → 聚合服务 → Redis Hash（`analytics:sales:{date}` 存储当日累计指标）
- 明细层：每日凌晨T+1批处理，从订单库聚合至分析专用表/视图
- RFM计算：每日凌晨批量计算，结果写入 `user_rfm` 表
- 前端：ECharts从API获取聚合数据，支持按维度下钻

## R5: 专题活动页可视化编辑器

**Decision**: 采用JSON Schema驱动的组件化方案，前端拖拽编辑器生成JSON配置，后端存储JSON，C端SSR渲染时解析JSON渲染组件。

**Rationale**: PRD §6.5.1定义了6种可拖拽组件（Banner/优惠券/产品列表/倒计时/规则说明/分享），需要可视化编辑和响应式预览。

**Alternatives considered**:
- 传统CMS模板：定制性差，无法满足拖拽需求
- 第三方页面构建器（GrapesJS）：集成复杂度高，样式控制受限
- 纯HTML/富文本：无法实现组件化和数据绑定

**Implementation notes**:
- 组件库：6种Vue组件，每个组件定义 `props` JSON Schema
- 编辑器：基于 `vue-draggable-plus`（SortableJS Vue 3封装）实现拖拽排列
- 存储：`campaign_page.components` 字段存储JSON数组，每个元素 `{type, props, order}`
- 渲染：C端SSR时遍历JSON数组，动态渲染对应Vue组件
- 发布：定时发布/下线通过Asynq延迟任务实现

## R6: 租户品牌定制生效机制

**Decision**: 采用Redis缓存 + Consul Watch的热加载方案，品牌配置变更后30秒内C端生效，无需重启服务。

**Rationale**: PRD §9.3.1要求品牌定制从配置到C端生效≤30秒。Nuxt.js SSR需要在请求时动态加载品牌配置。

**Alternatives considered**:
- 数据库直查：每次请求查库，性能差
- 文件配置：需要重启服务才能生效
- CDN缓存：更新延迟不可控

**Implementation notes**:
- 品牌配置存储：`tenant_brand` 表 + Redis缓存 `tenant:{id}:brand`
- 变更通知：品牌配置变更时发布NATS消息 `tenant.brand.updated`
- Nuxt.js中间件：请求时从Redis读取品牌配置，注入SSR渲染上下文
- 缓存失效：NATS消息触发各服务清除本地缓存
- 降级策略：Redis不可用时从数据库读取，设置短TTL

## R7: 微服务拆分策略

**Decision**: 渐进式拆分，二期优先拆分cruise-service（新业务无历史债务）和platform/tenant（独立治理域），其余服务保持现有单体+逐步抽取。

**Rationale**: 一期代码已按模块划分（user/product/order/payment），但运行在同一进程中。二期需要将邮轮和多租户作为独立服务部署，同时最小化对现有服务的侵入。

**Alternatives considered**:
- 一次性全部拆分：风险高，影响一期稳定性
- 不拆分，仅模块化：无法满足独立部署和独立扩缩容需求
- 从零重写：工期不可接受

**Implementation notes**:
- cruise-service：全新服务，独立数据库Schema `cruise`，通过HTTP/gRPC与order-service交互
- platform/tenant：独立模块，提供租户上下文中间件给所有服务共享
- marketing-service：从单体中抽取营销+数据分析模块，独立部署
- 服务间通信：同步HTTP（Gin→Gin）用于查询，NATS异步用于事件通知
- 共享库：`shared/pkg/` 目录存放公共代码（加密、审计、中间件）

## R8: 等保三级合规要点

**Decision**: 按等保三级要求逐项落实安全控制，二期上线后1个月安排正式测评。

**Rationale**: Constitution III. Security-by-Design为NON-NEGOTIABLE原则，等保三级是法定合规要求。

**Implementation notes**:
- 身份鉴别：MFA（密码+短信/TOTP），登录失败5次锁定15分钟
- 访问控制：RBAC三维权限（功能/数据/字段），最小权限原则
- 数据安全：TLS 1.3传输加密，AES-256-GCM字段加密，Argon2id密码哈希
- 安全审计：所有操作记录审计日志，保留≥6个月，ERROR/FATAL日志保留180天
- 入侵防范：WAF、限流（全局10K QPS、单IP 100次/分钟）、熔断
- 数据备份：日常全量+增量WAL归档，RTO<5分钟，RPO<1分钟
