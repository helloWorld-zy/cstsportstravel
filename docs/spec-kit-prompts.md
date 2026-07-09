# Spec-Kit 全流程执行 Prompt 集

> 本文件包含旅游预订系统（OTA 开放平台）使用 Spec-Kit 工作流的完整 Prompt 集。
> 共 18 个步骤 + 2 个贯穿全阶段的持续步骤，按顺序依次执行。
>
> **使用方式**：将每个步骤的 Prompt 内容完整复制后发送给 Claude Code 即可触发对应 Skill。
>
> **重要**：每个步骤均标注了**必须阅读的文档**，确保 AI 在执行时始终以 PRD 为业务真相源，避免开发偏移。

---

## 目录

| 阶段 | 步骤 | Skill | 说明 | 必读文档 |
|:---|:---|:---|:---|:---|
| Phase 0 | 步骤 1 | `/speckit-constitution` | 建立项目宪法 | PRD 全文概览 |
| Phase 0 | 步骤 2 | `/speckit-clarify` | 澄清需求冲突与缺失 | PRD 全文 |
| Phase 1 | 步骤 3 | `/speckit-specify` | MVP 功能规格定义 | PRD §4.1, §4.2, §10 |
| Phase 1 | 步骤 4 | `/speckit-plan` | MVP 实施计划 | PRD §3, §5, §10, §12 |
| Phase 2 | 步骤 5 | `/speckit-tasks` | MVP 任务拆解 | spec.md, plan.md, data-model.md, contracts/, research.md, PRD §12 |
| Phase 2 | 步骤 6 | `/speckit-analyze` | MVP 跨文档一致性分析 | spec.md, plan.md, tasks.md, data-model.md, contracts/, PRD §4.1, §4.2 |
| Phase 2 | 步骤 7 | `/speckit-implement` | MVP 代码实现（按 Phase 1-12 分批，每次一个 Phase） | plan.md, tasks.md, data-model.md, contracts/, PRD 对应章节 |
| Phase 2 | 步骤 8 | `/speckit-checklist` | MVP 交付验收检查 | spec.md, contracts/, quickstart.md, PRD §4.1, §4.2, §10 |
| Phase 3 | 步骤 9 | `/speckit-specify` | 一期功能规格定义 | PRD §4.3, §5, §6, §7, §8 |
| Phase 3 | 步骤 10 | `/speckit-plan` | 一期实施计划 | spec.md, PRD §3, §5, §11, §12 |
| Phase 3 | 步骤 11 | `/speckit-tasks` | 一期任务拆解 | spec.md, plan.md, data-model.md, contracts/, research.md, PRD §7, §8 |
| Phase 3 | 步骤 12 | `/speckit-analyze` | 一期跨文档一致性分析 | spec.md, plan.md, tasks.md, data-model.md, contracts/, PRD §4.3, §7, §8 |
| Phase 3 | 步骤 13 | `/speckit-implement` | 一期代码实现 | plan.md, tasks.md, data-model.md, contracts/, quickstart.md, PRD §5, §11 |
| Phase 4 | 步骤 14 | `/speckit-specify` | 二期功能规格定义 | PRD §4.4, §6, §9, §10 |
| Phase 4 | 步骤 15 | `/speckit-plan` | 二期实施计划 | spec.md, PRD §3, §9, §12 |
| Phase 4 | 步骤 16 | `/speckit-tasks` | 二期任务拆解 | spec.md, plan.md, data-model.md, contracts/, research.md, PRD §4.4, §9 |
| Phase 4 | 步骤 17 | `/speckit-analyze` | 二期跨文档一致性分析 | spec.md, plan.md, tasks.md, data-model.md, contracts/, PRD §4.4, §9, §10 |
| Phase 4 | 步骤 18 | `/speckit-implement` | 二期代码实现 | plan.md, tasks.md, data-model.md, contracts/, quickstart.md, PRD §9, §10, §12 |
| Phase 5 | 步骤 19 | 代码审查（第一遍） | 全项目代码审查：安全漏洞/功能遗漏/业务规则/性能/代码质量 | 三阶段 spec.md, PRD 全文, constitution.md |
| Phase 5 | 步骤 20 | 修复审查发现 | 按严重级别修复所有审查发现 | 步骤 19 审查报告, constitution.md |
| Phase 5 | 步骤 21 | 修复后二次审查 | 验证修复正确性、回归测试、端到端验证 | 步骤 19 审查报告, 步骤 20 修复清单, constitution.md |
| Phase 5 | 步骤 22 | 修复二次审查发现的问题 | 按严重级别修复 Round 02 发现的未修复项与新引入问题（含运行时验证） | 步骤 19/21 审查报告, 步骤 20 修复清单, constitution.md |
| 贯穿 | 持续 A | `/speckit-agent-context-update` | 更新 Agent 上下文 | — |
| 贯穿 | 持续 B | `/speckit-converge` | 收敛检查 | spec.md, plan.md, tasks.md |

---

## PRD 文档索引

> **PRD 路径**：`docs/travel_booking_system_v3.agent.final.md`（约 312KB，分 13 章）

| 章节 | 内容 | 对应阶段 |
|:---|:---|:---|
| §2 总体描述 | 系统边界、用户角色、运行环境、设计约束 | 全阶段参考 |
| §3 系统架构 | 分层架构、微服务划分、技术栈、部署架构 | Phase 1-2 |
| §4.1 通用功能 | 用户注册登录、个人中心、搜索发现、首页 | MVP |
| §4.2 境内游跟团游 | 产品列表/详情、预订流程、订单管理、业务规则 | MVP |
| §4.3 出境游跟团游 | 签证服务、护照管理、行前信息 | 一期 |
| §4.4 邮轮游 | 搜索、航次选择、舱房预订、值船流程 | 二期 |
| §5 支付系统 | 支付渠道接入、支付模式、退款管理、财务对账 | MVP + 一期 |
| §6 后台管理系统 | 产品管理、订单管理、财务管理、权限管理、营销、报表 | 全阶段 |
| §7 供应商/开放平台 | 供应商入驻、工作台、佣金结算 | 一期 |
| §8 二级分销 | 分销关系、分销商管理、推广跟踪、佣金管理 | 一期 |
| §9 多租户管理 | 租户生命周期、数据隔离、品牌定制 | 二期 |
| §10 非功能需求 | 安全、性能、可用性、可维护性、兼容性 | 全阶段 |
| §11 外部接口 | 支付接口、地图方案、消息推送 | 一期 + 二期 |
| §12 数据库设计 | 核心实体关系、索引设计、分区策略、RLS | 全阶段 |
| §13 风险与实施 | 技术风险、业务风险、三阶段实施建议 | 全阶段参考 |

---

## Phase 0：项目初始化

### 步骤 1：建立项目宪法

**Skill**：`/speckit-constitution`

**必读文档**：PRD 全文概览（重点 §2 总体描述、§10 非功能需求、§13 风险与实施建议）

**Prompt**：

```
/speckit-constitution

请为旅游预订系统（OTA 开放平台）建立项目宪法。

执行前请先阅读以下文档：
1. docs/travel_booking_system_v3.agent.final.md（PRD，重点 §2、§10、§13）
2. .specify/templates/constitution-template.md（宪法模板）

以下是核心约束和技术决策：

## 项目信息
- 项目名称：旅游预订系统（Travel Booking OTA Platform）
- 项目定位：面向 C 端消费者的在线旅游预订 OTA 开放平台
- 首期 MVP 聚焦"境内跟团游完整交易闭环"

## 技术栈约束（MUST）
- 后端：Go 1.26+，Gin Web 框架，GORM v2 + pgx
- 数据库：PostgreSQL 17.x（开发阶段），后续验证 18+ 兼容性
- 缓存：Redis 7.2+（生产环境 Memurai，开发环境 Docker Redis）
- 搜索：Meilisearch 1.19+
- 消息队列：NATS 2.11+，异步任务 Asynq
- 前端：Web Nuxt.js 3（SSR），后台 Vue 3 + Element Plus（SPA），小程序 Uni-App
- 部署：Windows Server 2022/2025，Go 服务通过 WinSW 注册为 Windows 服务
- 网关：Traefik 3.x+
- 服务发现：Consul 1.22+
- 监控：Prometheus + Grafana + Jaeger
- CI/CD：GitHub Actions（Windows Runner）

## 安全基线（MUST）
- 等保三级基础要求
- TLS 1.3 全站加密
- 审计日志留存 ≥6 个月
- 字段级加密 AES-256-GCM
- RBAC 权限模型（功能权限 + 数据权限 + 字段权限）
- MFA 多因素认证（管理员敏感操作）
- JWT RS256 非对称签名，Access Token 15 分钟有效期

## 架构原则
- DDD 领域驱动设计，按限界上下文划分微服务
- 多租户架构：共享数据库 + tenant_id 字段隔离 + PostgreSQL RLS
- API 优先：OpenAPI 3.0 规范，前后端契约先行
- 渐进式交付：MVP（境内游）→ 一期（出境游+供应商）→ 二期（邮轮+数据分析+微服务完整化）

## 编码规范
- Go：遵循 Uber Go Style Guide，golangci-lint 静态检查
- 前端：ESLint + Prettier，TypeScript 严格模式
- 提交规范：Conventional Commits
- 测试：单元测试覆盖率 ≥70%，核心交易链路集成测试覆盖

请根据以上信息填充项目宪法模板，确保所有原则都是可验证的、明确的。
```

---

### 步骤 2：澄清需求冲突与缺失

**Skill**：`/speckit-clarify`

**必读文档**：PRD 全文（`docs/travel_booking_system_v3.agent.final.md`）

**Prompt**：

```
执行前请完整阅读 docs/travel_booking_system_v3.agent.final.md（PRD 全文）。

请对 PRD 文档中的以下已知问题进行澄清。

## 已知需求冲突（必须澄清）

### C01：退款审批金额阈值不一致
- 6.2.3 退改审核流程定义分级：500/5000/20000 元
- 2.2 节用户角色定义：1000/5000 元
→ 需确认：采用哪套阈值？

### C02：支付倒计时时长不一致
- 4.2.3 预订流程：30 分钟
- 5.2.1 支付模式：短线 15 分钟，长线 30 分钟
→ 需确认：境内游（短线）实际倒计时是 15 分钟还是 30 分钟？

### C03：分销体系优先级标注矛盾
第 8 章各节均标注"P0（一期核心功能）"，但总体架构将分销归入一期。MVP 是否需要分销的最小子集？
→ 需确认：MVP 阶段是否包含分销功能？

## 已知需求缺失（建议澄清）

### M01：附加服务产品模型
4.2.3 提及旅游保险、接送机、当地玩乐三类附加服务，但未定义产品模型、定价规则、与主订单的关系。
→ 附加服务作为子订单还是订单行项目？是否需要对接保险公司 API？

### M02：评价系统详细需求
4.2.2 F-I-D14 提及用户评价，但未定义评价提交流程、审核机制、与供应商评分的关系。
→ 评价是否需要审核？差评是否触发供应商预警？

### M03：库存并发控制方案
6.1.10 定义了库存预扣机制，但未明确高并发场景下的实现方案。
→ 使用 Redis 原子操作还是数据库行锁？超售防护策略？

### M04：小程序账号体系统一方案
4.1.1 提及微信授权登录和手机号注册，但未定义 openid 与 user_id 的绑定策略。
→ 小程序用户如何与 Web 用户打通？是否强制绑定手机号？

请逐项给出明确的决策结果。
```

---

## Phase 1：MVP 规格定义

### 步骤 3：MVP 功能规格定义

**Skill**：`/speckit-specify`

**必读文档**：
- PRD §4.1 通用功能（用户注册登录、个人中心、搜索发现、首页）
- PRD §4.2 境内游跟团游（产品列表/详情、预订流程、订单管理、业务规则）
- PRD §6 后台管理系统（产品管理、订单管理、权限管理）
- PRD §10 非功能需求（安全、性能、可用性）
- PRD §12 数据库设计（核心实体关系）

**Prompt**：

```
/speckit-specify

境内跟团游 MVP 功能规格定义。

执行前请先阅读以下 PRD 章节（docs/travel_booking_system_v3.agent.final.md）：
- §4.1 通用功能（三端共用）
- §4.2 境内游跟团游
- §6 后台管理系统（重点关注 §6.1 产品管理、§6.2 订单管理、§6.4 权限管理）
- §10 非功能需求
- §12 数据库设计要点（重点关注 §12.1 核心实体关系）

同时阅读 .specify/memory/constitution.md 了解项目宪法约束。

## 功能概述

本 MVP 为旅游预订系统的第一阶段交付，聚焦境内跟团游的完整交易闭环。目标是验证商业模式和技术架构，支撑日均 300 单的处理量。

## 核心用户故事

### US1：用户注册与登录
- 作为消费者，我可以通过手机号+验证码注册和登录平台
- 作为消费者，我可以通过微信授权快捷登录
- 作为消费者，我可以完成实名认证（姓名+身份证号）
→ 详细流程参考 PRD §4.1.1 用户注册与登录

### US2：产品搜索与浏览
- 作为消费者，我可以按目的地、出发城市、天数、价格筛选境内游产品
- 作为消费者，我可以查看产品详情（行程、费用说明、退改政策、团期日历）
- 作为消费者，我可以查看每日价格和库存状态
→ 详细功能点参考 PRD §4.2.1 产品列表与筛选、§4.2.2 产品详情页

### US3：预订下单
- 作为消费者，我可以选择团期和人数（成人/儿童/婴儿）
- 作为消费者，我可以填写出游人信息（支持从常用出游人快速选择）
- 作为消费者，我可以确认订单并选择支付方式（支付宝/微信）
- 作为消费者，我需要在 30 分钟内完成支付，否则订单自动取消
→ 详细流程参考 PRD §4.2.3 预订流程，业务规则参考 PRD §4.2.5

### US4：订单管理
- 作为消费者，我可以查看我的订单列表（按状态筛选）
- 作为消费者，我可以查看订单详情和支付状态
- 作为消费者，我可以申请退款
→ 详细功能参考 PRD §4.2.4 订单管理

### US5：后台产品管理
- 作为供应商，我可以发布境内游产品（基础信息/行程/价格/团期/库存）
- 作为运营人员，我可以审核产品（通过/驳回）
- 作为运营人员，我可以管理价格日历和库存
→ 详细功能参考 PRD §6.1.1 境内游产品发布、§6.1.8 产品审核流程、§6.1.9 价格日历管理、§6.1.10 库存管理

### US6：后台订单管理
- 作为运营人员，我可以查询和处理订单
- 作为运营人员，我可以审核退款申请
- 作为运营人员，我可以配置退改规则（阶梯费率）
→ 详细功能参考 PRD §6.2 订单管理（§6.2.1 列表查询、§6.2.2 状态流转、§6.2.3 退改审核、§6.2.4 退改规则配置）

### US7：基础权限管理
- 作为系统管理员，我可以管理角色和权限（RBAC）
- 作为系统管理员，我可以创建运营人员和供应商账号
→ 详细功能参考 PRD §6.4.3 运营人员管理，RBAC 矩阵参考 PRD 表6-8

## 非功能需求
- 响应时间：产品列表 P99 ≤200ms，订单确认 P99 ≤500ms
- 并发：支撑 10,000 并发用户
- 安全：TLS 1.3、JWT RS256、密码策略（8位+复杂度）、登录失败锁定（5次/15分钟）、审计日志、字段级加密
- 可用性：99.9%
→ 详细指标参考 PRD §10.2 性能需求（表9-2）、§10.1 安全需求

## 约束
- MVP 阶段不引入 Meilisearch，使用 PostgreSQL 全文搜索
- MVP 阶段仅支持全额支付，不支持定金+尾款
- MVP 阶段仅支持微信小程序，不支持支付宝/抖音小程序
- MVP 阶段不包含供应商自助入驻，由平台代为录入
- MVP 阶段不包含分销功能
- MVP 阶段不包含优惠券和营销活动

## 前端页面清单（必须在 spec 中明确列出）

每个用户故事必须同时定义后端 API 和前端页面/组件。以下为 MVP 阶段必须交付的前端页面：

### Web 销售平台（Nuxt.js 3 SSR）
- 首页（金刚区导航、Banner 轮播、热门目的地、推荐产品）
- 产品列表页（筛选栏、产品卡片、排序、分页）
- 产品详情页（图片轮播、行程详情、费用说明、退改政策、团期日历、评价区域）
- 预订流程页（四步向导：选团期→填出游人→附加服务→确认支付）
- 支付页面（支付宝/微信支付选择、30 分钟倒计时）
- 个人中心页（订单列表、订单详情、退款申请、常用出游人管理、实名认证）
- 登录/注册页（手机号+验证码、微信授权）

### 微信小程序（Uni-App）
- 与 Web 端共享核心页面，通过条件编译适配小程序交互
- 小程序登录页（wx.login + 手机号快捷登录）
- 产品列表/详情/预订流程（小程序适配版本）
- 订单管理（小程序版本）
- 支付流程（wx.requestPayment 调起微信支付）

### 后台管理系统（Vue 3 + Element Plus SPA）
- 登录页
- 产品管理页（产品列表、发布/编辑表单、行程编辑器、价格日历、库存管理）
- 产品审核页（审核列表、审核操作）
- 订单管理页（订单列表、订单详情、退款审核）
- 退改规则配置页（阶梯费率编辑器）
- 用户管理页（运营人员/供应商账号列表、角色分配）
- 权限管理页（角色列表、菜单权限配置）

请基于以上信息生成功能规格文档。确保 spec 中的功能需求覆盖 PRD 对应章节的所有关键业务规则，特别是：
- PRD §4.2.5 中的单房差规则、儿童价规则、超时未支付规则、退改规则
- PRD §6.2.2 中的订单状态机定义（表6-5）
- PRD §6.2.4 中的退改阶梯费率配置（表6-6）

**前端要求**：spec 中的每个用户故事必须同时包含"前端页面/组件"和"后端 API"两个维度的验收场景。禁止只定义 API 不定义页面。前端页面清单（上述"前端页面清单"章节）中的每个页面都必须在对应的用户故事中有功能需求覆盖。
```

---

### 步骤 4：MVP 实施计划

**Skill**：`/speckit-plan`

**必读文档**：
- `specs/001-domestic-tour-mvp/spec.md`（步骤 3 生成的 MVP 规格）
- PRD §3 系统架构（分层架构、微服务划分、技术栈）
- PRD §5 支付系统（支付渠道接入、支付模式）
- PRD §10 非功能需求（安全、性能、可用性）
- PRD §12 数据库设计（核心实体关系、索引设计、分区策略）
- `.specify/memory/constitution.md`（项目宪法）

**Prompt**：

```
/speckit-plan

请为境内跟团游 MVP 制定实施计划。

执行前请先阅读以下文档：
1. specs/001-domestic-tour-mvp/spec.md（MVP 功能规格）
2. .specify/memory/constitution.md（项目宪法）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §3 系统架构（分层架构、微服务划分、技术栈选型）
   - §5 支付系统（§5.1 支付渠道接入、§5.2 支付模式）
   - §10 非功能需求（§10.1 安全需求、§10.2 性能需求、§10.3 可用性）
   - §12 数据库设计（§12.1 核心实体关系、§12.2 关键索引设计、§12.3 分区策略）

## 架构决策

### 部署架构
- 采用 Gin 单体架构（非微服务），所有业务模块编译为单个可执行文件
- 部署于 Windows Server 2022/2025
- 通过 WinSW 注册为 Windows 服务
- Traefik 作为反向代理和 API 网关

### 数据层
- PostgreSQL 17.x 主从架构（一主一从）
- Redis 7.2+ 用于会话管理和热点数据缓存
- MVP 阶段暂不引入 Meilisearch

### 前端架构

#### Web 销售平台（Nuxt.js 3 SSR）
- 框架：Nuxt.js 3 + Vue 3 + TypeScript
- UI 库：Element Plus
- 状态管理：Pinia + @tanstack/vue-query
- 路由：Nuxt 文件系统路由 + 动态路由（产品详情、订单详情）
- SSR 策略：产品列表/详情页 SSR（SEO），个人中心/订单管理 SPA 模式
- 页面清单：首页、产品列表、产品详情、预订流程（四步向导）、支付页、个人中心、订单列表/详情、登录/注册
- 组件设计：ProductCard、DepartureCalendar、PriceCalendar、TravellerForm、OrderStatusTag、PaymentCountdown 等核心组件

#### 微信小程序（Uni-App）
- 框架：Uni-App (Vue 3) + TypeScript
- UI 库：uView UI 2.x
- 与 Web 端共享业务逻辑层（API 调用、数据转换、表单校验）
- 条件编译：`#ifdef MP-WEIXIN` 适配微信小程序特有 API
- 页面清单：登录页、首页、产品列表/详情、预订流程、支付流程、订单管理

#### 后台管理系统（Vue 3 + Element Plus SPA）
- 框架：Vue 3 + TypeScript + Vite
- UI 库：Element Plus
- 状态管理：Pinia
- 路由：vue-router 4.x 动态权限路由（基于 RBAC 菜单权限）
- 页面清单：登录页、产品管理（列表/发布/编辑/审核）、订单管理（列表/详情/退款审核）、退改规则配置、用户/角色/权限管理

#### 前端工程化
- 三端共享：API 类型定义（从 OpenAPI 自动生成 TypeScript 类型）、工具函数库（日期/金额/证件校验）、设计 Token（CSS 变量主题色）
- 构建：Vite 6，TypeScript 严格模式
- 代码规范：ESLint + Prettier，组件命名 PascalCase

### 支付
- 支付宝（PC 网站支付 + 手机网站支付）
- 微信支付（Native + JSAPI）
- 使用 smartwalle/alipay v3 和 wechatpay-go SDK

### 安全
- JWT RS256 非对称签名
- AES-256-GCM 字段级加密（身份证号、手机号）
- TLS 1.3（Traefik SSL 终结）
- 审计日志（zap + lumberjack 轮转）

## 模块划分（建议）
1. user-service：用户注册登录、实名认证、个人中心
2. product-service：产品管理、行程编辑、价格日历、库存管理、审核流程
3. order-service：订单创建、状态机、退改申请
4. payment-service：支付网关、回调处理、退款
5. admin-service：后台管理 API（产品审核、订单处理、权限管理）
6. common：共享组件（数据库连接、缓存、日志、中间件）

## 数据库 Schema 核心表
→ 参考 PRD §12.1 核心实体关系（ER 图）和 §12.2 关键索引设计
- user_account、real_name_verification、frequent_traveller
- product、itinerary、departure_date、price_rule、refund_rule
- main_order、sub_order、order_status_log
- payment_transaction、refund_record
- admin_user、role、permission、menu

请基于以上决策生成详细的实施计划，包括：
- 技术选型确认
- 数据模型设计（ER 图和核心表结构）
- API 契约（RESTful 端点列表）
- 开发阶段划分
- 验证场景（quickstart）
```

---

## Phase 2：MVP 实施

### 步骤 5：MVP 任务拆解

**Skill**：`/speckit-tasks`

**必读文档**：
- `specs/001-domestic-tour-mvp/spec.md`（MVP 规格）
- `specs/001-domestic-tour-mvp/plan.md`（MVP 实施计划）
- `specs/001-domestic-tour-mvp/data-model.md`（数据模型，包含表结构、索引、状态机）
- `specs/001-domestic-tour-mvp/contracts/`（API 契约，包含所有端点定义）
- `specs/001-domestic-tour-mvp/research.md`（技术决策，包含并发控制、幂等性等方案）
- PRD §12 数据库设计（确认实体关系和索引设计与 tasks 一致）
- `.specify/memory/constitution.md`（项目宪法）

**Prompt**：

```
/speckit-tasks

请根据 MVP 的 spec.md、plan.md 和相关设计文档生成可执行的任务列表。

执行前请先阅读以下文档：
1. specs/001-domestic-tour-mvp/spec.md（MVP 功能规格）
2. specs/001-domestic-tour-mvp/plan.md（MVP 实施计划）
3. specs/001-domestic-tour-mvp/data-model.md（数据模型，25+ 张表的字段定义和索引）
4. specs/001-domestic-tour-mvp/contracts/（API 契约，40+ 端点的请求/响应定义）
5. specs/001-domestic-tour-mvp/research.md（技术决策，并发控制/幂等性/加密等方案）
6. .specify/memory/constitution.md（项目宪法）
7. docs/travel_booking_system_v3.agent.final.md §12 数据库设计要点（确认实体关系）

## 任务生成要求

1. 按用户故事组织任务，每个用户故事独立可测试
2. 任务必须包含明确的文件路径
3. 标注可并行执行的任务 [P]
4. 设置任务依赖关系
5. 确保每个功能需求（FR-###）至少有一个对应的实现任务
6. 确保 PRD §4.2.5 中的业务规则（单房差、儿童价、超时未付、退改阶梯费率）有对应的实现任务

## 阶段结构建议

⚠️ **关键原则：每个用户故事必须同时包含后端 API 实现和前端页面实现。禁止只实现后端不实现前端。**

- Phase 1：项目初始化（Go module、目录结构、配置管理、数据库连接、前端项目脚手架）
- Phase 2：基础组件（后端：中间件/认证/RBAC/审计日志 | 前端：三端项目初始化/路由框架/API 封装层/公共组件库）
- Phase 3：US1 用户注册与登录（后端 API + Web 登录页 + 小程序登录页 + 后台登录页）
- Phase 4：US2 产品搜索与浏览（后端 API + Web 产品列表/详情页 + 小程序产品列表/详情页 + 后台产品管理页）
- Phase 5：US3 预订下单（后端 API + Web 预订流程四步向导 + 小程序预订流程 + 支付页面）
- Phase 6：US4 订单管理（后端 API + Web 订单列表/详情/退款页 + 小程序订单管理）
- Phase 7：US5 后台产品管理（后端 API + 后台产品发布/编辑/审核/价格日历页面）
- Phase 8：US6 后台订单管理（后端 API + 后台订单列表/详情/退款审核/退改规则配置页面）
- Phase 9：US7 基础权限管理（后端 API + 后台用户/角色/权限管理页面）
- Phase 10：前端增强（首页金刚区/Banner/推荐位、搜索联想、个人中心完善）
- Phase 11：集成测试与安全加固
- Phase 12：部署与运维（WinSW、Traefik、CI/CD）

## 技术约束
- 每个任务必须指定目标文件路径
- Go 代码遵循 DDD 分层：handler → service → repository → model
- API 定义使用 OpenAPI 3.0 注释（swaggo/swag）
- 前端使用 TypeScript 严格模式
7. **前端任务要求**：
   - 每个用户故事的实现任务必须包含至少一个前端页面/组件任务
   - 前端任务必须指定目标文件路径（如 `web/pages/products/[id].vue`）
   - 前端任务必须包含 API 对接逻辑（调用后端接口、处理响应、错误处理）
   - 前端任务必须包含加载状态、空状态、错误状态的处理
   - 小程序页面必须使用条件编译处理平台差异
   - 后台管理页面必须包含权限控制（菜单可见性、按钮操作权限）

请生成完整的 tasks.md。
```

---

### 步骤 6：MVP 跨文档一致性分析

**Skill**：`/speckit-analyze`

**必读文档**：
- `specs/001-domestic-tour-mvp/spec.md`
- `specs/001-domestic-tour-mvp/plan.md`
- `specs/001-domestic-tour-mvp/tasks.md`
- `specs/001-domestic-tour-mvp/data-model.md`（对照检查表结构与 tasks 一致性）
- `specs/001-domestic-tour-mvp/contracts/`（对照检查 API 端点与 tasks 一致性）
- PRD §4.1, §4.2（对照 spec 中的功能需求是否遗漏 PRD 中的关键业务规则）
- PRD §10（对照非功能需求是否完整）
- `.specify/memory/constitution.md`（宪法合规检查）

**Prompt**：

```
/speckit-analyze

请对 MVP 阶段的 spec.md、plan.md、tasks.md 进行跨文档一致性分析。

执行前请先阅读以下文档：
1. specs/001-domestic-tour-mvp/spec.md
2. specs/001-domestic-tour-mvp/plan.md
3. specs/001-domestic-tour-mvp/tasks.md
4. specs/001-domestic-tour-mvp/data-model.md（数据模型）
5. specs/001-domestic-tour-mvp/contracts/（API 契约）
6. .specify/memory/constitution.md（项目宪法）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.1 通用功能（对照检查用户体系是否完整）
   - §4.2 境内游跟团游（对照检查产品/预订/订单流程是否完整）
   - §10 非功能需求（对照检查安全/性能需求是否覆盖）

## 分析重点

1. **PRD 覆盖度**：spec.md 是否遗漏了 PRD §4.1/§4.2 中的关键业务规则（如单房差自动计算、儿童关联成人、身份证校验码验证等）
2. **需求覆盖**：spec.md 中的所有功能需求（FR-###）是否在 tasks.md 中有对应任务
3. **用户故事覆盖**：所有用户故事（US1-US7）的验收场景是否被任务覆盖
4. **宪法合规**：plan.md 和 tasks.md 是否违反项目宪法中的 MUST 原则
5. **术语一致性**：三份文档中的实体名称、状态定义是否一致
6. **任务可执行性**：tasks.md 中的任务是否包含足够的文件路径和依赖说明
7. **成功标准映射**：spec.md 中的成功标准（SC-###）是否有对应的验证任务
8. **前端覆盖度（CRITICAL）**：
   - 每个用户故事是否有对应的前端页面/组件任务
   - 前端页面清单中的每个页面是否在 tasks.md 中有实现任务
   - 前端任务是否包含 API 对接、状态管理、错误处理
   - 三端（Web/小程序/后台）的页面是否都有覆盖
   - 前端任务是否有明确的文件路径

请输出结构化分析报告，标注每个发现的严重级别（CRITICAL/HIGH/MEDIUM/LOW）。
```

---

### 步骤 7：MVP 代码实现

**Skill**：`/speckit-implement`

**执行策略**：按 Phase 分批实现，每个 Phase 单独一次会话。tasks.md 共 12 个 Phase（164 个任务），每次只实现一个 Phase 的全部任务，完成后标记 [X] 并运行对应的 Checkpoint 验证。

**通用必读文档**（每次会话都需阅读）：
- `specs/001-domestic-tour-mvp/plan.md`（实施计划）
- `specs/001-domestic-tour-mvp/tasks.md`（任务列表，定位到当前 Phase）
- `.specify/memory/constitution.md`（编码规范和安全基线）

**通用实现要求**（适用于所有 Phase）：

1. 每完成一个任务，在 tasks.md 中标记为 [X]
2. 遵循 Go 编码规范：错误处理必须显式、zap 结构化日志、导出函数 godoc 注释、核心逻辑单元测试
3. 遵循前端编码规范：TypeScript 严格模式、组件 PascalCase、API 调用统一封装
4. 前端页面必须包含三种状态：Loading、正常显示、空状态/错误状态
5. 表单页面必须包含客户端校验（身份证号、手机号、必填项）
6. 小程序页面必须使用 `#ifdef` 条件编译处理微信特有 API
7. 后台管理页面必须实现动态权限路由和按钮级权限控制
8. 禁止只提交后端代码不提交前端代码

**代码结构（参考）**：

```
/cmd/server/main.go           # 入口
/internal/
  /user/                       # 用户模块
    /handler/                  # HTTP 处理器
    /service/                  # 业务逻辑
    /repository/               # 数据访问
    /model/                    # 数据模型
  /product/                    # 产品模块（同上分层）
  /order/                      # 订单模块
  /payment/                    # 支付模块
  /admin/                      # 后台管理模块
  /common/                     # 共享组件
    /middleware/               # 中间件（认证、RBAC、审计、签名、脱敏）
    /auth/                     # TOTP MFA
    /database/                 # 数据库连接
    /cache/                    # Redis 缓存
    /encrypt/                  # AES-256-GCM 字段加密
    /logger/                   # 日志
    /config/                   # 配置（Viper + Consul KV）
    /response/                 # 统一响应封装 + 字段脱敏
/web/                          # Nuxt.js Web 前端
/miniapp/                      # Uni-App 小程序
/admin-web/                    # Vue 3 后台管理
```

---

**以下为各 Phase 的独立 Prompt，每次复制一个发送：**

### Phase 1：项目初始化

```
/speckit-implement

请实现 tasks.md 中 Phase 1（Setup）的全部任务（T001-T015）。

执行前先阅读：
1. specs/001-domestic-tour-mvp/plan.md（项目结构和技术选型）
2. specs/001-domestic-tour-mvp/data-model.md（表结构，编写迁移文件时必须对照）
3. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 1 部分）

Phase 1 包含：Go module 初始化、配置系统（Viper）、数据库连接（GORM+pgx）、Redis 客户端、日志（zap）、统一响应封装、5 个数据库迁移文件、main.go 入口、三端前端项目脚手架。

完成后：
1. 将已完成任务标记为 [X]
2. 验证：后端能启动并连接 PostgreSQL + Redis，三端前端项目能启动
```

### Phase 2：基础组件

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 2（Foundational）的全部任务（T016-T036）。

执行前先阅读：
1. specs/001-domestic-tour-mvp/plan.md（安全架构、配置管理）
2. specs/001-domestic-tour-mvp/data-model.md（GORM 模型定义时对照表结构）
3. specs/001-domestic-tour-mvp/research.md（字段加密、请求签名方案）
4. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 2 部分）
5. .specify/memory/constitution.md（Principle III 安全基线）

Phase 2 包含：JWT RS256、认证中间件、RBAC 中间件、审计日志中间件、限流中间件、AES-256-GCM 字段加密、TOTP MFA 服务、MFA 中间件、API 响应脱敏、HMAC-SHA256 请求签名、Consul KV 动态配置、GORM 模型（5 个域）、路由框架、三端前端路由/API 层/公共组件。

完成后：
1. 将已完成任务标记为 [X]
2. 验证：认证中间件能拦截未登录请求，RBAC 中间件能校验权限，加密/脱敏工具可用
3. Checkpoint：所有基础组件就绪，用户故事可以开始实现

```

### Phase 3：US1 用户注册与登录

```
/speckit-implement
请依照TDD模式实现 tasks.md 中 Phase 3（US1 用户注册与登录）的全部任务（T037-T056）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US1 验收场景，FR-001~FR-006）
3. specs/001-domestic-tour-mvp/contracts/user-api.yaml（用户 API 端点定义）
4. specs/001-domestic-tour-mvp/data-model.md（user_account、real_name_verification、frequent_traveller 表）
5. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 3 部分）
6. docs/travel_booking_system_v3.agent.final.md §4.1.1（用户注册与登录流程）

Phase 3 包含：
- 后端：短信验证码服务、用户注册/登录 API、微信 OAuth、实名认证、常用出游人 CRUD、管理员登录
- Web：登录/注册页、个人中心、实名认证表单、常用出游人管理
- 小程序：wx.login 登录页
- 后台：管理员登录页、auth store

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS1（用户注册与登录）
3. Checkpoint：用户可在 Web 和小程序完成注册→登录→实名认证
```

### Phase 4：US2 产品搜索与浏览

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 4（US2 产品搜索与浏览）的全部任务（T057-T073）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US2 验收场景，FR-007~FR-013）
3. specs/001-domestic-tour-mvp/contracts/product-api.yaml（产品 API 端点定义）
4. specs/001-domestic-tour-mvp/data-model.md（product、itinerary、departure_date、price_rule、category、product_review 表）
5. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 4 部分）
6. docs/travel_booking_system_v3.agent.final.md §4.2.1（产品列表与筛选）、§4.2.2（产品详情页）

Phase 4 包含：
- 后端：产品列表 API（筛选/排序/分页）、产品详情 API、团期日历 API、行程 API、评价 API、搜索联想 API、首页数据 API
- Web：首页（金刚区/Banner/推荐位）、产品列表页（筛选栏/排序/卡片）、产品详情页（行程/费用/退改/团期日历/评价）、DepartureCalendar 组件
- 小程序：首页、产品列表、产品详情
- 后台：产品列表页、首页配置页

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS2（产品浏览）
3. Checkpoint：首页展示内容，产品列表筛选/排序可用，产品详情页完整展示，团期日历显示价格和库存
```

### Phase 5：US3 预订下单

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 5（US3 预订下单）的全部任务（T074-T096）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US3 验收场景，FR-014~FR-025）
3. specs/001-domestic-tour-mvp/contracts/order-api.yaml（订单 API）
4. specs/001-domestic-tour-mvp/contracts/payment-api.yaml（支付 API）
5. specs/001-domestic-tour-mvp/data-model.md（main_order、order_traveller、payment_transaction 表）
6. specs/001-domestic-tour-mvp/research.md（库存并发控制、支付幂等性、订单自动取消方案）
7. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 5 部分）
8. docs/travel_booking_system_v3.agent.final.md §4.2.3（预订流程）、§4.2.5（业务规则：单房差/儿童价/超时未付）、§5.1（支付渠道接入）、§5.2（支付模式）

Phase 5 包含：
- 后端：库存服务（Redis 原子操作+DB 行锁）、订单创建（含单房差/儿童价计算）、支付宝/微信支付集成、支付回调（幂等）、30 分钟超时自动取消（Asynq）、支付成功流程
- Web：预订四步向导（选团期→填出游人→附加服务→确认）、支付页面（倒计时）、PaymentCountdown 组件
- 小程序：预订流程、wx.requestPayment 支付

⚠️ 关键业务规则（必须正确实现）：
- 单房差：成人数为奇数时自动附加 1 份（PRD §4.2.5）
- 儿童价：2-12 岁不占床，需关联成人（PRD §4.2.5）
- 超时未付：30 分钟后自动取消+释放库存（PRD §4.2.5）
- 支付幂等：DB 唯一约束 + Redis 去重（research.md）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS3（完整预订流程）和 VS4（支付超时）
3. Checkpoint：用户可从产品详情完成预订→支付全流程，单房差和儿童价计算正确，超时自动取消生效
```

### Phase 6：US4 订单管理

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 6（US4 订单管理）的全部任务（T097-T105c）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US4 验收场景，FR-017~FR-021）
3. specs/001-domestic-tour-mvp/contracts/order-api.yaml（退款相关端点）
4. specs/001-domestic-tour-mvp/data-model.md（refund_rule、refund_record 表，订单状态机 9 状态映射）
5. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 6 部分）
6. docs/travel_booking_system_v3.agent.final.md §4.2.4（订单管理）、§4.2.5（退改规则）、§6.2.3（退改审核）、§6.2.4（退改阶梯费率表 6-6）

Phase 6 包含：
- 后端：退改规则引擎（阶梯费率匹配）、退款服务（原路退回）、退款 API、订单状态自动流转、评价提交 API
- Web：订单列表页（6 状态 Tab）、订单详情页、退款申请组件、评价表单组件
- 小程序：订单列表、订单详情

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS5（退款流程）
3. Checkpoint：用户可查看订单、申请退款、退款金额按阶梯费率正确计算、可提交评价
```

### Phase 7：US5 后台产品管理

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 7（US5 后台产品管理）的全部任务（T106-T116）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US5 验收场景，FR-007~FR-013）
3. specs/001-domestic-tour-mvp/contracts/admin-api.yaml（产品管理相关端点）
4. specs/001-domestic-tour-mvp/data-model.md（product 状态机 5 状态、departure_date、price_rule 表）
5. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 7 部分）
6. docs/travel_booking_system_v3.agent.final.md §6.1.1（境内游产品发布）、§6.1.8（产品审核流程）、§6.1.9（价格日历管理）、§6.1.10（库存管理）

Phase 7 包含：
- 后端：产品 CRUD、行程服务、价格日历（5 种批量调价模式）、团期/库存管理、产品审核流程（5 状态：draft→pending_review→approved/suspended/change_pending_review）
- 后台前端：产品多步表单、行程编辑器、价格日历组件、产品审核页

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS6（后台产品管理）
3. Checkpoint：供应商可创建产品→提交审核→运营审核通过→C 端可见
```

### Phase 8：US6 后台订单管理

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 8（US6 后台订单管理）的全部任务（T117-T124）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US6 验收场景，FR-020~FR-021）
3. specs/001-domestic-tour-mvp/contracts/admin-api.yaml（订单/退款管理端点）
4. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 8 部分）
5. docs/travel_booking_system_v3.agent.final.md §6.2.1（订单列表与查询）、§6.2.3（退改审核流程）、§6.2.4（退改规则配置）

Phase 8 包含：
- 后端：后台订单查询（多维度筛选）、退款审核（分级审批：≤1000 运营/1000-5000 财务主管/>5000 总监）、退改规则模板 CRUD
- 后台前端：订单列表页、订单详情页、退款审核页、退改规则编辑器

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS7（退款审核）
3. Checkpoint：运营可搜索订单、审核退款（分级审批生效）、配置退改规则模板
```

### Phase 9：US7 权限管理

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 9（US7 基础权限管理）的全部任务（T125-T133b）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US7 验收场景，FR-026~FR-028, FR-030）
3. specs/001-domestic-tour-mvp/contracts/admin-api.yaml（用户/角色/权限/菜单端点）
4. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 9 部分）
5. .specify/memory/constitution.md（Principle III MFA 要求）

Phase 9 包含：
- 后端：管理员用户 CRUD、角色 CRUD、权限管理、RBAC 服务（菜单树）、供应商数据隔离中间件
- 后台前端：用户管理页、角色管理页、权限树编辑器、MFA 注册/验证组件

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 VS8（RBAC 权限控制）
3. Checkpoint：管理员可创建用户、分配角色、用户仅见授权菜单、供应商数据隔离生效、MFA 验证弹窗正常
```

### Phase 10：前端增强

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 10（前端增强）的全部任务（T134-T139）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/spec.md（US2 首页相关验收场景）
3. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 10 部分）

Phase 10 包含：Banner 管理 API、热门目的地 API、首页动态内容对接、个人中心完善、图片上传服务（OSS STS）、响应式设计。

完成后：
1. 将已完成任务标记为 [X]
2. Checkpoint：首页展示动态 Banner 和热门目的地，搜索联想可用，个人中心完整，移动端响应式正常
```

### Phase 11：集成测试与安全加固

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 11（集成测试与安全加固）的全部任务（T140-T148）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/quickstart.md（全部验证场景 VS1-VS8）
3. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 11 部分）
4. .specify/memory/constitution.md（Principle III 安全基线逐项检查）

Phase 11 包含：4 个集成测试（用户流程/预订流程/退款流程/支付幂等）、TLS 1.3 验证、字段加密验证、审计日志覆盖验证、密码策略验证、quickstart 全场景验证。

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 全部 VS1-VS8 场景，确认全部通过
3. Checkpoint：所有集成测试通过，安全检查清单全部勾选
```

### Phase 12：部署与运维

```
/speckit-implement

请依照TDD模式实现 tasks.md 中 Phase 12（部署与运维）的全部任务（T149-T157）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/001-domestic-tour-mvp/plan.md（部署架构、CI/CD 方案）
3. specs/001-domestic-tour-mvp/tasks.md（仅 Phase 12 部分）
4. docs/travel_booking_system_v3.agent.final.md §10.4.2（监控告警，表 9-5 的 16 项指标和阈值）

Phase 12 包含：WinSW 服务配置、Traefik 配置（TLS 1.3）、GitHub Actions CI/CD、部署脚本、Prometheus 指标端点、数据库备份脚本、Grafana 仪表盘、Prometheus 告警规则、Windows Exporter。

完成后：
1. 将已完成任务标记为 [X]
2. Checkpoint：服务可作为 Windows 服务运行，Traefik 路由正确，CI/CD 流水线可用，监控告警就绪
```

---

**全部 Phase 完成后**，运行 `/speckit-converge` 检查是否有遗漏任务，然后进入步骤 8 验收检查。

---

### 步骤 8：MVP 交付验收检查

**Skill**：`/speckit-checklist`

**必读文档**：
- `specs/001-domestic-tour-mvp/spec.md`（MVP 规格，验收标准来源）
- `specs/001-domestic-tour-mvp/contracts/`（API 契约，对照检查端点实现完整性）
- `specs/001-domestic-tour-mvp/quickstart.md`（验证场景，对照检查端到端流程）
- PRD §4.1, §4.2（对照检查功能完整性）
- PRD §10（对照检查安全合规和性能基线）
- `.specify/memory/constitution.md`（宪法合规检查）

**Prompt**：

```
/speckit-checklist

请为 MVP 交付生成验收检查清单。

执行前请先阅读以下文档：
1. specs/001-domestic-tour-mvp/spec.md（MVP 规格）
2. specs/001-domestic-tour-mvp/contracts/（API 契约，验证每个端点是否实现）
3. specs/001-domestic-tour-mvp/quickstart.md（验证场景，验证端到端流程是否通过）
4. .specify/memory/constitution.md（项目宪法）
5. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.1 通用功能（用户体系完整性）
   - §4.2 境内游跟团游（产品/预订/订单流程完整性）
   - §4.2.5 业务规则（单房差、儿童价、超时未付、退改规则）
   - §10 非功能需求（安全合规、性能基线）

## 检查维度

### 功能完整性
- 用户注册登录（手机号+验证码、微信授权）是否完整实现
- 实名认证流程是否完整
- 产品搜索/筛选/详情是否完整
- 预订流程四步向导是否完整
- 支付流程（支付宝+微信）是否端到端打通
- 订单管理（列表/详情/状态流转）是否完整
- 退款流程是否完整
- 后台产品管理（发布/审核/价格/库存）是否完整
- 后台订单管理（查询/处理/退改审核）是否完整
- RBAC 权限体系是否完整

### 安全合规（参考 PRD §10.1 和宪法 Principle III）
- 密码策略是否符合等保三级（8位+复杂度+90天有效期）
- 登录失败锁定是否生效（5次/15分钟）
- TLS 1.3 是否全站启用
- JWT RS256 签名是否正确实现
- 字段级加密（身份证号、手机号）是否生效
- 审计日志是否覆盖所有关键操作
- 敏感信息脱敏是否在 API 响应和日志中双重实施

### 性能基线（参考 PRD §10.2 表9-2）
- 产品列表页 P99 是否 ≤200ms
- 订单确认 P99 是否 ≤500ms
- 数据库查询 P99 是否 ≤100ms
- 缓存命中率是否达到预期

### 数据完整性（参考 PRD §12）
- 库存预扣/释放机制是否正确
- 订单状态机流转是否完整（参考 PRD 表6-5）
- 退款金额计算是否正确（参考 PRD §6.2.4 表6-6）
- 多租户数据隔离是否生效

### 前端完整性（与后端同等重要）
- Web 销售平台：首页、产品列表、产品详情、预订流程、支付页、个人中心、订单管理是否全部实现
- 微信小程序：登录、产品浏览、预订、支付、订单管理是否全部实现
- 后台管理系统：产品管理、订单管理、退款审核、退改规则配置、用户/角色/权限管理是否全部实现
- 前端页面是否包含加载状态、空状态、错误状态三种状态处理
- API 对接是否完整（每个后端 API 是否都有对应的前端调用）
- 表单校验是否完整（客户端校验 + 服务端错误提示展示）
- 支付流程是否端到端打通（前端调起支付 → 后端创建支付单 → 回调处理 → 前端状态更新）
- 响应式布局是否适配（Web 端 PC + 移动端，小程序端适配不同屏幕尺寸）
- 三端代码是否都有实际可运行的页面（不是空壳或占位符）

请生成结构化的检查清单文件。
```

---

## Phase 3：一期规格与实施

### 步骤 9：一期功能规格定义

**Skill**：`/speckit-specify`

**必读文档**：
- PRD §4.3 出境游跟团游（签证服务、护照管理、行前信息）
- PRD §5 支付系统（银联支付、定金+尾款模式）
- PRD §6 后台管理系统（供应商管理、财务管理、营销管理）
- PRD §7 供应商/开放平台（入驻、工作台、佣金结算）
- PRD §8 二级分销功能（分销关系、佣金管理、推广跟踪）
- PRD §11 外部接口（支付接口对比、消息推送）

**Prompt**：

```
/speckit-specify

一期功能规格定义：出境游 + 供应商开放平台 + 分销体系。

执行前请先阅读以下 PRD 章节（docs/travel_booking_system_v3.agent.final.md）：
- §4.3 出境游跟团游（签证服务交易闭环、护照管理、行前信息服务）
- §5 支付系统（§5.1 银联支付接入、§5.2.2 定金+尾款模式）
- §6 后台管理系统（§6.3 财务管理、§6.5 营销管理）
- §7 供应商/开放平台（§7.1 入驻、§7.2 工作台、§7.3 佣金结算）
- §8 二级分销功能（§8.1-§8.7 全部）
- §11 外部接口（§11.1 支付接口、§11.3 消息推送）

同时阅读 .specify/memory/constitution.md 和已完成的 specs/001-domestic-tour-mvp/spec.md（MVP 规格，确保一期与 MVP 的衔接）。

## 功能概述

一期在 MVP 基础上扩展三大核心能力：
1. 出境游业务线（签证服务交易闭环）
2. 供应商开放平台（入驻/审核/结算）
3. 二级分销体系

## 核心用户故事

### US1：出境游产品与预订
- 作为消费者，我可以浏览和筛选出境游产品（按国家/地区、签证类型）
- 作为消费者，我可以查看签证信息（类型、办理周期、材料清单）
- 作为消费者，我在预订时需要填写护照信息（系统校验有效期覆盖回程后6个月）
- 作为消费者，我可以选择签证代办服务
- 作为消费者，我可以跟踪签证办理进度
→ 详细流程参考 PRD §4.3.1-§4.3.5，签证闭环参考 PRD §4.3.4 表4-5

### US2：供应商入驻与管理
- 作为供应商，我可以在线提交入驻申请（企业信息、资质文件）
- 作为供应商，我可以在工作台发布和管理产品
- 作为供应商，我可以在工作台处理订单和退改申请
- 作为供应商，我可以查看结算单和申请提现
- 作为运营人员，我可以审核供应商入驻申请
- 作为运营人员，我可以配置佣金规则
→ 详细功能参考 PRD §7.1 入驻流程、§7.2 工作台（表7-1）、§7.3 佣金结算

### US3：二级分销
- 作为分销商，我可以申请入驻（个人/企业两种类型）
- 作为分销商，我可以为产品生成推广链接和二维码
- 作为一级分销商，我可以邀请二级分销商加入团队
- 作为分销商，我可以查看佣金明细和申请提现
- 作为运营人员，我可以管理分销商（审核/等级/状态）
→ 详细功能参考 PRD §8.2 分销商管理、§8.3 推广与跟踪、§8.4 佣金管理

### US4：支付扩展
- 作为消费者，我可以使用银联支付
- 作为消费者，我可以选择定金+尾款支付模式
- 作为消费者，我可以申请部分退款
→ 详细接口参考 PRD §5.1.3 银联支付、§5.2.2 定金+尾款模式、§5.3 退款管理

### US5：营销系统
- 作为消费者，我可以领取和使用优惠券
- 作为运营人员，我可以创建促销活动（限时特惠/满减/早鸟优惠）
→ 详细功能参考 PRD §6.5.2 优惠券管理（表6-9）、§6.5.3 促销活动管理

## 架构变更
- 订单服务和支付服务从单体拆分为独立部署单元
- 引入 NATS 消息队列处理异步事件
- 引入 Meilisearch 替代数据库全文搜索
- 新增抖音小程序

## 前端页面清单（一期新增）

### Web 销售平台新增
- 出境游产品列表/详情页（签证信息卡片、护照信息填写、签证进度跟踪）
- 优惠券领取/使用页面

### 微信小程序新增
- 出境游预订流程（护照信息填写、签证代办选择）
- 签证进度查询页

### 抖音小程序（新增端）
- 与微信小程序共享代码基，通过条件编译适配抖音 API
- 核心页面：登录、产品列表/详情、预订、订单管理

### 后台管理系统新增
- 供应商入驻审核页
- 供应商工作台（产品管理、订单处理、结算查看、提现申请）
- 财务管理页（支付流水、退款管理、供应商结算单、发票管理）
- 分销商管理页（分销商列表、审核、等级调整、佣金结算审核）
- 营销管理页（优惠券创建/发放、促销活动配置）
- 分销商中心（Web + 小程序：推广链接生成、佣金明细、团队管理、提现）

请基于以上信息生成功能规格文档。确保：
- 签证服务闭环（PRD §4.3.4 表4-5）的 15 个功能点全部覆盖
- 分销佣金计算规则（PRD §8.7.1）和防薅羊毛规则（PRD §8.7.2）明确写入 spec
- 供应商结算流程（PRD §7.3.2）的五步流程完整描述
- 每个用户故事必须同时定义前端页面和后端 API，禁止只定义 API 不定义页面
- 一期新增的所有前端平台（抖音小程序、供应商工作台、分销商中心）必须有完整的页面清单
```

---

### 步骤 10：一期实施计划

**Skill**：`/speckit-plan`

**必读文档**：
- `specs/002-outbound-supplier-distribution/spec.md`（一期规格）
- PRD §3 系统架构（微服务划分）
- PRD §5 支付系统（支付渠道技术参数对比表5-1）
- PRD §11 外部接口（支付接口详情、消息推送方案）
- PRD §12 数据库设计（新增实体关系）

**Prompt**：

```
/speckit-plan

请为一期（出境游+供应商开放平台+分销体系）制定实施计划。

执行前请先阅读以下文档：
1. specs/002-outbound-supplier-distribution/spec.md（一期功能规格）
2. .specify/memory/constitution.md（项目宪法）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §3 系统架构（§3.1.2 微服务划分）
   - §5 支付系统（§5.1 支付渠道接入，表5-1 三大支付渠道技术参数对比）
   - §11 外部接口（§11.1 支付接口详情、§11.3 消息推送接口）
   - §12 数据库设计（新增供应商、分销、签证相关实体）

## 架构变更

### 服务拆分
- 从 Gin 单体拆分为独立服务：
  - user-service（用户服务）
  - product-service（产品服务）
  - order-service（订单服务）
  - payment-service（支付服务）
  - distribution-service（分销服务，新增）
- 各服务通过 NATS 消息队列异步通信
- Traefik 作为 API 网关统一入口

### 新增组件
- Meilisearch：产品搜索索引
- NATS：订单状态变更通知、支付回调异步处理、短信推送
- Consul：服务注册与发现

### 数据库变更
- 新增分销相关表：distributor、distributor_relation、commission_record、withdrawal_record
- 新增供应商相关表：supplier、supplier_qualification、settlement_statement、commission_rule
- 新增签证相关表：visa_order、visa_material、visa_progress

### 新增支付渠道
- 银联支付（网关支付 + WAP 支付）
- 定金+尾款支付模式

### 新增前端
- 抖音小程序（Uni-App 条件编译）
- 供应商工作台（Vue 3 + Element Plus）
- 分销商中心（Web + 小程序）

请生成详细的实施计划。
```

---

### 步骤 11：一期任务拆解

**Skill**：`/speckit-tasks`

**必读文档**：
- `specs/002-outbound-supplier-distribution/spec.md`（一期规格）
- `specs/002-outbound-supplier-distribution/plan.md`（一期实施计划）
- `specs/002-outbound-supplier-distribution/data-model.md`（一期数据模型，新增供应商/分销/签证表）
- `specs/002-outbound-supplier-distribution/contracts/`（一期 API 契约）
- `specs/002-outbound-supplier-distribution/research.md`（一期技术决策）
- PRD §7, §8（确认供应商和分销功能点的完整性）

**Prompt**：

```
/speckit-tasks

请根据一期的 spec.md、plan.md 和相关设计文档生成可执行的任务列表。

执行前请先阅读以下文档：
1. specs/002-outbound-supplier-distribution/spec.md（一期功能规格）
2. specs/002-outbound-supplier-distribution/plan.md（一期实施计划）
3. specs/002-outbound-supplier-distribution/data-model.md（一期数据模型）
4. specs/002-outbound-supplier-distribution/contracts/（一期 API 契约）
5. specs/002-outbound-supplier-distribution/research.md（一期技术决策）
6. .specify/memory/constitution.md（项目宪法）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §7 供应商/开放平台（确认入驻/工作台/结算功能点完整性）
   - §8 二级分销功能（确认分销商管理/推广/佣金功能点完整性）

## 阶段结构建议

- Phase 1：服务拆分基础设施（NATS、Consul、服务间通信框架）
- Phase 2：出境游产品与预订（US1）
- Phase 3：供应商入驻与管理（US2）
- Phase 4：二级分销体系（US3）
- Phase 5：支付扩展 - 银联+定金尾款（US4）
- Phase 6：营销系统（US5）
- Phase 7：Meilisearch 搜索集成
- Phase 8：抖音小程序
- Phase 9：供应商工作台前端
- Phase 10：分销商中心前端
- Phase 11：集成测试与安全加固（MFA、WAF、异地备份）
- Phase 12：部署与监控（Prometheus + Grafana + Jaeger）

请生成完整的 tasks.md。
```

---

### 步骤 12：一期跨文档一致性分析

**Skill**：`/speckit-analyze`

**必读文档**：
- `specs/002-outbound-supplier-distribution/spec.md`, `plan.md`, `tasks.md`
- `specs/002-outbound-supplier-distribution/data-model.md`（一期数据模型）
- `specs/002-outbound-supplier-distribution/contracts/`（一期 API 契约）
- PRD §4.3, §7, §8（对照功能覆盖度）
- PRD §11（对照外部接口集成完整性）

**Prompt**：

```
/speckit-analyze

请对一期的 spec.md、plan.md、tasks.md 进行跨文档一致性分析。

执行前请先阅读以下文档：
1. specs/002-outbound-supplier-distribution/spec.md, plan.md, tasks.md
2. specs/002-outbound-supplier-distribution/data-model.md（一期数据模型）
3. specs/002-outbound-supplier-distribution/contracts/（一期 API 契约）
4. .specify/memory/constitution.md（项目宪法）
5. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.3 出境游跟团游（签证闭环 15 个功能点是否覆盖）
   - §7 供应商/开放平台（入驻/工作台/结算是否完整）
   - §8 二级分销（分销商管理/推广/佣金是否完整）
   - §11 外部接口（支付接口、消息推送集成是否到位）

## 分析重点

1. **PRD 覆盖度**：spec.md 是否遗漏了 PRD §4.3/§7/§8 中的关键功能点
2. **需求覆盖**：所有功能需求是否在 tasks.md 中有对应任务
3. **架构变更验证**：服务拆分方案是否在 tasks 中有对应的基础设施任务
4. **新增组件集成**：NATS、Meilisearch、Consul 的集成任务是否完整
5. **数据库迁移**：新增表和字段是否有对应的迁移任务
6. **前端覆盖**：供应商工作台、分销商中心、抖音小程序的任务是否完整
7. **安全增强**：MFA、WAF、异地备份等安全加固任务是否到位

请输出结构化分析报告。
```

---

### 步骤 13：一期代码实现

**Skill**：`/speckit-implement`

**执行策略**：按 Phase 分批实现，每个 Phase 单独一次会话。tasks.md 共 12 个 Phase（193 个任务），每次只实现一个 Phase 的全部任务，完成后标记 [X] 并运行对应的 Checkpoint 验证。

**通用必读文档**（每次会话都需阅读）：
- `specs/002-outbound-supplier-distribution/plan.md`（实施计划）
- `specs/002-outbound-supplier-distribution/tasks.md`（任务列表，定位到当前 Phase）
- `specs/002-outbound-supplier-distribution/data-model.md`（一期数据模型，新增供应商/分销/签证表结构）
- `.specify/memory/constitution.md`（编码规范和安全基线）

**通用实现要求**（适用于所有 Phase）：

1. 每完成一个任务，在 tasks.md 中标记为 [X]
2. 遵循 Go 编码规范：错误处理必须显式、zap 结构化日志、导出函数 godoc 注释、核心逻辑单元测试
3. 遵循前端编码规范：TypeScript 严格模式、组件 PascalCase、API 调用统一封装
4. 前端页面必须包含三种状态：Loading、正常显示、空状态/错误状态
5. 表单页面必须包含客户端校验（身份证号、护照号、手机号、银行卡号、必填项）
6. 小程序页面必须使用 `#ifdef` 条件编译处理平台特有 API（微信/抖音）
7. 后台管理页面必须实现动态权限路由和按钮级权限控制
8. 供应商工作台必须实现 tenant_id + supplier_id 双重数据隔离
9. 分销商中心必须实现推广链接生成、二维码下载、佣金明细展示
10. 签证进度跟踪页面必须展示五节点状态机（待提交→审核中→已送签→已出签/已拒签）
11. 禁止只提交后端代码不提交前端代码

**代码结构（参考）**：

```
backend/
  /cmd/
    /user-service/main.go
    /product-service/main.go
    /order-service/main.go
    /payment-service/main.go
    /distribution-service/main.go
  /internal/
    /user/                       # 用户模块
    /product/                    # 产品模块（含出境游扩展）
      /domain/outbound.go        # 出境游产品模型
      /domain/visa_info.go       # 签证信息模型
    /order/                      # 订单模块（含签证域）
      /domain/visa_order.go      # 签证订单模型
      /domain/deposit_order.go   # 定金+尾款模型
    /payment/                    # 支付模块
      /gateway/unionpay.go       # 银联网关适配器
      /service/deposit_service.go # 定金+尾款服务
    /supplier/                   # 供应商域（新增）
      /domain/supplier.go
      /domain/settlement.go
      /domain/commission_rule.go
      /service/settlement_service.go
    /distribution/               # 分销域（新增，独立服务）
      /domain/distributor.go
      /domain/commission.go
      /domain/promotion_link.go
      /domain/anti_fraud.go
      /service/commission_service.go
      /service/anti_fraud_service.go
    /marketing/                  # 营销域（新增）
      /domain/coupon.go
      /domain/promotion_activity.go
    /shared/                     # 共享内核
      /middleware/               # 中间件（鉴权/限流/审计/供应商隔离）
      /event/                    # NATS 事件定义
      /encryption/               # AES-256-GCM 加密
      /errors/                   # 统一错误码
  /migrations/                   # 数据库迁移（6 个 SQL 文件）
  /api/openapi/v2/               # OpenAPI 契约（5 个 YAML）
frontend/
  /web/                          # Nuxt.js Web 前端
    /pages/outbound/             # 出境游页面（新增）
    /pages/coupon/               # 优惠券页面（新增）
    /pages/distributor/          # 分销商中心（新增）
    /components/visa/            # 签证组件（新增）
  /admin/                        # Vue 3 后台管理
    /views/supplier/             # 供应商管理（新增）
    /views/supplier-workspace/   # 供应商工作台（新增）
    /views/distribution/         # 分销管理（新增）
    /views/finance/              # 财务管理（新增）
    /views/marketing/            # 营销管理（新增）
    /views/visa/                 # 签证管理（新增）
  /miniprogram/                  # Uni-App 小程序
    /pages/outbound/             # 出境游页面（新增）
    /pages/visa/                 # 签证页面（新增）
    /pages/coupon/               # 优惠券（新增）
    /pages/distributor/          # 分销商中心（新增）
    /pages-douyin/               # 抖音特有页面（条件编译）
infra/
  /consul/                       # Consul 配置
  /traefik/                      # Traefik 路由配置
  /nats/                         # NATS 配置
  /meilisearch/                  # Meilisearch 索引配置
  /winsw/                        # WinSW 服务注册配置
```

---

**以下为各 Phase 的独立 Prompt，每次复制一个发送：**

### Phase 1：服务拆分基础设施

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 1（服务拆分基础设施）的全部任务（T001-T020）。

执行前先阅读：
1. specs/002-outbound-supplier-distribution/plan.md（§Implementation Phases Phase 1）
2. specs/002-outbound-supplier-distribution/data-model.md（全部 6 个迁移文件对应的表结构）
3. specs/002-outbound-supplier-distribution/research.md（R-001 微服务拆分策略、R-002 NATS 使用模式）
4. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 1 部分）
5. .specify/memory/constitution.md（Principle II DDD 服务边界、Principle III 安全基线）

Phase 1 包含：
- 基础设施：Consul 集群部署+Go 客户端、NATS+JetStream 部署+Go 客户端、Meilisearch 部署+Go 客户端、Traefik 路由配置
- 事件总线：NATS 主题定义、事件 DTO、发布/订阅封装（佣金计算/签证状态变更/对账任务三类事件）
- 数据库迁移：6 个 SQL 文件（outbound/supplier/distribution/visa/marketing/payment_extension）
- 服务拆分：user/product/order/payment 从单体拆出为独立服务，distribution-service 新建骨架
- 共享包：中间件（鉴权/限流/审计/供应商隔离）、统一错误码、AES-256-GCM 加密工具
- API 网关：OpenAPI v2 聚合文档

⚠️ 关键约束：
- 所有服务必须注册到 Consul 并暴露 /health 和 /ready 端点
- NATS 事件使用 JSON 格式，定义统一信封结构（event_type, payload, timestamp, trace_id）
- 数据库迁移必须与 data-model.md 表结构完全一致
- 服务拆分必须保持 API 兼容性，已有 MVP 前端无需改动

完成后：
1. 将已完成任务标记为 [X]
2. 验证：5 个服务能独立启动、注册 Consul、通过 NATS 收发消息
3. Checkpoint：所有基础组件就绪，用户故事可以开始实现
```

### Phase 2：出境游产品与预订 [US1]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 2（出境游产品与预订）的全部任务（T021-T055）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/002-outbound-supplier-distribution/spec.md（US1 验收场景，FR-101~FR-124，签证闭环 F-V-001~F-V-015）
3. specs/002-outbound-supplier-distribution/contracts/visa-api.yaml（签证服务 API 端点定义）
4. specs/002-outbound-supplier-distribution/data-model.md（country、visa_material_template、visa_order、visa_material、visa_progress 表，product 表出境游扩展字段）
5. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 2 部分）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.3.1 产品列表与筛选（表4-4，7个出境游特有筛选维度）
   - §4.3.2 产品详情页（签证信息卡片内容）
   - §4.3.3 预订流程（五步向导，护照校验规则）
   - §4.3.4 签证服务交易闭环（表4-5，15个功能点 F-V-001~F-V-015）
   - §4.3.5 行前信息服务（表4-6，12个功能点 F-O-P01~F-O-P12）
   - §4.3.6 业务规则（护照有效期规则、申根保险规则、签证材料提交时效）

Phase 2 包含：
- 后端：
  - 出境游产品模型（Country/VisaInfo/VisaMaterialTemplate/Product 扩展）
  - 出境游产品列表 API（大洲→国家层级树、签证类型、国际口岸、天数筛选）
  - 出境游产品详情 API（签证信息卡片、行前服务数据）
  - 护照信息管理 API（CRUD + OCR 识别 + 有效期≥6个月校验）
  - 出境游预订 API（五步向导：选团期→填护照→选签证代办→附加服务→确认）
  - 签证订单模型（五节点状态机：pending_submit→reviewing→submitted→approved/rejected）
  - 签证材料管理 API（上传≤10MB、按职业生成清单、完整性预审）
  - 签证进度跟踪 API（状态变更→NATS 事件→通知）
  - 签证通知服务（NATS 消费者：短信+站内信）
  - 签证历史+到期提醒（Asynq 定时任务，90天提醒）
  - 签证申请表动态字段生成服务
  - 行前信息服务 API（入境政策/材料/入境卡/海关/航班/天气/紧急联系）
- Web 前端：
  - 出境游产品列表页（出境游专属筛选栏、签证类型标签、产品卡片）
  - 出境游产品详情页（签证信息卡片、国际航班信息、出境专属 FAQ）
  - 出境游预订五步向导页（护照表单+OCR、签证代办选择、附加服务、确认支付）
  - 签证进度页（五节点进度条、材料上传/审核反馈、物流跟踪）
  - 行前服务页（入境政策/入境卡模板/航班动态/行前清单）
- 小程序前端：
  - 出境游产品列表/详情/预订页面（小程序适配版本）
  - 签证进度查询页、签证材料上传页
- 后台前端：
  - 签证订单管理页（列表、状态筛选）
  - 签证材料审核页（查看材料、逐条反馈、推进状态）

⚠️ 关键业务规则（必须正确实现）：
- 护照有效期校验：覆盖回程日期后≥6个月（PRD §4.3.6）
- 签证材料清单：按职业类型动态生成（在职/自由职业/退休/学生/儿童，PRD §4.3.4）
- 签证五节点状态机：待提交→审核中→已送签→已出签/已拒签（PRD §4.3.4）
- 签证状态变更通知：短信+站内信双通道（PRD §4.3.4 F-V-010）
- 拒签退款保障：标注拒签退款条件（PRD §4.3.4 F-V-015）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 Scenario 1（出境游产品浏览与签证信息）和 Scenario 2（出境游预订与签证代办）
3. Checkpoint：出境游产品浏览→预订→签证全流程可独立测试
```

### Phase 3：供应商入驻与管理 [US2]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 3（供应商入驻与管理）的全部任务（T056-T076）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，Principle III 数据隔离要求）
2. specs/002-outbound-supplier-distribution/spec.md（US2 验收场景，FR-125~FR-136）
3. specs/002-outbound-supplier-distribution/contracts/supplier-api.yaml（供应商 API 端点定义）
4. specs/002-outbound-supplier-distribution/data-model.md（supplier、supplier_qualification、settlement_statement、commission_rule 表）
5. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 3 部分）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §7.1.1 入驻申请（申请信息采集范围）
   - §7.1.2 资质审核（二级审核制，初审2工作日/复审1工作日）
   - §7.1.3 合同签署（CA 认证电子签章，7日提醒+30日关闭）
   - §7.2 供应商工作台（表7-1，四大功能域：产品/订单/结算/统计）
   - §7.3.1 佣金规则配置（比例佣金/固定佣金/阶梯佣金）
   - §7.3.2 结算周期与流程（表7-2，五步流程：生成→核对→确认→打款→归档）

Phase 3 包含：
- 后端：
  - 供应商域模型（Supplier/SupplierQualification/SettlementStatement/CommissionRule）
  - 供应商数据隔离中间件（tenant_id + supplier_id，RLS 策略）
  - 入驻申请 API（multipart 表单、资料校验、申请编号 APP-YYYYMMDD-NNNN）
  - 二级审核 API（初审/复审、超时告警 Asynq、三种结果：通过/拒绝/退回修改）
  - 电子合同服务（模板管理、PDF 生成、CA 签章适配器、7日提醒+30日关闭超时）
  - 工作台产品管理 API（发布/编辑/上下架/团期/库存/审核追踪）
  - 工作台订单处理 API（列表/确认/拒绝/详情/退改，数据隔离）
  - 结算五步流程服务（自动生成 PDF→7日核对→付款审批→打款→归档）
  - 提现管理 API（申请/审批/打款记录）
  - 佣金规则配置 API（品类级/供应商级、阶梯佣金率、审批流程）
  - 数据统计 API（销量/销售额/评价，Asynq 预聚合）
- Web 前端：
  - 供应商入驻申请页（多步骤表单、自动保存、申请进度查询）
- 后台前端：
  - 供应商入驻审核页（审核列表、资料预览含资质文件放大、通过/拒绝/退回修改）
  - 供应商管理页（列表/详情/状态管理/佣金配置）
- 供应商工作台前端：
  - 登录页（手机号+验证码）
  - 独立布局（侧边栏菜单、与运营后台隔离）
  - 独立路由配置（supplier_id 权限控制）

⚠️ 关键业务规则：
- 供应商数据隔离：通过 tenant_id + supplier_id 双重过滤，RLS 策略强制执行（PRD §7.2）
- 结算五步流程：生成→核对→确认→打款→归档，每步有明确状态和超时规则（PRD §7.3.2）
- 佣金规则优先级：品类级默认 + 供应商级覆盖（PRD §7.3.1）
- 审核超时告警：初审 2 工作日、复审 1 工作日，超时自动升级（PRD §7.1.2）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 Scenario 3（供应商入驻全流程）
3. Checkpoint：供应商入驻→审核→合同签署→工作台登录可独立测试
```

### Phase 4：二级分销体系 [US3]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 4（二级分销体系）的全部任务（T077-T108）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/002-outbound-supplier-distribution/spec.md（US3 验收场景，FR-137~FR-160，含佣金计算规则和防薅羊毛规则）
3. specs/002-outbound-supplier-distribution/contracts/distribution-api.yaml（分销 API 端点定义）
4. specs/002-outbound-supplier-distribution/data-model.md（distributor、distributor_relation、promotion_link、commission_detail、withdrawal_record、promotion_click 表）
5. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 4 部分）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §8.1 分销体系概述（二级分销模式定义、分销关系链）
   - §8.2 分销商管理（入驻申请/审核/等级/状态/邀请机制）
   - §8.3 推广与跟踪（推广链接/二维码/订单跟踪/推广素材）
   - §8.4 佣金管理（规则配置/计算/冻结解冻/明细）
   - §8.5 分销商 C 端功能（中心/推广/团队/提现/看板）
   - §8.6 后台分销管理（列表/结算审核/报表/规则配置/订单查询）
   - §8.7 业务规则（§8.7.1 佣金计算规则、§8.7.2 防薅羊毛规则、§8.7.3 退款退佣规则、§8.7.4 佣金结算周期）

Phase 4 包含：
- 后端：
  - 分销域模型（Distributor/DistributorRelation/CommissionDetail/PromotionLink/WithdrawalRecord/PromotionClick）
  - 分销商入驻 API（个人/企业、身份证/营业执照/银行卡自动校验）
  - 分销商审核 API（通过/拒绝/转补充材料、分销编码 8 位生成）
  - 协议签署 API（签署记录、15天待激活超时自动拒绝 Asynq）
  - 邀请机制 API（邀请链接/邀请码、二级关系绑定）
  - 推广链接 API（短链接+二维码 3 尺寸含 Logo、URL+Cookie 30天双轨跟踪）
  - 分销订单跟踪（订单记录 distributor_id_l1/l2、点击/转化统计）
  - 佣金规则配置 API（三级优先级：产品>品类>全局，5分钟缓存刷新）
  - 佣金计算引擎（NATS 消费者异步计算、基数/比例/归属/上限规则、50% 封顶强制执行）
  - 佣金冻结/解冻服务（T+N：境内7天/出境15天/邮轮15天，自动解冻 Asynq）
  - 佣金退款追回服务（全额/部分、冻结期内/外处理）
  - 分销商提现 API（≥100元、审核、高级分销商 T+3 加速）
  - 防薅羊毛引擎（自购禁止、身份隔离、设备关联30天、IP频率10/h、违规处罚）
  - 分销商等级服务（普通/高级、90天自动升降级 Asynq）
  - 分销商中心 API（概览/推广/团队/佣金明细/提现/业绩看板）
  - 后台管理 API（分销商列表/审核/冻结/注销、佣金结算审核/批量打款、规则配置、数据报表）
- 分销商中心前端（Web）：
  - 入驻申请页（个人/企业类型选择）
  - 登录页、布局（侧边栏导航）
  - 首页数据概览（累计/可提现/冻结、快捷入口、公告）
  - 我的推广页（产品列表、链接/二维码管理、数据统计）
  - 我的团队页（成员列表、业绩汇总、邀请、排行榜）
  - 佣金明细页（列表、筛选导出、一级/二级标签）
  - 佣金提现页（余额、申请、历史）
  - 业绩看板页（趋势图表、产品排行、渠道分析）
- 后台前端：
  - 分销商列表页（按类型/等级/状态筛选、详情、操作）
  - 分销商审核页（申请列表、资料预览、通过/拒绝/补充材料）
  - 佣金结算审核页（提现列表、确认打款/批量打款/拒绝）
  - 分销规则配置页（三级佣金配置、结算规则、变更日志）
  - 分销数据报表页（订单统计、佣金支出、活跃度分析）

⚠️ 关键业务规则（必须正确实现）：
- 佣金计算基数 = 实付金额（扣除优惠券/积分/满减后）（PRD §8.7.1）
- 一级佣金比例 ≥ 二级佣金比例（系统强制校验）（PRD §8.7.1）
- 单笔订单总佣金 ≤ 实付金额的 50%（PRD §8.7.1）
- 自购禁止：分销商点击自己推广链接下单，自动清除推广关联（PRD §8.7.2）
- 设备关联：同一设备 30 天内关联多账号检测（PRD §8.7.2）
- IP 频率：同 IP 同链接 1 小时 >10 次点击触发反作弊（PRD §8.7.2）
- 退款退佣：全额退款全额追回，部分退款按比例追回（PRD §8.7.3）
- 佣金结算周期：境内 T+7、出境 T+15、邮轮 T+15（PRD §8.7.4）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 Scenario 4（二级分销全流程）
3. Checkpoint：分销商入驻→推广→佣金计算→提现全流程可独立测试
```

### Phase 5：支付扩展 - 银联+定金尾款 [US4]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 5（支付扩展）的全部任务（T109-T122）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，Principle III 支付安全要求）
2. specs/002-outbound-supplier-distribution/spec.md（US4 验收场景，FR-161~FR-168）
3. specs/002-outbound-supplier-distribution/contracts/payment-extension-api.yaml（支付扩展 API）
4. specs/002-outbound-supplier-distribution/data-model.md（main_order/payment_transaction 表新增字段）
5. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 5 部分）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §5.1.3 银联支付接入（网关支付/WAP支付/云闪付，RSA-SHA256 签名）
   - §5.2.2 定金+尾款模式（两笔独立支付方案，表5-2 对比）
   - §5.3 退款管理（全额/部分/多次部分退款，原路退回）
   - §5.4 财务对账（自动对账六步流程，差异处理表5-4）
   - §11.1.3 银联支付接口（接口参数、双重通知机制、Go SDK）

Phase 5 包含：
- 后端：
  - 银联支付网关适配器（smartwalle/unionpay SDK，网关支付 channelType=07 + WAP 支付 channelType=08）
  - 银联回调处理器（backUrl 确认依据/frontUrl 展示参考，验签，幂等）
  - 银联退款适配器（当日消费撤销实时到账/隔日退货 3-7 工作日）
  - 定金+尾款订单模型扩展（deposit_amount/balance_amount/balance_deadline）
  - 定金支付流程（创建定金支付订单，成功后状态→paid_deposit）
  - 尾款支付流程（创建尾款支付订单，Asynq 3天前提醒短信/站内信/小程序消息）
  - 尾款逾期处理（24h 宽限期→自动取消→库存释放→定金按退改规则退还）
  - 部分退款 API（金额校验、原路退回、累计退款不超实付）
  - 支付状态主动查询服务（所有 3 渠道，30s 未回调触发、60s 重试）
  - 对账系统扩展（银联对账文件解析、三方轧账）
- Web 前端：
  - 支付方式选择器扩展（新增银联支付选项：网关支付/云闪付）
  - 定金+尾款选择 UI（定金金额/尾款金额/截止日期/逾期说明）
  - 尾款提醒页面（已付定金、尾款倒计时、立即支付尾款按钮）
  - 部分退款申请页面（退款金额预览、原因选择、说明输入）
- 小程序前端：
  - 抖音支付适配（tt.pay API，条件编译 MP-TOUTIAO）

⚠️ 关键业务规则：
- 银联双重通知：后台通知（backUrl）为确认依据，前台通知（frontUrl）仅作展示（PRD §5.1.3）
- 定金比例：10%-50% 可配置，默认 30%（PRD §5.2.2）
- 尾款提醒：开放前 3 天短信/站内信/小程序消息三通道（PRD §5.2.2）
- 尾款逾期：截止日后 24 小时宽限期，自动取消+释放库存（PRD §5.2.2）
- 优惠券+定金模式：优惠金额在定金中扣除（spec 假设）
- 银联退款：当日消费撤销实时到账，隔日退货 3-7 工作日（PRD §11.1.3）
- 主动查询：所有渠道 30 秒未回调触发查询（spec FR-168）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 Scenario 5（银联支付）和 Scenario 6（定金+尾款）
3. Checkpoint：银联支付和定金+尾款模式可独立测试
```

### Phase 6：营销系统 [US5]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 6（营销系统）的全部任务（T123-T138）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/002-outbound-supplier-distribution/spec.md（US5 验收场景，FR-169~FR-176）
3. specs/002-outbound-supplier-distribution/contracts/marketing-api.yaml（营销 API）
4. specs/002-outbound-supplier-distribution/data-model.md（coupon、coupon_claim、promotion_activity 表）
5. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 6 部分）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.5.2 优惠券管理（表6-9，四种类型+配置参数）
   - §6.5.3 促销活动管理（限时特惠/满减/早鸟优惠）

Phase 6 包含：
- 后端：
  - 营销域模型（Coupon/CouponClaim/PromotionActivity）
  - 优惠券 CRUD API（四种类型：满减/折扣/现金/兑换，全部配置参数）
  - 优惠券发放 API（六种方式：系统推送/领券中心/商品挂载/活动赠送/分享裂变/兑换码）
  - 优惠券使用 API（下单选择校验、支付后核销、退款退回）
  - 促销活动引擎（限时特惠活动库存隔离、阶梯满减、早鸟折扣自动匹配）
  - 优惠券效果分析 API（发放量/领取量/核销量/核销率/GMV）
- Web 前端：
  - 领券中心页（可领取列表、一键领取）
  - 我的优惠券页（待使用/已使用/已过期 Tab）
  - 下单优惠券选择组件（按优惠金额排序、实时计算应付）
- 小程序前端：
  - 领券中心页、我的优惠券页
- 后台前端：
  - 优惠券管理页（创建表单、列表、效果分析）
  - 促销活动管理页（活动列表、创建/编辑表单）

⚠️ 关键业务规则：
- 折扣券必须设置折扣上限，防止过度优惠（PRD §6.5.2 表6-9）
- 优惠券状态机：未开始→待使用→已占用→已使用/已过期/已退还/已作废
- 限时特惠活动库存与日常库存隔离（PRD §6.5.3）
- 早鸟优惠按下单日期与出发日期差值自动匹配（PRD §6.5.3）
- 退款时优惠券按规则退回（全额退款退回、部分退款按平台规则）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 Scenario 7（优惠券领取与使用）
3. Checkpoint：优惠券和促销活动可独立测试
```

### Phase 7：Meilisearch 搜索集成

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 7（Meilisearch 搜索集成）的全部任务（T139-T144）。

执行前先阅读：
1. specs/002-outbound-supplier-distribution/plan.md（§Technical Context，Meilisearch 选型）
2. specs/002-outbound-supplier-distribution/research.md（R-003 Meilisearch 索引同步策略）
3. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 7 部分）
4. .specify/memory/constitution.md（技术栈约束：Meilisearch 1.19+）

Phase 7 包含：
- Meilisearch 产品索引 schema 设计（searchable/filterable/sortable 属性，覆盖境内/出境/邮轮）
- 索引初始化脚本
- 产品同步服务（Asynq 任务，产品 CRUD 时实时推送，<5s 延迟）
- 出境游搜索 handler（大洲/国家/签证类型/城市/天数过滤，Meilisearch 分面过滤）
- 搜索联想 API（热门目的地→产品名称→景点）
- 数据库降级搜索（Meilisearch 不可用时回退到 PostgreSQL tsvector）

⚠️ 关键约束：
- 搜索响应 <50ms（Meilisearch 基准）
- 同步延迟 <5s
- 必须有降级方案（Meilisearch 不可用时回退数据库搜索）

完成后：
1. 将已完成任务标记为 [X]
2. 验证：产品搜索响应 <50ms，多维度过滤可用，typo 容错生效
3. Checkpoint：搜索功能迁移至 Meilisearch
```

### Phase 8：抖音小程序

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 8（抖音小程序）的全部任务（T145-T150）。

执行前先阅读：
1. specs/002-outbound-supplier-distribution/spec.md（FR-183~FR-186，抖音小程序需求）
2. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 8 部分）
3. .specify/memory/constitution.md（前端技术栈：Uni-App Vue 3）

Phase 8 包含：
- Uni-App 条件编译配置（#ifdef MP-TOUTIAO）
- 抖音登录适配（tt.login、OpenID 获取、账号绑定/创建）
- 抖音支付适配（tt.pay API 集成）
- 核心页面条件编译适配（产品列表/详情/预订/订单/个人中心）
- 抖音小程序 manifest 配置
- 抖音平台审核提交

⚠️ 关键约束：
- 必须与微信小程序共享业务逻辑层，仅在平台 API 层做条件编译
- 抖音登录获取 OpenID，首次登录自动创建平台账号并绑定
- 同一手机号在微信和抖音登录应关联到同一平台账号

完成后：
1. 将已完成任务标记为 [X]
2. 验证：抖音小程序可登录、浏览产品、下单、支付、查看订单
3. Checkpoint：抖音小程序可提审（7-14 天审核周期）
```

### Phase 9：供应商工作台前端

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 9（供应商工作台前端）的全部任务（T151-T160）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，Principle III 安全要求）
2. specs/002-outbound-supplier-distribution/spec.md（US2 前端页面维度验收场景 #12-#18）
3. specs/002-outbound-supplier-distribution/contracts/supplier-api.yaml（供应商工作台 API）
4. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 9 部分）
5. docs/travel_booking_system_v3.agent.final.md §7.2 供应商工作台（表7-1，四大功能域）

Phase 9 包含：
- 供应商工作台登录页（手机号+验证码，与运营后台隔离）
- 独立布局组件（侧边栏菜单、供应商品牌展示）
- 独立路由配置（supplier_id 权限控制，仅可见自有数据）
- 产品管理页（产品列表、多步发布表单：基础信息→行程→价格→退改→库存）
- 订单处理页（订单列表、确认/拒绝操作、详情、退改处理）
- 结算对账页（结算单列表、明细查看、确认/异议、提现申请）
- 提现申请页（提现表单、历史记录）
- 收支明细页（每笔订单的佣金/应收/退款明细）
- 数据统计页（销量/销售额/趋势/评价数据）

⚠️ 关键约束：
- 供应商工作台与运营后台完全隔离（独立登录、独立菜单、独立数据视图）
- 所有数据查询必须携带 supplier_id 过滤，防止跨供应商数据泄露
- RBAC 权限控制：菜单可见性 + 按钮操作权限
- 页面必须包含 Loading/正常/空状态 三种状态

完成后：
1. 将已完成任务标记为 [X]
2. 验证：供应商可登录工作台，管理产品、处理订单、查看结算
3. Checkpoint：供应商工作台前端全部完成
```

### Phase 10：分销商中心前端

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 10（分销商中心前端）的全部任务（T161-T170）。

执行前先阅读：
1. specs/002-outbound-supplier-distribution/spec.md（US3 前端页面维度验收场景 #19-#30）
2. specs/002-outbound-supplier-distribution/contracts/distribution-api.yaml（分销商中心 API）
3. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 10 部分）
4. docs/travel_booking_system_v3.agent.final.md §8.5 分销商 C 端功能（中心/推广/团队/提现/看板）

Phase 10 包含：
- Web 分销商中心：
  - 入驻申请页（个人/企业类型选择、表单、证件上传）
  - 登录页（手机号+验证码）
  - 布局组件（侧边栏导航：首页/推广/团队/佣金/提现/设置）
  - 首页数据概览（累计佣金/可提现/冻结、快捷入口、公告）
  - 我的推广页（产品列表、链接/二维码管理、点击/订单数据统计）
  - 我的团队页（成员列表、业绩汇总、邀请链接/邀请码、排行榜）
  - 佣金明细页（列表、时间/品类/状态筛选、导出 Excel、一级/二级标签）
  - 佣金提现页（可提现余额、提现申请≥100元、选择银行卡、历史记录）
  - 业绩看板页（趋势折线图、数据汇总卡片、产品 TOP10 排行、渠道分析）
- 小程序分销商中心：
  - 首页/推广/团队/佣金/提现 五个 Tab 页面

⚠️ 关键约束：
- 推广链接支持复制、分享到微信好友/朋友圈、下载二维码
- 二维码支持 300×300/500×500/800×800px 三种尺寸，中心嵌入平台 Logo
- 佣金明细一级分销商展示"自营佣金"+"团队佣金"两类标签
- 团队页仅一级分销商可见，二级分销商隐藏此菜单
- 业绩看板使用 ECharts 或类似图表库实现可视化

完成后：
1. 将已完成任务标记为 [X]
2. 验证：分销商可登录中心、生成推广链接、查看佣金、申请提现
3. Checkpoint：分销商中心前端全部完成
```

### Phase 11：集成测试与安全加固

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 11（集成测试与安全加固）的全部任务（T171-T184）。

执行前先阅读：
1. .specify/memory/constitution.md（Principle III 安全基线逐项检查）
2. specs/002-outbound-supplier-distribution/quickstart.md（全部 7 个验证场景）
3. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 11 部分）
4. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §10.1 安全需求（认证授权/数据安全/攻击防护/安全审计/等保三级）
   - §10.1.5 等保三级合规对照表（表9-1，32 项测评要求）

Phase 11 包含：
- 端到端测试（4 个）：
  - 出境游全流程（浏览→预订→支付→签证→进度跟踪）
  - 供应商全流程（入驻→审核→产品→订单→结算）
  - 分销全流程（入驻→推广→订单→佣金→提现）
  - 支付全流程（支付宝/微信/银联，全额/定金+尾款，部分退款）
- 单元测试（3 个）：
  - 佣金计算（基数/比例/归属/50% 封顶）
  - 防薅羊毛（自购/身份/设备/IP）
  - 签证状态机（全部转换、非法转换）
- 安全加固（4 项）：
  - MFA 配置：供应商审核/分销提现审批/财务操作强制 MFA
  - WAF + HIDS 部署
  - 跨区域备份（每日全量+每小时增量，RPO <1min）
  - 等保三级合规检查（32 控制点逐项验证）
- 性能压测（QPS ≥10000、订单 TPS ≥500、P99 目标）
- 数据隔离验证（跨供应商/跨分销商数据访问应被拒绝）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 全部 Scenario 1-7，确认全部通过
3. Checkpoint：所有测试通过，安全合规达标
```

### Phase 12：部署与监控

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 12（部署与监控）的全部任务（T185-T193）。

执行前先阅读：
1. specs/002-outbound-supplier-distribution/plan.md（§Implementation Phases Phase 12）
2. specs/002-outbound-supplier-distribution/tasks.md（仅 Phase 12 部分）
3. .specify/memory/constitution.md（Deployment & Operations Constraints）
4. docs/travel_booking_system_v3.agent.final.md §10.4.2（监控告警，表9-5 的 16 项指标和阈值）

Phase 12 包含：
- WinSW 服务注册（5 个服务的 XML 配置）
- Prometheus 抓取配置（所有服务 /metrics 端点）
- Grafana 仪表盘（系统层/应用层/业务层三层）
- Jaeger 分布式追踪（1% 采样率）
- 日志收集配置（Zap + lumberjack → Loki）
- 告警规则（P1: 错误率>1%、QPS 降>50%、DB 连接>80%；P2: CPU>80%、退款率>20%）
- 业务指标仪表盘（订单量/支付成功率/佣金支出/签证完成率）
- 滚动部署（零停机，/ready 健康检查通过后才接入流量）
- 灰度上线（供应商→出境游→分销→营销 分批放量）

⚠️ 关键约束：
- 所有 Go 服务 CGO_ENABLED=0 静态编译
- WinSW 注册为 Windows 服务，支持开机自启+崩溃重启
- RTO <5 分钟，RPO <1 分钟
- 滚动部署零停机

完成后：
1. 将已完成任务标记为 [X]
2. 验证：5 个服务作为 Windows 服务运行，Traefik 路由正确，监控告警就绪
3. Checkpoint：一期全量上线，监控告警就绪
```

---

**全部 Phase 完成后**，运行 `/speckit-converge` 检查是否有遗漏任务，然后进入步骤 14（二期规格定义）或提交 PR。

---

## Phase 4：二期规格与实施

### 步骤 14：二期功能规格定义

**Skill**：`/speckit-specify`

**必读文档**：
- PRD §4.4 邮轮游（搜索、航次选择、舱房预订、值船流程）
- PRD §6 后台管理系统（邮轮产品管理、数据报表）
- PRD §9 多租户管理（租户生命周期、数据隔离、品牌定制）
- PRD §10 非功能需求（可用性、可维护性）

**Prompt**：

```
/speckit-specify

二期功能规格定义：邮轮游 + 数据分析 + 多租户 + 微服务完整化。

执行前请先阅读以下 PRD 章节（docs/travel_booking_system_v3.agent.final.md）：
- §4.4 邮轮游（§4.4.1 搜索、§4.4.2 航次选择与舱房预订、§4.4.3 业务规则）
- §6 后台管理系统（§6.1.3-§6.1.7 邮轮产品管理、§6.6 数据报表）
- §9 多租户管理（§9.1 租户生命周期、§9.2 数据隔离、§9.3 品牌定制）
- §10 非功能需求（§10.3 可用性、§10.4 可维护性）

同时阅读 .specify/memory/constitution.md 和已完成的 MVP/一期 spec（确保衔接）。

## 功能概述

二期聚焦三大能力：
1. 邮轮游完整业务线（航次/舱房/值船/船票）
2. 数据分析与报表系统
3. 多租户管理与品牌定制

## 核心用户故事

### US1：邮轮产品管理
- 作为运营人员，我可以管理邮轮公司和船只信息
- 作为运营人员，我可以创建和管理航次（航线/停靠港口/日期）
- 作为运营人员，我可以管理舱房类型和库存
- 作为运营人员，我可以配置值船流程说明文档
- 作为运营人员，我可以上传和分发船票
→ 详细功能参考 PRD §6.1.3-§6.1.7（邮轮产品发布、基础信息、设施、舱房、航次管理）

### US2：邮轮产品浏览与预订
- 作为消费者，我可以按航线区域、出发港口、日期搜索邮轮产品
- 作为消费者，我可以查看船只详情和设施介绍
- 作为消费者，我可以对比不同舱房类型（面积/景观/价格）
- 作为消费者，我可以预订舱房并填写出游人信息（含护照）
- 作为消费者，我可以查看值船指南和下载船票
→ 详细功能参考 PRD §4.4.1 搜索（表4-7）、§4.4.2 航次选择与舱房预订（表4-8）

### US3：数据分析
- 作为运营人员，我可以查看销售数据看板（订单量/GMV/退款率）
- 作为运营人员，我可以查看转化率漏斗（曝光→点击→下单→支付）
- 作为运营人员，我可以进行 RFM 用户分析
- 作为财务人员，我可以查看收入日报/月报和毛利分析
→ 详细功能参考 PRD §6.6 数据报表（表6-10）

### US4：多租户管理
- 作为系统管理员，我可以创建和管理租户
- 作为租户管理员，我可以配置品牌展示（Logo/主题色/首页布局）
- 作为租户管理员，我可以独立配置支付渠道参数
→ 详细功能参考 PRD §9.1 租户生命周期、§9.2 数据隔离（表8-1、表8-2）、§9.3 品牌定制

### US5：营销增强
- 作为运营人员，我可以配置首页 Banner 和推荐位
- 作为运营人员，我可以创建专题活动页（可视化编辑器）
→ 详细功能参考 PRD §6.5.1 首页/专题配置

## 前端页面清单（二期新增）

### Web 销售平台新增
- 邮轮搜索页（航线区域筛选、出发港口、日期范围、邮轮公司）
- 邮轮航次详情页（航线地图、船只参数、设施介绍、舱房类型对比）
- 邮轮预订流程（选航次→选舱房→填出游人→附加服务→确认支付）
- 值船指南页、船票下载页

### 微信小程序新增
- 邮轮搜索/详情/预订（小程序适配版本）

### 后台管理系统新增
- 邮轮公司/船只管理页
- 航次管理页（航线编辑、停靠港口、库存矩阵）
- 舱房类型管理页（四层类型配置、房号批量导入）
- 值船流程文档管理页、船票上传/分发页
- 数据分析看板（ECharts：销售看板、转化漏斗、RFM 分析、财务报表）
- 多租户管理页（租户创建/配置、品牌定制、支付配置、资源配额）
- 首页配置页（Banner 管理、推荐位配置、专题活动页可视化编辑器）

## 技术目标
- 微服务完整化：7 个服务独立部署
- 全链路监控：Prometheus + Grafana + Jaeger
- 日志聚合：Loki + Promtail
- 等保三级正式测评通过

请基于以上信息生成功能规格文档。确保：
- 邮轮舱房按人计价逻辑（PRD §4.4.2 各序位手动定价）明确描述
- 值船流程说明文档/船票上传分发/提醒通知三个节点完整覆盖
- 多租户 RLS 策略和资源配额（PRD §9.2）明确写入 spec
```

---

### 步骤 15：二期实施计划

**Skill**：`/speckit-plan`

**必读文档**：
- `specs/003-phase2/spec.md`（二期规格）
- PRD §3 系统架构（微服务完整化方案）
- PRD §9 多租户（数据隔离技术方案）
- PRD §12 数据库设计（邮轮域实体、RLS 策略）

**Prompt**：

```
/speckit-plan

请为二期（邮轮游+数据分析+多租户+微服务完整化）制定实施计划。

执行前请先阅读以下文档：
1. specs/003-phase2/spec.md（二期功能规格）
2. .specify/memory/constitution.md（项目宪法）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §3 系统架构（微服务划分和部署架构）
   - §9.2 数据隔离方案（RLS 策略、资源配额）
   - §12 数据库设计（§12.1.4 邮轮域实体、§12.3 分区与分表策略）

## 架构目标

### 微服务完整化
- 7 个服务独立部署：user-service、product-service、order-service、payment-service、cruise-service、marketing-service、file-service
- 各服务拥有独立数据库 Schema
- 通过 Consul 实现服务注册与发现
- Traefik 按路径前缀路由

### 邮轮数据模型
→ 参考 PRD §12.1.4 邮轮域实体（邮轮公司→船只→舱房类型→航次→停靠港口→舱房库存）
- cruise_line → cruise_ship → cabin_category（四层：内舱/海景/阳台/套房）
- sailing → port_of_call（停靠港口序列）
- sailing × cabin_category → cabin_inventory（二维库存矩阵）
- 同舱第 3/4 人折扣定价逻辑

### 数据分析
- 核心指标准实时（5-15 分钟延迟）
- 明细报表 T+1 更新
- Apache ECharts 可视化

### 多租户
→ 参考 PRD §9.2.1 数据隔离方案（表8-1）
- 共享数据库 + PostgreSQL RLS
- Redis Key 前缀隔离：tenant:{id}:{entity}:{pk}
- Meilisearch 索引隔离：products_tenant_{id}
- 大客户可迁移至独立数据库实例

请生成详细的实施计划。
```

---

### 步骤 16：二期任务拆解

**Skill**：`/speckit-tasks`

**必读文档**：
- `specs/003-phase2/spec.md`, `plan.md`
- `specs/003-phase2/data-model.md`（二期数据模型，邮轮域五层实体）
- `specs/003-phase2/contracts/`（二期 API 契约）
- `specs/003-phase2/research.md`（二期技术决策）
- PRD §4.4（邮轮功能点完整性）
- PRD §9（多租户功能点完整性）

**Prompt**：

```
/speckit-tasks

请根据二期的 spec.md、plan.md 和相关设计文档生成可执行的任务列表。

执行前请先阅读以下文档：
1. specs/003-phase2/spec.md（二期功能规格）
2. specs/003-phase2/plan.md（二期实施计划）
3. specs/003-phase2/data-model.md（二期数据模型）
4. specs/003-phase2/contracts/（二期 API 契约）
5. specs/003-phase2/research.md（二期技术决策）
6. .specify/memory/constitution.md（项目宪法）
4. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.4 邮轮游（确认搜索/预订/值船功能点完整性）
   - §9 多租户管理（确认租户生命周期/数据隔离功能点完整性）

## 阶段结构建议

- Phase 1：邮轮基础数据管理（邮轮公司/船只/舱房类型/设施）
- Phase 2：航次管理（航线/停靠港口/库存矩阵）
- Phase 3：邮轮 C 端搜索与预订（US1+US2）
- Phase 4：值船流程与船票管理
- Phase 5：邮轮退改规则体系
- Phase 6：数据分析与报表（US3）
- Phase 7：多租户管理（US4）
- Phase 8：营销增强 - Banner/推荐位/专题页（US5）
- Phase 9：支付宝小程序
- Phase 10：微服务完整化（服务拆分部署）
- Phase 11：监控体系（Prometheus + Grafana + Jaeger + Loki）
- Phase 12：等保三级正式测评准备
- Phase 13：性能压测与优化

请生成完整的 tasks.md。
```

---

### 步骤 17：二期跨文档一致性分析

**Skill**：`/speckit-analyze`

**必读文档**：
- `specs/003-phase2/spec.md`, `plan.md`, `tasks.md`
- `specs/003-phase2/data-model.md`（二期数据模型）
- `specs/003-phase2/contracts/`（二期 API 契约）
- PRD §4.4, §9, §10（对照功能覆盖度和非功能需求）

**Prompt**：

```
/speckit-analyze

请对二期的 spec.md、plan.md、tasks.md 进行跨文档一致性分析。

执行前请先阅读以下文档：
1. specs/003-phase2/spec.md, plan.md, tasks.md
2. specs/003-phase2/data-model.md（二期数据模型）
3. specs/003-phase2/contracts/（二期 API 契约）
4. .specify/memory/constitution.md（项目宪法）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.4 邮轮游（邮轮五层数据模型、值船流程、退改规则是否完整覆盖）
   - §9 多租户管理（RLS 策略、资源配额、品牌定制是否完整覆盖）
   - §10 非功能需求（等保三级正式测评准备是否到位）

## 分析重点

1. **邮轮数据模型**：五层嵌套关系（公司→船只→航次→舱房→库存）是否在 tasks 中完整覆盖
2. **值船流程**：文档上传、船票分发、提醒通知等任务是否完整
3. **数据分析**：物化视图、预聚合、ECharts 可视化任务是否到位
4. **多租户**：RLS 策略、资源配额、品牌定制任务是否覆盖
5. **微服务拆分**：7 个服务的独立部署和 Consul 注册任务是否完整
6. **监控体系**：Prometheus + Grafana + Jaeger + Loki 四层监控任务是否到位
7. **等保合规**：正式测评准备任务是否覆盖所有控制点（参考 PRD 表9-1）

请输出结构化分析报告。
```

---

### 步骤 18：二期代码实现

**Skill**：`/speckit-implement`

**执行策略**：按 Phase 分批实现，每个 Phase 单独一次会话。tasks.md 共 13 个 Phase（196 个任务），每次只实现一个 Phase 的全部任务，完成后标记 [X] 并运行对应的 Checkpoint 验证。

**通用必读文档**（每次会话都需阅读）：
- `specs/003-cruise-analytics-tenant/plan.md`（实施计划）
- `specs/003-cruise-analytics-tenant/tasks.md`（任务列表，定位到当前 Phase）
- `specs/003-cruise-analytics-tenant/data-model.md`（二期数据模型，邮轮域五层实体+多租户 RLS+营销域+分析域）
- `specs/003-cruise-analytics-tenant/contracts/`（二期 API 契约：cruise-api.md、analytics-api.md、tenant-api.md、marketing-api.md）
- `.specify/memory/constitution.md`（编码规范和安全基线）

**通用实现要求**（适用于所有 Phase）：

1. 每完成一个任务，在 tasks.md 中标记为 [X]
2. 遵循 Go 编码规范：错误处理必须显式、zap 结构化日志、导出函数 godoc 注释、核心逻辑单元测试
3. 遵循前端编码规范：TypeScript 严格模式、组件 PascalCase、API 调用统一封装
4. 前端页面必须包含三种状态：Loading、正常显示、空状态/错误状态
5. 表单页面必须包含客户端校验（护照号、手机号、必填项）
6. 小程序页面必须使用 `#ifdef` 条件编译处理微信特有 API
7. 后台管理页面必须实现动态权限路由和按钮级权限控制
8. 所有业务表必须包含 `tenant_id BIGINT NOT NULL` 字段
9. RLS 策略统一使用 `app.current_tenant` 参数名（非 `app.current_tenant_id`）
10. 舱房库存预扣使用 Redis 原子操作，30 分钟超时自动释放
11. 值船提醒三节点：即时（NATS 事件）+ 30天/7天（Asynq 延迟任务）
12. 禁止只提交后端代码不提交前端代码

**代码结构（参考）**：

```
services/
  /cruise-service/               # 邮轮服务（新增，独立部署）
    /cmd/server/main.go
    /internal/
      /domain/                   # cruise_line, cruise_ship, cabin_category, cabin_room,
                                 # cruise_facility, sailing, port_of_call, cabin_price,
                                 # cabin_inventory, check_in_document, ship_ticket,
                                 # check_in_reminder, cruise_refund_rule
      /service/                  # 业务逻辑层
      /repository/               # 数据访问层（GORM + RLS tenant scope）
      /handler/                  # Gin HTTP handlers
      /event/                    # NATS 事件订阅（cabin.assigned, ticket.uploaded）
      /task/                     # Asynq 定时任务（库存释放、值船提醒、搜索同步）
      /client/                   # 服务间调用（order-service, payment-service）
      /router/                   # 路由注册
    /api/                        # OpenAPI spec
  /marketing-service/            # 营销服务（新增/增强，独立部署）
    /cmd/server/main.go
    /internal/
      /domain/                   # banner, campaign_page, analytics_daily_sales, user_rfm
      /service/                  # analytics engine, RFM calculator, funnel tracker, banner, campaign
      /handler/
      /event/                    # NATS 事件订阅（销售聚合）
      /task/                     # Asynq 定时任务（T+1 聚合、RFM 计算）
  /file-service/                 # 文件服务（已有，增强值船文档/船票处理）
platform/
  /tenant/                       # 多租户管理（独立模块）
    /domain/                     # tenant, tenant_quota, tenant_brand, tenant_payment_config
    /service/                    # lifecycle, quota, brand, payment config, domain, audit
    /handler/
  /shared/
    /middleware/                  # tenant context, RLS injection, rate limiting
    /encryption/                 # AES-256-GCM 字段加密
    /audit/                      # 审计日志
    /cache/                      # tenant cache (Redis prefix isolation)
    /search/                     # tenant search (Meilisearch index isolation)
frontend/
  /web/                          # Nuxt.js Web 前端
    /pages/cruise/               # 邮轮搜索/详情/预订/值船/船票
    /pages/campaign/             # 专题活动页 SSR 渲染
    /components/cruise/          # SailingCard, SailingCalendar, ShipHero, ShipHighlights,
                                 # ShipStory, CabinComparison, PriceCalculator
    /components/campaign/        # 6种专题页组件
  /admin/                        # Vue 3 后台管理
    /views/cruise/               # 邮轮管理（公司/船只/航次/舱房/设施/值船/船票/退改规则/Profile编辑器）
    /views/analytics/            # 数据分析看板（Dashboard/Sales/Funnel/RFM/User/Finance）
    /views/tenant/               # 多租户管理（Tenant/Quota/Brand/PaymentConfig）
    /views/marketing/            # 营销配置（Banner/Recommendation/CampaignPageEditor）
    /components/charts/          # ECharts 基础图表组件
    /components/editor/          # 专题页可视化编辑器
  /miniprogram/                  # Uni-App 小程序
    /pages/cruise/               # 邮轮搜索/详情/预订/值船
infra/
  /consul/                       # Consul 服务发现配置
  /traefik/                      # Traefik 路由配置（/api/v1/cruise/*, /api/v1/marketing/*, /api/v1/platform/*）
  /prometheus/                   # Prometheus 监控配置 + 告警规则
  /grafana/                      # Grafana 仪表盘
  /jaeger/                       # Jaeger 链路追踪
  /loki/                         # Loki 日志聚合 + 保留策略
  /winsw/                        # WinSW 服务注册配置（7 个服务）
```

---

**以下为各 Phase 的独立 Prompt，每次复制一个发送：**

### Phase 1：邮轮基础数据管理 [US1]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 1（邮轮基础数据管理）的全部任务（T001-T026f）。

执行前先阅读：
1. specs/003-cruise-analytics-tenant/plan.md（项目结构和技术选型）
2. specs/003-cruise-analytics-tenant/data-model.md（cruise_line、cruise_ship、cabin_category、cabin_room、cruise_facility 表结构，以及船舶 Profile 展示字段扩展和舱房子类型扩展）
3. specs/003-cruise-analytics-tenant/contracts/cruise-api.md（邮轮公司/船只/舱房/设施 API 端点定义）
4. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 1 部分，T001-T026f）
5. .specify/memory/constitution.md（Principle I API-First、Principle II DDD、Principle III 安全基线）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.1.4 邮轮基础信息管理（表6-2，邮轮公司+船只 CRUD 字段清单）
   - §6.1.5 邮轮设施信息管理（11 大类设施分类体系）
   - §6.1.6 舱房信息管理（表6-3，四类型参数清单+景观质量+房号批量导入+船票上传+值船文档管理）

Phase 1 包含：
- 后端 Domain 层：cruise_line、cruise_ship（含 6 个展示字段扩展）、cabin_category（含 3 个子类型字段扩展）、cabin_room、cruise_facility 领域模型 + 迁移脚本
- 后端 Repository 层：5 个 Repository 实现
- 后端 Service 层：5 个 Service 实现 + CruiseShipService.UpdateProfile 方法
- 后端 Handler 层：5 个 Handler + PUT /cruise-ships/:id/profile 端点
- 路由注册
- 前端后台页面：邮轮公司管理、船只管理、舱房类型管理（含子类型）、房号管理、设施管理、船舶 Profile 编辑器

⚠️ 关键约束：
- 所有业务表必须包含 tenant_id BIGINT NOT NULL 字段
- 船只状态为"干船坞"或"停用"时不可被航次引用
- 邮轮公司支持集团-品牌-子品牌层级结构（parent_id 自关联）
- 船舶 Profile 编辑器的 6 个展示字段独立于基础 CRUD，使用单独端点更新
- 舱房子类型唯一索引为 (tenant_id, cruise_ship_id, code, sub_type_code)
- 设施分类覆盖 11 大类：DIN/BAR/ENT/WEL/POL/SHO/KID/OUT/PUB/MED/SVC

完成后：
1. 将已完成任务标记为 [X]
2. 验证：邮轮公司→船只→舱房类型→设施的 CRUD 全流程可用
3. Checkpoint：运营人员可维护邮轮公司/船只/舱房/设施，船舶 Profile 编辑器可用
```

### Phase 2：航次管理 [US1]

```
/speckit-implement

基于TDD开发模式请实现 tasks.md 中 Phase 2（航次管理）的全部任务（T027-T044）。

执行前先阅读：
1. specs/003-cruise-analytics-tenant/plan.md（项目结构）
2. specs/003-cruise-analytics-tenant/data-model.md（sailing、port_of_call、cabin_price、cabin_inventory 表结构）
3. specs/003-cruise-analytics-tenant/contracts/cruise-api.md（航次/价格/库存 API 端点定义）
4. specs/003-cruise-analytics-tenant/research.md（R1 舱房按人计价模型）
5. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 2 部分，T027-T044）
6. .specify/memory/constitution.md（Principle II DDD 服务边界）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.1.7 航次信息管理（表6-4，航次字段与停靠港口清单+航次模板+值船文档上传+船票批量上传+值船提醒发送）
   - §4.4.2 航次选择与舱房预订（表4-8，舱房按人计价逻辑+各序位手动定价规则）
   - §4.4.3 业务规则（舱房按类型选择规则+同舱按人计价规则+邮轮退改规则）

Phase 2 包含：
- 后端 Domain 层：sailing、port_of_call、cabin_price（按人计价 guest_ordinal 1/2/3/4）、cabin_inventory（航次×舱房类型矩阵 + generated column available_count）领域模型 + 迁移脚本
- 后端 Repository 层：4 个 Repository 实现（含 Redis 原子操作防超卖）
- 后端 Service 层：SailingService（航次 CRUD + 停靠港口 + 模板 + 状态流转）、CabinPriceService（按人计价 + 各序位手动定价 + 可选年龄段差异化定价）、CabinInventoryService（库存矩阵 + 预扣 + 超时释放 + 批量释放）
- 后端 Handler 层：3 个 Handler
- Asynq 延迟任务：舱房库存预扣 30 分钟超时自动释放
- 前端后台页面：航次管理页（含停靠港口编辑器+航次模板）、舱房价格配置页（四行价格）、库存矩阵视图

⚠️ 关键业务规则（必须正确实现）：
- 舱房按人计价：第1/2/3/4人价格均由运营人员手动设置，各序位价格独立，不使用预设折扣比例。可选支持为第2/3/4人配置按年龄段差异化定价（用于船方促销活动场景）
- cabin_price 表存储 4 行记录（guest_ordinal 1/2/3/4），每行含 price_cents + tax_cents + service_fee_cents（均为运营人员手动输入）
- cabin_price_age_range 表（可选）存储第2/3/4人的年龄段差异化价格，仅在船方做促销活动时启用
- 库存预扣使用 Redis 原子操作（INCRBY），30 分钟未支付自动释放（Asynq 延迟任务）
- 航次状态流转：计划中→销售中→即将出航→已完成/取消
- 航次取消时批量释放所有库存
- 停靠港口时间以当地时间存储，处理跨时区

完成后：
1. 将已完成任务标记为 [X]
2. 验证：航次创建→停靠港口配置→舱房价格矩阵→库存管理全流程可用
3. Checkpoint：航次管理完成，库存矩阵可用，按人计价逻辑就绪
```

### Phase 3：邮轮 C 端搜索与预订 [US2]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 3（邮轮 C 端搜索与预订）的全部任务（T045-T065）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，在实现过程中严格遵守其中的原则）
2. specs/003-cruise-analytics-tenant/spec.md（US2 验收场景，FR-219~FR-231）
3. specs/003-cruise-analytics-tenant/contracts/cruise-api.md（搜索/日历/详情/对比/价格计算/订单 API 端点定义）
4. specs/003-cruise-analytics-tenant/data-model.md（cruise_ship 展示字段、cabin_category 子类型、cabin_price 按人计价、cabin_inventory 库存矩阵）
5. specs/003-cruise-analytics-tenant/research.md（R1 按人计价模型、R5 专题页编辑器）
6. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 3 部分，T045-T065）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.4.1 邮轮搜索（表4-7，12 个功能点：航线区域/出发港口/日期/天数/邮轮公司/价格区间/卡片/排序/日历/详情/参数/设施）
   - §4.4.2 航次选择与舱房预订（表4-8，15 个功能点：航次确认/行程展示/航线地图/舱房选择/对比/实景/按人计价/价格明细/出游人/年龄校验/紧急联系人/护照校验/附加服务/订单确认/值船指南）
   - §4.4.3 业务规则（主要预订人≥21岁、护照有效期≥航次结束+6个月）

Phase 3 包含：
- 后端搜索 API：邮轮搜索（Meilisearch 索引同步）、航次日历、邮轮详情（含展示字段）、舱房对比（按主类型分组子类型）、实时价格计算
- 后端预订 Service：CruiseBookingService、GuestValidationService、AddonService、OrderIntegrationService、PaymentIntegrationService
- 后端 Handler：CruiseOrderHandler
- 后端 Meilisearch 索引同步：Asynq 延迟任务，<5s 同步延迟
- Web 前端：邮轮搜索页、SailingCard 组件、SailingCalendar 组件、ShipHero/ShipHighlights/ShipStory 组件、邮轮详情页组装、CabinComparison 组件、航次详情页、预订流程页、PriceCalculator 组件
- 小程序前端：邮轮搜索页、邮轮详情/预订页

⚠️ 关键业务规则（必须正确实现）：
- 舱房按人计价实时计算：传入 cabin_category_id + guests（含序位和可选年龄），返回每人价格 + 总价。各序位价格为运营人员手动配置的独立金额，可选按年龄段匹配差异化价格
- 主要预订人必须≥21岁（校验 birth_date）
- 护照有效期必须覆盖航次结束后≥6个月（校验 passport_expiry vs return_date + 6m）
- 紧急联系人为非同行人员（邮轮安全合规要求）
- 船舶详情页展示顺序：ShipHero→promo标语→ShipHighlights→ShipStory→核心参数→设施Tab（含甲板平面图）→舱房对比→航次列表
- 舱房对比按主类型分组展示子类型

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V2（邮轮 C 端搜索与预订）
3. Checkpoint：邮轮搜索→筛选→详情→选航次→选舱房→填出游人→附加服务→确认支付全流程可用
```

### Phase 4：值船流程与船票管理 [US1+US2]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 4（值船流程与船票管理）的全部任务（T066-T085f）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/003-cruise-analytics-tenant/spec.md（US1 验收场景 #8-#11 值船部分，US2 验收场景 #9-#11 值船部分，FR-211~FR-218）
3. specs/003-cruise-analytics-tenant/contracts/cruise-api.md（值船文档/船票/提醒 API 端点定义）
4. specs/003-cruise-analytics-tenant/data-model.md（check_in_document、ship_ticket、check_in_reminder 表结构）
5. specs/003-cruise-analytics-tenant/research.md（R2 值船提醒三节点通知机制）
6. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 4 部分，T066-T085f）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.1.4 邮轮基础信息管理（"是否需要在线值船"和"是否需要手动上传船票"两个配置字段的展示逻辑）
   - §6.1.6 舱房信息管理（船票上传功能+值船流程说明文档管理，含版本管理）
   - §6.1.7 航次信息管理（值船流程说明文档上传+船票批量上传+值船提醒发送三个时间节点）
   - §4.4.2 航次选择与舱房预订（值船流程说明与船票获取+值船提醒通知三个节点）

Phase 4 包含：
- 后端 Domain 层：check_in_document、ship_ticket、check_in_reminder 领域模型 + 迁移脚本
- 后端 Repository 层：3 个 Repository（版本管理+下载状态+提醒记录）
- 后端 Service 层：CheckInDocumentService（版本管理）、ShipTicketService（单条+批量ZIP）、CheckInReminderService（三节点+跳过逻辑）
- 后端 Handler 层：3 个 Handler
- 后端事件处理：NATS cabin.assigned→即时提醒、Asynq 延迟任务 30天/7天提醒、NATS ticket.uploaded→通知
- 后端通知模板化管理
- 前端后台页面：值船文档管理页、船票管理页
- 前端 C 端页面：值船指南页、船票下载页
- 集成测试：6 个测试任务（舱房计价/库存并发/预订流程/出游人校验/值船跳过/航次模板）

⚠️ 关键业务规则（必须正确实现）：
- 值船提醒三个节点：(1) 舱房号分配后即时提醒（附值船指南链接+船票下载链接）(2) 出发前30天提醒 (3) 出发前7天最后提醒
- 跳过逻辑：已下载船票或已标记"已完成值船"的订单自动跳过后续提醒
- 值船文档版本管理：新版本自动替换旧版本，历史版本保留90天
- 船票批量上传：Excel模板+ZIP打包，系统解析后自动关联订单并触发通知
- 仅当船只配置"需要在线值船"=true 时展示值船指南入口
- 仅当船只配置"需要手动上传船票"=true 且船票已上传时展示船票下载入口
- NATS 事件主题：cabin.assigned（舱房分配）、ticket.uploaded（船票上传）

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V3（值船提醒三节点）
3. 运行集成测试 T085a-T085f
4. Checkpoint：值船三节点提醒可用，船票上传/下载闭环完成，集成测试全部通过
```

### Phase 5：邮轮退改规则体系 [US2]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 5（邮轮退改规则体系）的全部任务（T086-T091）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/003-cruise-analytics-tenant/spec.md（FR-230 邮轮退改规则）
3. specs/003-cruise-analytics-tenant/contracts/cruise-api.md（退改规则 API 端点定义）
4. specs/003-cruise-analytics-tenant/data-model.md（cruise_refund_rule 表结构）
5. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 5 部分，T086-T091）
6. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §4.4.3 业务规则（邮轮退改规则：出发前91天以上/90-61天/60-31天/30天以内阶梯费率）
   - §5.3 退款管理（全额/部分退款，原路退回）

Phase 5 包含：
- 后端：cruise_refund_rule 领域模型 + Repository + Service（规则 CRUD + 按航次查询 + 退款金额计算）+ CruiseRefundService（退改申请处理 + order-service 集成 + 库存释放）+ Handler
- 前端：退改规则配置页（按航次配置阶梯费率+时间窗口+退款比例）

⚠️ 关键业务规则：
- 邮轮退改规则与境内游/出境游采用独立的规则体系
- 按阶梯式时间窗口配置：出发前91天以上/90-61天/60-31天/30天以内
- 不同航次独立配置退改规则
- 取消后释放的库存不可跨航次复用

完成后：
1. 将已完成任务标记为 [X]
2. 验证：退改规则 CRUD 可用，退款金额按阶梯费率正确计算
3. Checkpoint：邮轮退改规则体系完成
```

### Phase 6：数据分析与报表 [US3]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 6（数据分析与报表）的全部任务（T092-T110）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/003-cruise-analytics-tenant/spec.md（US3 验收场景，FR-232~FR-240）
3. specs/003-cruise-analytics-tenant/contracts/analytics-api.md（数据分析 API 端点定义：销售看板/漏斗/用户/RFM/留存/财务/导出）
4. specs/003-cruise-analytics-tenant/data-model.md（analytics_daily_sales、user_rfm 表结构+聚合策略说明：普通表+定时批处理，非物化视图）
5. specs/003-cruise-analytics-tenant/research.md（R4 数据分析准实时指标实现：NATS 事件驱动+Redis 准实时聚合+批处理 T+1）
6. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 6 部分，T092-T110）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.6 数据报表（表6-10，报表维度与指标汇总：销售看板/运营数据/用户数据/财务报表/退改分析/供应商绩效）
   - §6.6.3 用户数据看板（RFM 模型：Recency/Frequency/Monetary，高/中/低价值三层分层）

Phase 6 包含：
- 后端 Domain 层：analytics_daily_sales、user_rfm 领域模型 + 迁移脚本
- 后端事件驱动聚合：NATS 订阅订单/支付/退款事件→Redis 准实时指标（5分钟延迟）
- 后端 T+1 批处理：每日凌晨 Asynq 任务聚合→analytics_daily_sales 表
- 后端 RFM 计算：每日凌晨 Asynq 批量计算 R/F/M 评分+分层
- 后端漏斗数据收集：NATS 事件→转化率漏斗各环节计数
- 后端 Service 层：SalesDashboardService、FunnelService、UserAnalyticsService、FinanceReportService、ReportExportService
- 后端 Handler：AnalyticsHandler（12 个端点）
- 前端后台页面：ECharts 基础图表组件、数据看板首页、销售数据看板、转化率漏斗、RFM 分析、用户数据看板、财务报表

⚠️ 关键业务规则：
- 核心指标准实时（5分钟延迟）：通过 Redis Hash 聚合，不查数据库
- 明细报表 T+1：每日凌晨 Asynq 任务从订单库聚合至 analytics_daily_sales
- RFM 分层：Recency=最后下单距今天数、Frequency=90天内下单次数、Monetary=90天内累计消费金额
- 转化率漏斗六环节：曝光→点击→浏览详情→下单→支付→完成出行
- 报表导出异步生成：提交后返回 task_id，生成完成后通过站内信通知下载
- 数据分析 Service 需跨服务访问订单数据：通过 NATS 事件订阅获取，不直接查 order-service 数据库

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V6（数据分析看板）
3. Checkpoint：四维看板可用，RFM 分层正确，报表导出可用
```

### Phase 7：多租户管理 [US4]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 7（多租户管理）的全部任务（T111-T138）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，Principle III 安全基线+RLS 要求）
2. specs/003-cruise-analytics-tenant/spec.md（US4 验收场景，FR-241~FR-251）
3. specs/003-cruise-analytics-tenant/contracts/tenant-api.md（租户管理 API 端点定义：生命周期/配额/品牌/支付配置/域名/审计日志）
4. specs/003-cruise-analytics-tenant/data-model.md（tenant、tenant_quota、tenant_brand、tenant_payment_config 表结构+RLS 策略 SQL）
5. specs/003-cruise-analytics-tenant/research.md（R3 多租户 RLS 策略实现：PostgreSQL RLS+GORM Scope+连接池 Hook 三重保障、R6 品牌定制生效机制）
6. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 7 部分，T111-T138）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §9.1 租户生命周期管理（创建/配置/状态管理：初始化中→正常运行→已过期→已停用→已注销）
   - §9.2 租户数据隔离（表8-1 混合隔离方案对比、表8-2 资源配额配置、RLS 策略 SQL）
   - §9.3 租户级定制（§9.3.1 独立品牌展示、§9.3.2 独立支付配置）
   - §12.3.2 多租户 RLS 策略（RLS SQL 示例+应用层注入+Redis 缓存隔离+Meilisearch 索引隔离）

Phase 7 包含：
- 后端平台治理 Domain 层：tenant、tenant_quota、tenant_brand、tenant_payment_config 领域模型 + 迁移脚本
- 后端 RLS 基础设施：GORM TenantScope 中间件、PostgreSQL 连接池 Hook（SET LOCAL app.current_tenant）、JWT 租户上下文提取中间件、RLS 策略 SQL 脚本
- 后端 Service 层：TenantLifecycleService、TenantQuotaService、TenantBrandService、TenantPaymentConfigService、TenantDomainService、AuditLogService、TenantInitService
- 后端 Handler 层：5 个 Handler
- 后端 Redis/Meilisearch 租户隔离：tenant:{id}:{entity}:{pk} 前缀、products_tenant_{id} 索引
- 前端后台页面：租户管理页、资源配额页、品牌配置页（实时预览）、支付配置页
- 集成测试：RLS 数据隔离测试、资源配额并发超限测试

⚠️ 关键业务规则（必须正确实现）：
- RLS 参数统一使用 `app.current_tenant`（非 `app.current_tenant_id`）
- 连接池 Hook：Connect() 时 SET LOCAL，归还前 RESET，防止跨租户泄露
- 租户状态变更从"正常运行"→"已停用"/"已注销"前：自动通知+7天申诉期
- 注销后数据进入90天冷冻期
- 资源配额校验使用 Redis 原子计数器，防止并发超限
- 品牌配置变更通过 NATS 通知 C 端缓存刷新，30秒内生效
- 支付配置 API 密钥使用 AES-256-GCM 加密存储，仅显示掩码
- 超级管理员通过 bypass_rls 属性绕过 RLS

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V4（多租户 RLS 数据隔离）和 V5（资源配额校验）
3. 运行集成测试 T137-T138
4. Checkpoint：多租户管理完成，RLS 隔离零泄露，品牌定制 30 秒内生效
```

### Phase 8：营销增强 — Banner/推荐位/专题页 [US5]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 8（营销增强）的全部任务（T139-T151）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法）
2. specs/003-cruise-analytics-tenant/spec.md（US5 验收场景，FR-252~FR-255）
3. specs/003-cruise-analytics-tenant/contracts/marketing-api.md（Banner/推荐位/专题页/C端公开 API 端点定义）
4. specs/003-cruise-analytics-tenant/data-model.md（banner、campaign_page 表结构）
5. specs/003-cruise-analytics-tenant/research.md（R5 专题活动页可视化编辑器：JSON Schema 驱动组件化方案）
6. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 8 部分，T139-T151）
7. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §6.5.1 首页/专题配置（Banner 多位置配置+推荐位四种类型+专题活动页可视化编辑器6种组件）

Phase 8 包含：
- 后端 Domain 层：banner、campaign_page 领域模型 + 迁移脚本
- 后端 Service 层：BannerService、CampaignPageService（含 Asynq 定时发布/下线+H5链接和二维码生成）
- 后端 Handler 层：BannerHandler、CampaignPageHandler、PublicHandler（C端公开接口）
- 前端后台页面：Banner 管理页（拖拽排序）、推荐位管理页、专题活动页可视化编辑器（左侧面板+中间画布+右侧属性面板+实时预览+PC/移动端切换）、专题活动页管理页
- 前端 C 端渲染：专题活动页 SSR 渲染页（遍历 JSON 组件数组动态渲染）、6种 Vue 组件（Banner/CouponClaim/ProductList/Countdown/Rules/Share）

⚠️ 关键业务规则：
- 6种可拖拽组件：顶部Banner、优惠券领取、产品列表、倒计时、规则说明、分享配置
- 专题页组件配置存储为 JSONB 数组，每个元素 {type, props, order}
- 定时发布/下线通过 Asynq 延迟任务实现
- 发布后生成 H5 链接和二维码
- C端公开接口需处理组件数据源失效（产品下架/优惠券过期）→跳过或展示替代内容
- Banner 支持多位置：home_top/category/channel

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V7（营销增强）
3. Checkpoint：Banner/推荐位/专题页可用，可视化编辑器拖拽和预览正常
```

### Phase 9：微信小程序邮轮适配 [US2]

```
/speckit-implement

请基于TDD开发模式实现 tasks.md 中 Phase 9（微信小程序邮轮适配）的全部任务（T152-T156）。

执行前先阅读：
1. .specify/memory/constitution.md（项目宪法，前端技术栈：Uni-App Vue 3）
2. specs/003-cruise-analytics-tenant/spec.md（US2 小程序验收场景 #19）
3. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 9 部分，T152-T156）

Phase 9 包含：
- 小程序邮轮搜索页（航线区域/出发港口/日期/行程天数/邮轮公司筛选）
- 小程序航次详情页（Day-by-Day行程+舱房对比+选择入住人数）
- 小程序邮轮预订流程（选舱房→填出游人→附加服务→确认支付）
- 小程序值船指南和船票下载页
- 小程序与 Web 端 API 层统一（共享 TypeScript 类型定义和 API 客户端）

⚠️ 关键约束：
- 必须与 Web 端共享业务逻辑层，仅在平台 API 层做条件编译
- 使用 #ifdef MP-WEIXIN 处理微信特有 API
- 邮轮搜索/详情/预订功能与 Web 端一致

完成后：
1. 将已完成任务标记为 [X]
2. 验证：小程序可完成邮轮搜索→详情→预订全流程
3. Checkpoint：小程序邮轮功能与 Web 端一致
```

### Phase 10：微服务完整化（服务拆分部署）

```
/speckit-implement

请实现 tasks.md 中 Phase 10（微服务完整化）的全部任务（T157-T166）。

执行前先阅读：
1. specs/003-cruise-analytics-tenant/plan.md（部署架构、服务划分）
2. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 10 部分，T157-T166）
3. .specify/memory/constitution.md（Deployment & Operations Constraints：WinSW、CGO_ENABLED=0、滚动发布零中断）
4. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §3.1.2 微服务划分（7 个服务的职责范围和核心功能点）
   - §3.2.3 中间件（Consul 服务发现、Traefik 路由、NATS 消息队列）
   - §3.4 部署架构（Windows Server、WinSW、Traefik 入口网关）

Phase 10 包含：
- 服务拆分：cruise-service 独立部署（WinSW+Consul+Traefik /api/v1/cruise/*）、marketing-service 独立部署（/api/v1/marketing/*+/api/v1/analytics/*）、platform/tenant 集成到 API Gateway 或独立部署（/api/v1/platform/*）
- 已有服务 WinSW 配置更新：user/product/order/payment/file-service
- 服务间通信：cruise-service↔order-service HTTP/gRPC、cruise-service↔payment-service 集成、NATS 事件总线配置
- 基础设施配置：Consul 服务发现、Traefik 路由

⚠️ 关键约束：
- 所有 Go 服务 CGO_ENABLED=0 静态编译
- WinSW 注册为 Windows 服务，支持开机自启+崩溃重启
- 单服务重启不影响其他服务可用性
- Consul 健康检查：/health（存活）+/ready（就绪，校验 DB/Redis 依赖）
- Traefik 按路径前缀路由，/ready 通过后才接入流量

完成后：
1. 将已完成任务标记为 [X]
2. 验证：7 个服务能独立启动、注册 Consul、通过 Traefik 路由访问
3. Checkpoint：微服务独立部署完成，服务发现和路由正常
```

### Phase 11：监控体系（Prometheus + Grafana + Jaeger + Loki）

```
/speckit-implement

请实现 tasks.md 中 Phase 11（监控体系）的全部任务（T167-T173）。

执行前先阅读：
1. specs/003-cruise-analytics-tenant/plan.md（可观测性架构）
2. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 11 部分，T167-T173）
3. .specify/memory/constitution.md（技术栈约束：Prometheus+Grafana+Jaeger、Zap+Lumberjack）
4. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §10.4.1 日志管理（结构化 JSON、Trace ID 贯穿、按级别差异化保留：ERROR 180天、INFO 30天、审计 2年）
   - §10.4.2 监控告警（表9-5，16 项监控指标+P1/P2 分级+通知方式）

Phase 11 包含：
- Prometheus 配置（抓取各服务 /metrics + Windows Exporter 系统指标）
- Grafana 仪表盘配置（系统资源/QPS延迟错误率/订单量支付成功率退款率三类）
- Alertmanager 告警规则（16 项监控指标+P1 电话+短信+钉钉/P2 短信+钉钉）
- Jaeger 链路追踪（all-in-one 模式+OpenTelemetry SDK+1% 头部采样）
- Loki+Promtail 日志聚合（结构化 JSON+Trace ID 贯穿+保留策略）
- 各服务 Prometheus 指标暴露（/metrics + RED 方法：Rate/Errors/Duration）
- 各服务 OpenTelemetry 追踪集成（Trace ID 注入+Span 创建）

⚠️ 关键约束：
- 全链路监控覆盖所有 7 个服务
- P99 告警延迟<15秒
- 日志保留策略：ERROR/FATAL 180天、INFO/WARN 30天、审计日志 2年
- 支付成功率<95% 持续 10 分钟触发 P1 告警

完成后：
1. 将已完成任务标记为 [X]
2. 验证：Grafana 仪表盘展示四层指标，告警规则生效
3. Checkpoint：全链路监控体系完成
```

### Phase 12：等保三级正式测评准备

```
/speckit-implement

请实现 tasks.md 中 Phase 12（等保三级准备）的全部任务（T174-T183）。

执行前先阅读：
1. .specify/memory/constitution.md（Principle III Security-by-Design，NON-NEGOTIABLE）
2. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 12 部分，T174-T183）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §10.1 安全需求（认证授权/数据安全/攻击防护/安全审计/等保三级）
   - §10.1.5 等保三级合规对照表（表9-1，32 项测评要求，6 个控制区域）

Phase 12 包含：
- TLS 1.3 强制启用（Traefik 配置+HTTP→HTTPS 重定向）
- AES-256-GCM 字段加密实现（身份证/护照/银行卡/API 密钥）
- JWT RS256 签名配置（Access Token 15分钟+Refresh Token 7天+Redis 黑名单）
- RBAC 三维权限实现（功能/数据/字段权限+超级管理员 bypass_rls）
- MFA 认证实现（密码+短信/TOTP+登录失败 5 次锁定 15 分钟）
- 审计日志保留策略（ERROR/FATAL 180天+INFO/WARN 30天+审计 2年）
- 限流熔断配置（全局 10K QPS+单 IP 100次/分钟+登录 10次/分钟+熔断器）
- 安全事件日志（失败登录/权限提升/异常检测→永久保留）
- 数据备份策略（日常 pg_basebackup+WAL 归档+按租户粒度恢复）
- 等保三级自评检查清单（逐项验证+整改记录）

⚠️ 关键约束：
- 必须覆盖 PRD 表9-1 的全部 32 项测评要求
- 密码策略：8位+复杂度+90天有效期
- 登录失败锁定：5次/15分钟
- 审计日志留存≥6个月
- 字段级加密 AES-256-GCM
- JWT RS256 非对称签名

完成后：
1. 将已完成任务标记为 [X]
2. 运行 quickstart.md 验证场景 V8（等保三级合规检查）
3. Checkpoint：等保三级安全控制全部就绪
```

### Phase 13：性能压测与优化

```
/speckit-implement

请实现 tasks.md 中 Phase 13（性能压测与优化）的全部任务（T184-T190）。

执行前先阅读：
1. specs/003-cruise-analytics-tenant/plan.md（Performance Goals：日均1000单、峰值10000并发、P99<1s、搜索<50ms）
2. specs/003-cruise-analytics-tenant/tasks.md（仅 Phase 13 部分，T184-T190）
3. docs/travel_booking_system_v3.agent.final.md 的以下章节：
   - §10.2 性能需求（表9-2，各项 API 响应时间目标）
   - §10.3 可用性与可靠性（表9-4，可用性指标+限流降级策略）

Phase 13 包含：
- k6 压测脚本：邮轮搜索（100并发，P99<50ms）、邮轮预订（50并发含库存预扣，P99<1s）、数据分析看板（20并发，P99<2s）、多租户 RLS 查询（100并发跨租户，P99<200ms）
- 数据库查询优化（EXPLAIN ANALYZE 慢查询+索引优化+分区裁剪验证）
- Redis 缓存策略优化（热点数据 TTL+缓存穿透/击穿/雪崩防护）
- 性能压测报告（压测结果+瓶颈分析+优化建议）

⚠️ 关键约束：
- 邮轮搜索 P99<50ms（Meilisearch 基准）
- 订单确认 P99<1s
- 数据库查询 P99<100ms
- RLS 查询不能成为性能瓶颈（tenant_id 联合索引必须覆盖常用查询）

完成后：
1. 将已完成任务标记为 [X]
2. 运行全部 k6 压测脚本，确认 P99 达标
3. Checkpoint：性能压测通过，系统满足性能目标
```

---

**全部 Phase 完成后**，运行 `/speckit-converge` 检查是否有遗漏任务，然后进入步骤 19（二期验收检查）或提交 PR。

---

## Phase 5：全项目代码审查

> 本阶段对整个项目（MVP + 一期 + 二期）进行严格的代码审查，覆盖功能遗漏、Bug、安全漏洞、性能问题、代码质量等维度。

### 步骤 19：全项目代码审查（第一遍）

**目的**：对整个代码库进行全面审查，发现功能遗漏、Bug、安全漏洞、性能问题、代码质量问题。

**必读文档**：
- `.specify/memory/constitution.md`（项目宪法，所有 MUST 原则）
- `specs/001-domestic-tour-mvp/spec.md`（MVP 规格）
- `specs/002-outbound-supplier-distribution/spec.md`（一期规格）
- `specs/003-cruise-analytics-tenant/spec.md`（二期规格）
- `docs/travel_booking_system_v3.agent.final.md`（PRD 全文，重点 §10 非功能需求）

**Prompt**：

```
请对整个项目代码库进行全面、严格的代码审查。这是一个旅游预订 OTA 平台，包含 MVP（境内游）、一期（出境游+供应商+分销）、二期（邮轮+数据分析+多租户）三个阶段的全部代码。

执行前请先阅读以下文档：
1. .specify/memory/constitution.md（项目宪法，所有 MUST 原则均为不可违反的硬性约束）
2. specs/001-domestic-tour-mvp/spec.md（MVP 功能规格，FR-001~FR-030）
3. specs/002-outbound-supplier-distribution/spec.md（一期功能规格，FR-101~FR-189）
4. specs/003-cruise-analytics-tenant/spec.md（二期功能规格，FR-201~FR-262）
5. docs/travel_booking_system_v3.agent.final.md（PRD 全文，重点 §10 非功能需求、§12 数据库设计）

## 审查维度

### 一、安全漏洞（CRITICAL，宪法 Principle III）

逐项审查以下安全要求的实现正确性：

1. **认证与授权**
   - JWT RS256 签名是否正确实现（非 HS256 混用）
   - Access Token 有效期是否 ≤15 分钟
   - Refresh Token 是否有 Redis 黑名单机制
   - RBAC 三维权限（功能/数据/字段）是否完整实现
   - MFA 是否覆盖所有敏感操作（退款审批、权限变更、数据导出）
   - 登录失败锁定是否生效（5次/15分钟）
   - 密码策略是否符合等保三级（8位+复杂度+Argon2id）

2. **数据安全**
   - TLS 1.3 是否全站强制启用（HTTP→HTTPS 重定向）
   - AES-256-GCM 字段加密是否覆盖所有敏感字段（身份证号、护照号、手机号、银行卡号、API 密钥）
   - 加密密钥是否通过 KMS 管理，未硬编码在代码中
   - 数据库连接字符串、API 密钥等敏感配置是否通过环境变量或 Consul KV 管理
   - 日志中是否泄露敏感信息（密码明文、Token、身份证号、银行卡号）

3. **多租户数据隔离**
   - RLS 策略是否覆盖所有业务表
   - `app.current_tenant` 参数是否在每次连接时正确设置
   - 连接归还前是否执行 `RESET app.current_tenant`（防止连接池复用泄露）
   - 超级管理员 bypass_rls 是否有严格权限控制
   - Redis Key 前缀隔离是否一致（`tenant:{id}:{entity}:{pk}`）
   - Meilisearch 索引是否按租户分片

4. **输入校验与攻击防护**
   - SQL 注入防护（GORM 参数化查询，禁止字符串拼接 SQL）
   - XSS 防护（输出编码、CSP 头、禁止租户注入自定义 CSS/JS）
   - CSRF 防护（SameSite Cookie、CSRF Token）
   - 文件上传安全（类型校验、大小限制、路径遍历防护）
   - 限流配置是否覆盖全局/单IP/登录/支付等场景
   - 并发安全（库存预扣原子操作、配额校验原子计数器）

5. **审计日志**
   - 所有关键操作是否记录审计日志（登录、支付、退款、权限变更、租户状态变更）
   - 审计日志保留期限是否 ≥6 个月
   - 安全事件日志（失败登录、权限提升、异常检测）是否永久保留

### 二、功能遗漏（HIGH）

对照三阶段 spec.md 中的所有功能需求（FR-001~FR-262），逐一检查：

1. **MVP 功能完整性**（FR-001~FR-030）
   - 用户注册登录（手机号+验证码、微信授权、实名认证）
   - 产品搜索/筛选/详情（境内游特有维度）
   - 预订流程（四步向导、单房差、儿童价、超时未付）
   - 订单管理（状态机、退款、退改阶梯费率）
   - 后台管理（产品审核、订单处理、RBAC）

2. **一期功能完整性**（FR-101~FR-189）
   - 出境游产品（签证信息卡片、护照校验、签证代办、五节点状态机）
   - 供应商平台（入驻申请、二级审核、电子合同、工作台四大功能域、结算五步流程）
   - 分销体系（入驻、推广链接、二维码、佣金计算、防薅羊毛、等级体系、提现）
   - 支付扩展（银联支付、定金+尾款、部分退款）
   - 营销系统（四种优惠券、三种促销活动）
   - 财务管理（自动对账、退款分级审批、发票管理）
   - 抖音小程序（登录、支付、核心页面）

3. **二期功能完整性**（FR-201~FR-262）
   - 邮轮产品管理（邮轮公司、船只、船舶Profile、航次、舱房子类型、设施、值船文档、船票）
   - 邮轮C端（搜索、日历、详情、舱房对比、按人计价、预订、值船指南、船票下载）
   - 数据分析（销售看板、转化漏斗、RFM分析、留存分析、财务报表、导出）
   - 多租户（生命周期、RLS隔离、资源配额、品牌定制、独立支付配置、域名管理）
   - 营销增强（Banner、推荐位、专题活动页可视化编辑器）

### 三、业务规则正确性（HIGH）

检查以下关键业务规则的实现是否与 PRD 一致：

1. **订单状态机**（PRD 表6-5）
   - 状态流转是否完整（9个状态、合法转换路径）
   - 状态变更是否有审计日志
   - 并发状态更新是否有乐观锁保护

2. **退改阶梯费率**（PRD §6.2.4 表6-6）
   - 境内游退改规则是否正确实现
   - 邮轮退改规则是否独立配置（PRD §4.4.3）
   - 退款金额计算是否正确

3. **佣金计算规则**（PRD §8.7.1）
   - 基数规则（实付金额 = 产品总价 + 附加服务 - 优惠 - 积分 - 满减）
   - 比例规则（一级 ≥ 二级）
   - 归属规则（一级归直接推广者，二级归上级）
   - 上限规则（单笔总佣金 ≤ 实付金额 50%）
   - 退款退佣（全额/部分、冻结期内/外）

4. **防薅羊毛规则**（PRD §8.7.2）
   - 自购禁止（同账号/同设备/同Cookie）
   - 身份隔离
   - 设备关联（30天内多账号检测）
   - IP频率限制（同IP同链接1小时>10次）
   - 违规处罚阶梯

5. **舱房按人计价**（PRD §4.4.2）
   - 第1/2/3/4人独立手动定价
   - 可选年龄段差异化定价
   - 税费/服务费分项计算

6. **值船提醒三节点**（PRD §6.1.7）
   - 舱房号分配后即时提醒
   - 出发前30天提醒
   - 出发前7天最后提醒
   - 已下载船票/已完成值船自动跳过

### 四、性能问题（MEDIUM）

1. **数据库查询**
   - N+1 查询问题（检查 GORM Preload 使用是否合理）
   - 缺少索引的慢查询（检查 WHERE/JOIN 条件的字段是否有索引）
   - 大表全表扫描（检查是否有未分页的列表查询）
   - RLS 策略对查询性能的影响（tenant_id 是否在联合索引中）

2. **缓存使用**
   - 热点数据是否有 Redis 缓存
   - 缓存穿透/击穿/雪崩防护是否到位
   - 缓存与数据库的一致性策略

3. **并发安全**
   - 库存预扣是否使用 Redis 原子操作
   - 配额校验是否使用原子计数器
   - 订单创建是否有幂等保护
   - 支付回调是否有幂等处理

### 五、代码质量（MEDIUM）

1. **错误处理**
   - Go 函数是否显式处理错误（禁止 `_ = err`）
   - 错误信息是否对用户友好（禁止暴露内部实现细节）
   - 错误码是否统一（检查 error codes 包）

2. **日志规范**
   - 是否使用 zap 结构化日志（禁止 fmt.Println）
   - 日志级别是否正确（业务异常用 WARN，系统错误用 ERROR）
   - 敏感信息是否已脱敏

3. **代码组织**
   - 是否遵循 DDD 分层（handler → service → repository → model）
   - 循环依赖是否存在
   - 重复代码是否可以抽取为公共函数

4. **测试覆盖**
   - 核心业务逻辑（佣金计算、退改规则、库存管理、签证状态机）是否有单元测试
   - 关键流程（预订→支付→确认、退款、RLS隔离）是否有集成测试
   - 测试覆盖率是否 ≥70%

### 六、数据模型一致性（MEDIUM）

1. **迁移脚本与模型一致性**
   - GORM 模型字段与 SQL 迁移脚本是否一致
   - 索引定义是否与 data-model.md 一致
   - 外键关系是否正确

2. **状态枚举一致性**
   - Go 常量定义与数据库 CHECK 约束是否一致
   - 状态流转逻辑与 spec.md 描述是否一致

## 输出格式

请按以下格式输出审查报告：

### 发现汇总

| ID | 严重级别 | 类型 | 位置 | 问题描述 | 修复建议 |
|----|---------|------|------|----------|----------|
| R001 | CRITICAL | 安全 | 文件路径:行号 | 问题描述 | 修复建议 |
| R002 | HIGH | 功能遗漏 | 文件路径 | 问题描述 | 修复建议 |
| R003 | MEDIUM | 性能 | 文件路径:行号 | 问题描述 | 修复建议 |
| R004 | LOW | 代码质量 | 文件路径:行号 | 问题描述 | 修复建议 |

### 按维度统计

- 安全漏洞：X 个（CRITICAL: X, HIGH: X, MEDIUM: X）
- 功能遗漏：X 个
- 业务规则问题：X 个
- 性能问题：X 个
- 代码质量问题：X 个
- 数据模型问题：X 个

### 详细发现

（按严重级别从高到低，逐条详细描述每个发现，包含：文件路径、行号、问题代码片段、违反的 spec/PRD 条款、修复建议）

## 审查严格度

- **零容忍**：任何违反宪法 MUST 原则的代码均为 CRITICAL
- **严格对照**：所有 FR-### 必须有对应实现代码，否则为 HIGH
- **逐行审查**：安全相关代码（认证、加密、RLS）必须逐行审查
- **假设最坏**：审查时假设攻击者有合法账号，检查权限提升路径

将审查报告存为./docs/code_review_Round01.md
```

---

### 步骤 20：修复审查发现的问题

**目的**：根据步骤 19 的审查报告，修复所有发现的问题。

**Prompt**：

```
请根据代码审查报告修复所有发现的问题。

执行前请先阅读：
1. ./docs/code_review_Round01.md 步骤 19 生成的审查报告（包含所有发现的 ID、严重级别、位置、问题描述和修复建议）
2. .specify/memory/constitution.md（项目宪法，修复时不得违反任何 MUST 原则）

## 修复要求

### 修复优先级

按严重级别从高到低修复：
1. **CRITICAL**（安全漏洞、宪法违反）— 必须立即修复
2. **HIGH**（功能遗漏、业务规则错误）— 必须修复
3. **MEDIUM**（性能问题、代码质量）— 应当修复
4. **LOW**（代码风格、文档缺失）— 建议修复

### 修复规范

1. **安全修复**
   - 修复安全漏洞时不得引入新的安全问题
   - 加密相关修复必须使用项目统一的 AES-256-GCM 工具（`internal/shared/encryption/aes_gcm.go`）
   - RLS 修复必须同时检查 GORM Scope 和 PostgreSQL 策略两个层面
   - 修复后必须验证：跨租户查询被拒绝、敏感字段加密存储、日志无敏感信息泄露

2. **功能修复**
   - 修复功能遗漏时，必须同时实现后端 API 和前端页面（禁止只修后端不修前端）
   - 新增功能必须有对应的单元测试或集成测试
   - 修复业务规则时，必须对照 PRD 原文确认计算逻辑

3. **性能修复**
   - 新增索引必须评估对写入性能的影响
   - 缓存修复必须考虑缓存一致性
   - 并发修复必须使用原子操作（Redis INCRBY/SETNX 或数据库行锁）

4. **代码质量修复**
   - 重构时保持 API 兼容性
   - 提取公共函数时避免过度抽象
   - 修复错误处理时确保错误信息对用户友好

### 修复后自检

每个修复完成后，执行以下自检：
- [ ] 修复代码通过 golangci-lint / ESLint 检查
- [ ] 修复代码有对应的测试用例
- [ ] 修复未引入新的编译错误
- [ ] 安全修复已验证防护生效
- [ ] 功能修复已验证业务流程正确

### 输出格式

修复完成后，输出修复清单至./docs/review_01_fixed_report.md：

| 修复ID | 对应发现 | 修复文件 | 修复描述 | 测试验证 |
|--------|---------|----------|----------|----------|
| F001 | R001 | 文件路径 | 修复描述 | 测试方法 |
| F002 | R002 | 文件路径 | 修复描述 | 测试方法 |

## 严格约束

- **禁止跳过 CRITICAL 和 HIGH 级别的发现**：所有 CRITICAL 和 HIGH 必须修复，无法修复的需给出详细原因和替代方案
- **禁止引入新的宪法违反**：修复过程中不得违反项目宪法中的任何 MUST 原则
- **禁止只修后端不修前端**：功能修复必须同时覆盖后端 API 和前端页面
- **禁止删除测试代码**：修复过程中不得删除已有的测试用例
```

---

### 步骤 21：修复后二次审查

**目的**：验证步骤 20 的修复是否正确、完整，是否引入了新问题。

**Prompt**：

```
请对修复后的代码进行二次审查，验证所有修复是否正确、完整，是否引入了新问题。

执行前请先阅读：
1. ./docs/code_review_Round01.md 步骤 19 的原始审查报告（所有发现的列表）
2. ./docs 目录夏步骤 20 的修复清单（所有修复的列表）
3. .specify/memory/constitution.md（项目宪法）

## 审查内容

### 一、修复完整性验证

逐条检查步骤 19 的每个发现：

1. **CRITICAL/HIGH 发现是否全部修复**
   - 每个 CRITICAL 和 HIGH 发现是否有对应的修复记录
   - 未修复的是否有合理的替代方案说明

2. **修复是否正确**
   - 安全修复：是否真正消除了漏洞（而非仅掩盖）
   - 功能修复：是否完整实现了需求（而非仅修复表面症状）
   - 性能修复：是否真正改善了性能（而非引入新瓶颈）
   - 代码质量修复：是否提高了可维护性（而非增加了复杂度）

3. **修复是否引入新问题**
   - 安全修复是否引入新的安全漏洞
   - 功能修复是否破坏已有功能
   - 性能修复是否影响其他查询
   - 重构是否引入循环依赖

### 二、回归测试验证

1. **已有测试是否通过**
   - 运行所有单元测试（`go test ./...`）
   - 运行所有集成测试
   - 确认无测试回归

2. **新增测试是否覆盖修复**
   - 安全修复是否有对应的安全测试
   - 功能修复是否有对应的业务测试
   - 边界条件是否已覆盖

### 三、宪法合规复查

重新检查宪法中的所有 MUST 原则：

1. **API-First Design**：新增/修改的 API 是否有 OpenAPI 规范
2. **DDD Service Boundaries**：修复是否遵循 DDD 分层
3. **Security-by-Design**：所有安全要求是否满足
4. **Progressive Delivery**：修复是否破坏已有阶段的功能
5. **Code Quality**：lint 检查是否通过、测试覆盖率是否达标

### 四、端到端验证

对关键业务流程进行端到端验证：

1. **MVP 核心流程**
   - 用户注册→登录→搜索产品→预订→支付→查看订单→申请退款

2. **一期核心流程**
   - 出境游预订（含签证代办）→签证进度跟踪
   - 供应商入驻→审核→发布产品→处理订单→结算
   - 分销商入驻→生成推广链接→佣金计算→提现

3. **二期核心流程**
   - 邮轮搜索→选航次→选舱房→按人计价→预订→值船指南/船票
   - 租户创建→品牌配置→支付配置→RLS 隔离验证
   - 数据分析看板→RFM 分析→报表导出

## 输出格式

### 二次审查报告

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|----------|---------|---------|------|
| R001 (CRITICAL) | ✅ 已修复 | ✅ 验证通过 | — |
| R002 (HIGH) | ✅ 已修复 | ⚠️ 部分通过 | 仍有边界情况未覆盖 |
| R003 (MEDIUM) | ❌ 未修复 | — | 替代方案：xxx |

### 新引入问题

| ID | 严重级别 | 引入原因 | 问题描述 | 修复建议 |
|----|---------|---------|----------|----------|

### 最终结论

- **通过**：所有 CRITICAL/HIGH 已修复且验证通过，无新引入的 CRITICAL/HIGH 问题
- **有条件通过**：所有 CRITICAL 已修复，部分 HIGH 需跟进
- **不通过**：仍有 CRITICAL 未修复或新引入 CRITICAL 问题

## 严格度要求

- **二次审查标准高于首次**：首次审查可能遗漏的问题在二次审查中应被发现
- **修复验证必须实际执行**：不能仅看代码变更就判定修复正确，必须验证运行时行为
- **新引入问题同等对待**：修复过程中引入的新问题与原始问题同等严重
- **端到端验证不可省略**：必须实际运行关键业务流程，而非仅检查代码逻辑

将报告存为./docs/code_review_Round02.md
```

---

### 步骤 22：修复二次审查（Round 02）发现的问题

**目的**：Round 02 二次审查发现，大量在步骤 20 中被宣称"已修复"的问题实际上未被真正解决（部分甚至代码与首次发现时逐字节相同），同时步骤 20 的大规模并行修复本身引入了多项新的 CRITICAL 级回归（服务无法启动、迁移管道损坏、RLS 隔离新增语法错误、越权漏洞等）。本步骤要求对 Round 02 报告中的**全部**未通过项与新引入问题进行修复，且修复必须以真实运行时验证为准，不得仅凭代码走查或 `go test` 通过就宣称修复完成。

**必读文档（严格按以下顺序阅读，缺一不可）**：

1. `.specify/memory/constitution.md`（项目宪法，修复时不得违反任何 MUST 原则，尤其 Principle III 安全基线与 Principle IV 渐进式交付）
2. `docs/code_review_Round01.md`（第一轮审查报告，169 项原始发现的完整描述、位置、修复建议——用于理解每个 R-ID 的原始上下文）
3. `docs/review_01_fixed_report.md`（第一轮修复总结报告，注意：本报告部分结论已被 Round 02 证伪，仅作背景参考，不可直接采信其"已修复"结论）
4. `docs/review_01_remaining_fixes.md`（第一轮遗留问题清单）
5. `docs/review_01_batch_order_cruise.md`（Order/Cruise/Payment 域批次修复报告）
6. `docs/review_01_batch_product.md`（Product 域批次修复报告）
7. `docs/review_01_batch_dist_mkt.md`（Supplier/Distribution/Marketing/Tenant 域批次修复报告）
8. `docs/review_01_test_fixes.md`（测试修复报告）
9. **`docs/code_review_Round02.md`（本次要修复的核心依据：二次审查报告，包含逐条验证结论表、全部新引入问题清单、端到端验证结果、最终结论与分阶段修复建议——必须逐条对照执行）**
10. **`docs/code_review_Round02_order_payment_visa.md`（Order/Payment/Visa 域完整证据报告，含真实复现命令、堆栈、SQL 报错原文）**
11. **`docs/code_review_Round02_marketing_tenant_analytics.md`（Marketing/Tenant/Analytics 域完整证据报告，含真实复现命令、并发压测结果）**

**关键源码文件（修复第一阶段问题时必须直接阅读，Round 02 报告已给出精确定位）**：

- `internal/common/router/router.go`（服务启动 panic 的路由冲突所在文件；也是绝大多数模块路由注册/依赖装配的中心文件）
- `internal/shared/middleware/rls_hook.go`（`SetTenantOnGormDB`/`WithTenantSession`/`WithTenantTransaction`，`SET LOCAL` 绑定参数语法错误所在文件）
- `internal/shared/middleware/tenant_scope.go`、`internal/shared/middleware/tenant_context.go`（RLS 相关但当前未被正确接入的辅助代码）
- `configs/config.yaml`（`database.user` 仍为 `postgres` 超级用户）
- `migrations/`（全目录，重点核对 `034_rls_policies.up.sql`、`040_banner.up.sql`，以及 `050_*`/`053_*`/`054_*`/`055_*`/`056_*` 前缀重复的全部文件）
- `internal/user/model/user.go`、`internal/user/repository/user_repo.go`（`id_card_hash`/`last_login_at` 缺失迁移列问题）
- `internal/admin/handler/auth.go`（`hashPasswordForHandler` 编码不一致问题）
- `internal/shared/middleware/supplier_isolation.go`、`internal/supplier/handler/router.go`（`X-Supplier-ID` 越权问题）
- `internal/distribution/repository/promotion_link_repo.go`、`internal/order/service/order.go`（推广码跨租户问题）
- `internal/tenant/handler/router.go`（租户自服务路由缺失 `TenantContext` 中间件问题）
- `internal/supplier/service/settlement_service.go`、`internal/distribution/handler/router.go`（结算服务/佣金追回服务未接线问题）

**Prompt**：

```
请修复 docs/code_review_Round02.md 二次审查报告中发现的全部问题，包括仍未解决的原始发现和本轮新引入的问题。

执行前请严格按以下顺序完整阅读：
1. .specify/memory/constitution.md（项目宪法，修复时不得违反任何 MUST 原则）
2. docs/code_review_Round01.md（第一轮审查报告，169 项原始发现，用于理解每个 R-ID 的完整上下文和原始位置）
3. docs/review_01_fixed_report.md、docs/review_01_remaining_fixes.md、docs/review_01_batch_order_cruise.md、docs/review_01_batch_product.md、docs/review_01_batch_dist_mkt.md、docs/review_01_test_fixes.md（第一轮修复过程文档，仅作背景参考；注意其中部分"已修复"结论已被 Round 02 证伪，不可直接采信）
4. docs/code_review_Round02.md（**本次修复的核心依据**：二次审查报告第二节逐条验证表、第三节新引入问题表、第六节端到端验证结果、第七节最终结论与分阶段修复建议）
5. docs/code_review_Round02_order_payment_visa.md（Order/Payment/Visa 域完整证据，含真实复现命令与报错原文）
6. docs/code_review_Round02_marketing_tenant_analytics.md（Marketing/Tenant/Analytics 域完整证据，含真实并发压测结果）

## 修复范围

必须修复 docs/code_review_Round02.md 第二节表格中标记为「❌ 未修复/验证失败」和「⚠️ 部分修复」的**全部**条目，以及第三节「新引入问题」表格中列出的**全部**问题（N001-N017 及 3.3 节摘要列出的 MEDIUM/LOW 级问题）。不得以"已在 Round 01 处理过"为由跳过任何一项——Round 02 报告中每一条都是独立、可复现的验证结论。

## 强制性修复顺序（严格按 docs/code_review_Round02.md 第七节"后续建议"的阶段划分执行，禁止打乱顺序）

### 阶段一（阻断性，必须最先修复，且修复后必须能让系统真正跑起来）
1. N001：修复 internal/common/router/router.go 中 `/orders/:orderNo/refund-preview` 与 `/orders/:id` 的路由通配符冲突（服务启动 panic）。
2. N003：修复 migrations/ 目录下 050/053/054/055/056 前缀重复的迁移文件，重新编号为唯一、单调递增的版本号。
3. N004：修复 migrations/034_rls_policies.up.sql 对 analytics_daily_sales/user_rfm/product/main_order 的重复 CREATE POLICY（这些表已被 021/022/023/024 迁移正确处理，034 中对应语句应删除而非重复）。
4. N005：修复 migrations/040_banner.up.sql 中 idx_banner_active 索引名与 006_create_homepage.up.sql 中同名索引的冲突（重命名新索引）。
5. N002：修复 internal/shared/middleware/rls_hook.go 中 `SET LOCAL app.current_tenant = ?` 的绑定参数语法错误（PostgreSQL 的 SET/SET LOCAL 不支持绑定参数），改用安全的整数字面量拼接或 `SELECT set_config('app.current_tenant', $1, true)`。
6. N006：为 user_account.id_card_hash、user_account.last_login_at 补充缺失的迁移列；将 user_account/admin_user/distributor/frequent_traveller/order_traveller 的 phone 列类型放宽（不再是 VARCHAR(20)，需容纳 AES-256-GCM 密文长度）。

**阶段一验收标准（每项修复后必须实际执行，而非仅代码审阅）**：
- 使用真实本地 PostgreSQL + Redis 环境，从空数据库开始，用真实 golang-migrate CLI（`migrate -path migrations -database ... up`）完整跑通全部迁移文件，不允许任何报错或 dirty 状态。
- 编译并实际启动 cmd/server 二进制（`go run ./cmd/server` 或编译后执行），确认进程正常监听端口而不 panic。
- 通过真实 HTTP 请求验证：手机号+验证码注册登录成功、GET /api/v1/products 返回 200、GET /api/v1/orders（已登录）返回 200。

### 阶段二（安全与资金完整性，上线前必须）
1. 真正落实 R001：在 configs/config.yaml 中更换为非超级用户数据库角色（NOBYPASSRLS），并提供对应的角色创建脚本/迁移；阶段一完成后，用真实非超级用户角色重新验证跨租户查询确实被 RLS 拦截。
2. N007：修复 internal/shared/middleware/supplier_isolation.go 中 X-Supplier-ID 请求头越权回退逻辑，供应商身份必须完全由服务端通过 user_id 查询确定。
3. N008：为 internal/distribution/repository/promotion_link_repo.go 全部方法补充 tenant_id 过滤，并在 internal/order/service/order.go 的 resolvePromotionLink 中校验推广码所属租户与订单租户一致。
4. R055：修复 internal/admin 遗留 Banner 系统的 tenant_id 隔离（补充查询过滤，或明确下线该系统并完成向 internal/marketing 新版 Banner 系统的迁移）。
5. N013：为 internal/supplier/service/settlement_service.go 补充管理端 handler 与定时生成任务，使已实现的分级审批/防跳过/真实数据聚合逻辑真正可达。
6. N014：将 internal/distribution 中的 RecoveryService.ProcessRefundRecovery 接入退款完成后的真实触发路径（订单退款服务或 NATS 事件订阅）。
7. R031 剩余部分：为 DepositService、BalanceService 补充 HTTP handler 与路由注册，并在 PaymentService.CreatePayment/handleVerifiedCallback 中根据 order.PaymentMode 正确分支处理定金/尾款支付。
8. N009：修复 internal/admin/handler/auth.go 中 hashPasswordForHandler 与校验侧编码不一致的问题（ChangePassword 路径）。
9. N015：为 internal/tenant/handler/router.go 的自服务路由分组补充 sharedmw.TenantContext 中间件。
10. N016/R059：明确 internal/tenant/service/tenant_jwt_key_provider.go 的产品决策——要么真正接入 internal/common/middleware.JWTManager 实现按租户签名验签，要么修改代码注释和日志消除"已启用按租户密钥隔离"的误导性表述。

### 阶段三（功能完整性与真实性核查）
1. 逐条重新核实 docs/code_review_Round02.md 中标记为「❌ 声称修复但未修复」的条目（包括但不限于 R075、R106、R116、R147、R148），确认这些问题被真正解决而非再次留下未接线的死代码。
2. 修复 N010（internal/order/handler/outbound_booking_handler.go 中 CreateOrder 调用参数顺序颠倒）、N011/N012（internal/payment/service/partial_refund.go 的 tenant_id 过滤缺失与硬编码 0）、N017（优惠券 per_user_limit 并发竞态，参照已验证有效的设备限领 Redis Lua 脚本方案）。
3. 补齐 R039（邮轮下单 main_order 外键约束冲突，需为邮轮订单增加专用列或改用多态判别字段而非复用境内游 product/departure_date 外键）、R035/R038（Cruise 域 Redis 释放 key 冲突、IsCheckInCompleted 因 N002 而报错）。
4. 补齐 R112（常用出游人 20 人上限的并发保护，internal/user/repository/traveller_repo.go 中 GORM v1 语法的 FOR UPDATE 对 GORM v2 无效，需改为 `Clauses(clause.Locking{...})`）。
5. 为提现、优惠券限领、出游人上限、库存预留等并发敏感路径，使用真实 PostgreSQL + Redis（而非仅 SQLite/mock）编写 -race 并发压测，压测轮数不少于 5 轮、并发数不少于 20，确认不变量在全部轮次中成立。

### 阶段四（持续改进）
1. 将"GORM 模型字段 ⇔ 迁移列一致性"校验制度化为 CI 强制检查脚本。
2. 建立"新增导出函数是否存在非测试代码调用点"的代码评审检查项（可用 `grep`/静态分析辅助），杜绝"写代码不接线"模式反复出现。
3. 补充版本控制的 .golangci.yml 配置文件，并在 CI 中显式声明该配置文件路径。
4. 在 CI 中新增"从零环境冒烟测试"Job：真实拉起 PostgreSQL + Redis 容器 → 用 golang-migrate 跑通全部迁移 → 编译并启动 cmd/server 二进制 → 对 /health、/ready 及若干核心端点做黑盒探活 → 全部通过后才允许合并。

## 修复规范（与步骤 20 一致，但本轮额外强制以下三条）

1. **禁止仅凭 `go build`/`go test` 通过就宣称修复完成**：docs/code_review_Round02.md 已证明，本报告列出的全部 CRITICAL 级问题（N001-N008）均在 `go build ./...` 与 `go test ./...` 全绿的情况下依然真实存在。每项修复必须在真实 PostgreSQL + Redis 环境下、通过实际启动 cmd/server 二进制或直接的数据库操作验证行为符合预期，并将验证命令与输出记录在修复报告中。
2. **禁止仅修复报告点名的文件，忽略同一目录/同一模式的兄弟文件**：Round 02 报告反复发现"点名文件已修复、同域同模式的其他文件原样未动"的情况（如 R071 的 rbac_test.go、R113 的 auth.go/traveller.go）。修复某类问题时，必须对整个受影响域做同类模式的全量 grep 排查，不能只改被点名的那一个文件。
3. **禁止在未确认真实生产调用点的情况下宣称"已接线"**：Round 02 报告发现多个"函数实现完全正确但零生产调用点"的案例（RecoveryService、SettlementService、AuditLogService.LogWithTx、ActivityEngine.DeductActivityStock、TenantJWTKeyProvider）。每完成一项"接入调用"类修复后，必须用 `grep -rn "<函数名>("` 确认除测试文件外至少存在一个生产代码调用点，并在修复报告中列出该调用点的文件:行号。

### 修复后自检（每项修复必须逐条勾选）

- [ ] 修复代码通过 `go build ./...` 与 `go vet ./...`
- [ ] 涉及数据库 schema 的修复，已在真实 PostgreSQL（非 SQLite）上通过 golang-migrate 或等效方式实际应用并验证
- [ ] 涉及路由/服务启动的修复，已实际编译并启动 cmd/server 二进制确认无 panic
- [ ] 涉及并发/竞态的修复，已用 -race 并进行真实多协程压测（不少于 20 并发、5 轮）验证不变量成立
- [ ] 涉及"函数是否被调用"的修复，已用 grep 确认存在非测试代码的真实调用点
- [ ] 安全修复已验证防护在真实环境生效（而非仅代码逻辑正确）
- [ ] 未引入新的编译错误、未删除已有测试用例

### 输出格式

修复完成后，输出修复清单至 ./docs/review_02_fixed_report.md：

| 修复ID | 对应发现（Round02 ID/N编号） | 修复文件 | 修复描述 | 真实环境验证方法与输出 |
|--------|---------------------------|----------|----------|----------------------|
| F001 | N001 | internal/common/router/router.go | 修复描述 | 实际启动命令与结果 |
| F002 | R001 | configs/config.yaml, migrations/xxx | 修复描述 | 真实非超级用户角色跨租户查询验证结果 |

## 严格约束

- **禁止跳过阶段一任何一项**：阶段一未全部完成前，系统处于无法启动/无法部署状态，后续阶段的任何验证都失去意义。
- **禁止仅在 SQLite 或 mock 环境中验证数据库相关修复**：本轮全部 CRITICAL 新增问题都是因为此前的验证从未使用真实 PostgreSQL。
- **禁止引入新的宪法违反，尤其 Principle III（安全）与 Principle IV（渐进式交付）**。
- **禁止只修后端不修前端**（如涉及前端调用的接口变更）。
- **禁止删除测试代码**，但允许并鼓励将自我引用式的伪测试（Round 02 报告中点名的多处）重写为真正调用生产代码的测试。
- 修复完成后，建议重新触发一轮独立的第三方审查（可复用步骤 21 的 Prompt 模板，将文档路径改为 docs/code_review_Round02.md 与 docs/review_02_fixed_report.md），验证本轮修复不再重复"写了代码但未接线/未用真实环境验证"的模式。
```

---

## 贯穿全阶段的持续步骤

### 持续 A：更新 Agent 上下文

**Skill**：`/speckit-agent-context-update`

**触发时机**：每次完成 `/speckit-plan` 后执行一次

**Prompt**：

```
/speckit-agent-context-update

请更新 CLAUDE.md 中的 Spec Kit 管理区域，使其指向最新的 plan.md 文件路径。
```

---

### 持续 B：收敛检查

**Skill**：`/speckit-converge`

**触发时机**：每个阶段（MVP/一期/二期）的 `/speckit-implement` 完成后执行

**Prompt**：

```
/speckit-converge

请评估当前代码实现与 spec.md、plan.md、tasks.md 的对齐程度。

执行前请先阅读以下文档：
1. specs/003-cruise-analytics-tenant/spec.md, plan.md, tasks.md
2. .specify/memory/constitution.md（项目宪法）
3. docs/travel_booking_system_v3.agent.final.md 的对应章节（按阶段参照目录表）

## 检查范围

1. 所有功能需求（FR-###）是否已实现
2. 所有成功标准（SC-###）是否已满足
3. 所有用户故事的验收场景是否已覆盖
4. 实施计划中的技术决策是否已落地
5. 项目宪法中的 MUST 原则是否无违反
6. PRD 对应章节的关键业务规则是否无遗漏

## 期望输出

- 如果存在未实现的需求：将剩余工作作为新任务追加到 tasks.md
- 如果全部已实现：报告"已收敛"并建议后续工作
```

---

## 附录：执行顺序总览

```
Phase 0（项目初始化）
  ├── 步骤 1: /speckit-constitution          ← 建立项目宪法（读 PRD 概览）
  └── 步骤 2: /speckit-clarify               ← 澄清需求冲突（读 PRD 全文）

Phase 1（MVP 规格定义）
  ├── 步骤 3: /speckit-specify               ← MVP 功能规格（读 PRD §4.1, §4.2, §6, §10, §12）
  └── 步骤 4: /speckit-plan                  ← MVP 实施计划（读 PRD §3, §5, §10, §12）
       └── 持续 A: /speckit-agent-context-update

Phase 2（MVP 实施）
  ├── 步骤 5: /speckit-tasks                 ← 任务拆解（读 PRD §12）
  ├── 步骤 6: /speckit-analyze               ← 跨文档分析（读 PRD §4.1, §4.2, §10）
  ├── 步骤 7: /speckit-implement             ← 代码实现（读 PRD §5, §10, §12）
  ├── 步骤 8: /speckit-checklist             ← 验收检查（读 PRD §4.1, §4.2, §10）
  └── 持续 B: /speckit-converge              ← 收敛检查

Phase 3（一期规格与实施）
  ├── 步骤 9:  /speckit-specify              ← 一期功能规格（读 PRD §4.3, §5-§8, §11）
  ├── 步骤 10: /speckit-plan                 ← 一期实施计划（读 PRD §3, §5, §11, §12）
  │    └── 持续 A: /speckit-agent-context-update
  ├── 步骤 11: /speckit-tasks                ← 一期任务拆解（读 PRD §7, §8）
  ├── 步骤 12: /speckit-analyze              ← 跨文档分析（读 PRD §4.3, §7, §8, §11）
  ├── 步骤 13: /speckit-implement            ← 一期代码实现（读 PRD §5, §11）
  └── 持续 B: /speckit-converge

Phase 4（二期规格与实施）
  ├── 步骤 14: /speckit-specify              ← 二期功能规格（读 PRD §4.4, §6, §9, §10）
  ├── 步骤 15: /speckit-plan                 ← 二期实施计划（读 PRD §3, §9, §12）
  │    └── 持续 A: /speckit-agent-context-update
  ├── 步骤 16: /speckit-tasks                ← 二期任务拆解（读 PRD §4.4, §9）
  ├── 步骤 17: /speckit-analyze              ← 跨文档分析（读 PRD §4.4, §9, §10）
  ├── 步骤 18: /speckit-implement            ← 二期代码实现（读 PRD §9, §10, §12）
  └── 持续 B: /speckit-converge

Phase 5（全项目代码审查）
  ├── 步骤 19: 全项目代码审查（第一遍）      ← 安全漏洞/功能遗漏/业务规则/性能/代码质量
  ├── 步骤 20: 修复审查发现                   ← 按 CRITICAL→HIGH→MEDIUM→LOW 优先级修复
  ├── 步骤 21: 修复后二次审查                 ← 验证修复正确性+回归测试+端到端验证（真实环境）
  └── 步骤 22: 修复二次审查发现的问题         ← 按四阶段优先级修复未解决项+新引入问题（强制真实环境验证）
```
