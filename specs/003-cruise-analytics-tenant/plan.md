# Implementation Plan: 二期 — 邮轮游 + 数据分析 + 多租户 + 营销增强

**Branch**: `003-cruise-analytics-tenant` | **Date**: 2026-07-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/003-cruise-analytics-tenant/spec.md`

## Summary

二期在一期（出境游+供应商+分销）基础上，新增三大能力域：邮轮游完整业务线（邮轮公司→船只→航次→舱房→值船→船票）、数据分析与报表系统（销售/运营/用户/财务四维看板）、多租户管理与品牌定制（RLS数据隔离+资源配额+品牌定制+独立支付配置）。技术层面实现7个微服务独立部署，引入Prometheus+Grafana+Jaeger全链路监控和Loki+Promtail日志聚合，通过等保三级正式测评。

## Technical Context

**Language/Version**: Go 1.26+, TypeScript (Vue 3 / Nuxt.js 3 / Uni-App)

**Primary Dependencies**: Gin, GORM v2, pgx v5, NATS 2.11+, Consul 1.22+, Traefik 3.x+, Meilisearch 1.19+, Redis/Memurai 7.2+, Asynq, ECharts 5, Element Plus, Pinia

**Storage**: PostgreSQL 17.x (dev) / 18+ (prod), Redis/Memurai 7.2+, Meilisearch 1.19+

**Testing**: Go testing + testify, Vitest (frontend), k6 (load testing)

**Target Platform**: Windows Server 2022/2025, WinSW services

**Project Type**: Web service (微服务架构, 7个独立部署服务)

**Performance Goals**: 日均1,000单, 峰值并发10,000用户, P99延迟<1s, 搜索<50ms

**Constraints**: TLS 1.3, AES-256-GCM字段加密, JWT RS256, RBAC, 审计日志≥6个月, 等保三级

**Scale/Scope**: 7个微服务, ~62个FR, 18个前端页面, 16个数据实体

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| 原则 | 状态 | 说明 |
|------|------|------|
| I. API-First Design | ✅ PASS | 所有API将通过OpenAPI 3.0规范定义，contracts/目录输出API契约 |
| II. Domain-Driven Service Boundaries | ✅ PASS | 7个服务按DDD边界划分：user/product/order/payment/cruise/marketing/file |
| III. Security-by-Design | ✅ PASS | TLS 1.3 + AES-256-GCM + JWT RS256 + RBAC + 审计日志≥6个月，多租户RLS数据隔离 |
| IV. Progressive Delivery | ✅ PASS | 二期独立于一期/MVP，渐进式拆分微服务，邮轮服务优先（无历史债务） |
| V. Code Quality Discipline | ✅ PASS | golangci-lint + ESLint + Conventional Commits + ≥70%单测覆盖率 |

**技术栈合规性**:

| 组件 | Constitution要求 | 本方案 | 状态 |
|------|-----------------|--------|------|
| Go版本 | 1.26+ | 1.26+ | ✅ |
| Web框架 | Gin | Gin | ✅ |
| ORM | GORM v2 | GORM v2 | ✅ |
| DB驱动 | pgx v5 | pgx v5 | ✅ |
| 数据库 | PostgreSQL 17.x | 17.x(dev)/18+(prod) | ✅ |
| 缓存 | Redis/Memurai 7.2+ | 7.2+ | ✅ |
| 搜索引擎 | Meilisearch 1.19+ | 1.19+ | ✅ |
| 消息队列 | NATS 2.11+ | 2.11+ | ✅ |
| 任务调度 | Asynq | Asynq | ✅ |
| API网关 | Traefik 3.x+ | 3.x+ | ✅ |
| 服务发现 | Consul 1.22+ | 1.22+ | ✅ |
| 前端Web | Nuxt.js 3 | 3.x+ | ✅ |
| 前端Admin | Vue 3 + Element Plus | 3.x+ | ✅ |
| 前端小程序 | Uni-App (Vue 3) | 3.x+ | ✅ |
| CI/CD | GitHub Actions | GitHub Actions | ✅ |
| 服务包装 | WinSW | WinSW | ✅ |
| 监控 | Prometheus+Grafana+Jaeger | 完整部署 | ✅ |
| 日志 | Zap+Lumberjack | +Loki+Promtail | ✅ |

**部署合规性**:

| 约束 | 状态 | 说明 |
|------|------|------|
| Windows Server 2022/2025 | ✅ | WinSW注册为Windows服务 |
| CGO_ENABLED=0静态编译 | ✅ | Go二进制无运行时依赖 |
| 日常全量+增量备份 | ✅ | pg_basebackup + WAL归档 |
| RTO<5分钟 | ✅ | 自动故障转移+容器重启 |
| RPO<1分钟 | ✅ | 半同步复制+实时WAL |
| 滚动发布零中断 | ✅ | 先扩容后缩容策略 |
| 配置不硬编码 | ✅ | 环境变量+Consul KV |

## Project Structure

### Documentation (this feature)

```text
specs/003-cruise-analytics-tenant/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (API contracts)
│   ├── cruise-api.md
│   ├── analytics-api.md
│   ├── tenant-api.md
│   └── marketing-api.md
└── tasks.md             # Phase 2 output (/speckit-tasks)
```

### Source Code (repository root)

```text
# 微服务架构 — 7个独立部署服务
services/
├── user-service/           # 用户服务 (已有)
│   ├── cmd/server/
│   ├── internal/
│   │   ├── domain/
│   │   ├── service/
│   │   ├── repository/
│   │   └── handler/
│   └── api/
├── product-service/        # 产品服务 (已有)
├── order-service/          # 订单服务 (已有)
├── payment-service/        # 支付服务 (已有)
├── cruise-service/         # 邮轮服务 (新增)
│   ├── cmd/server/
│   ├── internal/
│   │   ├── domain/         # cruise_line, cruise_ship (含profile展示字段), cabin_category (含sub_type), sailing, port_of_call, cabin_inventory
│   │   ├── service/        # cruise management, booking, pricing, check-in
│   │   ├── repository/     # GORM + RLS tenant isolation
│   │   └── handler/        # Gin HTTP handlers
│   └── api/                # OpenAPI specs
├── marketing-service/      # 营销服务 (新增/增强)
│   ├── internal/
│   │   ├── domain/         # banner, campaign_page, dashboard_config
│   │   ├── service/        # analytics engine, RFM calculator, funnel analyzer
│   │   └── handler/
│   └── api/
└── file-service/           # 文件服务 (已有/增强)
    └── internal/
        └── service/        # check-in doc upload, ship ticket upload, batch processing

# 平台治理 (多租户，嵌入各服务或独立)
platform/
├── tenant/                 # 多租户管理
│   ├── domain/             # tenant, tenant_quota, tenant_brand, tenant_payment
│   ├── service/            # lifecycle, RLS, quota, brand customization
│   └── handler/
└── shared/
    ├── middleware/          # tenant context, RLS injection, rate limiting
    ├── encryption/          # AES-256-GCM field encryption
    └── audit/               # audit logging

# 前端
frontend/
├── web/                    # Nuxt.js 3 Web销售平台
│   ├── pages/
│   │   ├── cruise/         # 邮轮搜索/详情/预订
│   │   └── check-in/       # 值船指南/船票下载
│   └── components/
│       └── cruise/         # 邮轮组件 (ShipHero, ShipHighlights, ShipStory, CabinComparison等)
├── admin/                  # Vue 3 后台管理系统
│   ├── views/
│   │   ├── cruise/         # 邮轮管理页面 (含ShipProfileEditor船舶Profile编辑器)
│   │   ├── analytics/      # 数据分析看板
│   │   ├── tenant/         # 多租户管理
│   │   └── marketing/      # 营销配置
│   └── components/
│       ├── charts/         # ECharts图表组件
│       └── editor/         # 专题页可视化编辑器
└── miniprogram/            # Uni-App 小程序
    └── pages/
        └── cruise/         # 邮轮小程序页面

# 基础设施
infra/
├── consul/                 # Consul服务发现配置
├── traefik/                # Traefik路由配置
├── prometheus/             # Prometheus监控配置
├── grafana/                # Grafana仪表盘
├── jaeger/                 # Jaeger链路追踪
├── loki/                   # Loki日志聚合
└── winsw/                  # WinSW服务注册配置

# 测试
tests/
├── contract/               # API契约测试
├── integration/            # 集成测试 (含RLS隔离测试)
└── e2e/                    # 端到端测试
```

**Structure Decision**: 采用微服务架构，7个服务按DDD边界独立部署。cruise-service为新增服务（无历史债务），marketing-service从现有单体中拆分并增强数据分析能力。多租户能力以middleware形式嵌入各服务（RLS注入、租户上下文传播），平台治理独立模块管理租户生命周期和资源配额。

## Ship Profile Content Management (船舶Profile展示内容)

在Phase 1邮轮基础数据管理中，cruise_ship实体新增展示专用字段（hero_media, company_background, highlights, promo_headline, promo_subheadline, deck_plan_url），cabin_category实体新增子类型支持（sub_type_code, sub_type_name_cn, sub_type_name_en）。

**后端设计**:
- cruise_ship领域模型新增6个展示字段（JSONB/TEXT/VARCHAR），通过PUT /cruise-ships/:id/profile独立接口更新（与基础参数CRUD分离，避免运营误改核心数据）
- cabin_category领域模型新增3个子类型字段，通过POST /cabin-categories批量创建子类型记录（同一code下多条记录通过sub_type_code区分）
- GET /ships/:id（C端公开接口）返回完整Profile数据，含media/highlights/story/parameters/facilities/cabins

**前端设计**:
- 后台管理新增ShipProfileEditor.vue组件：分区块编辑（媒体区/标语区/亮点卡片区/品牌故事区/甲板图区），每个区块独立保存，支持实时预览C端效果
- C端新增ShipHero.vue（图片/视频轮播）、ShipHighlights.vue（亮点卡片网格）、ShipStory.vue（富文本品牌故事）、CabinComparison.vue（子类型卡片对比）等组件
- 邮轮详情页（ship-detail.vue）采用分区滚动布局：Hero → 标语 → 亮点 → 品牌故事 → 核心参数 → 设施Tab → 舱房对比 → 航次列表

## Complexity Tracking

> 无宪法违规需要正当化。所有技术选型均符合Constitution约束。
