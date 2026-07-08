# 旅游预订 OTA 平台 —— 全面代码审查报告（Round 01）

**审查日期**: 2026-07-06
**审查范围**: 全代码库（MVP 境内游 + 一期出境游/供应商/分销 + 二期邮轮/数据分析/多租户）
**审查依据**: `.specify/memory/constitution.md` v1.0.0、`specs/001-domestic-tour-mvp/spec.md`（FR-001~030）、`specs/002-outbound-supplier-distribution/spec.md`（FR-101~189）、`specs/003-cruise-analytics-tenant/spec.md`（FR-201~262）、`docs/travel_booking_system_v3.agent.final.md`（PRD 全文）
**审查方法**: 人工逐行审查安全基础设施（JWT/RBAC/MFA/RLS/加密/限流/审计）+ 6 个并行专项子审查（User/Admin、Product、Order/Payment/Visa、Cruise、Supplier/Distribution、Marketing/Tenant/Analytics），覆盖全部 `internal/` 业务代码、`migrations/`、路由装配（`internal/common/router/router.go`）、`cmd/*` 入口

---

## 零、审查结论总览（执行摘要）

本次审查共识别 **169 项发现**：CRITICAL 65 项、HIGH 44 项、MEDIUM 42 项、LOW 18 项。审查结果表明，代码库存在若干**系统性、架构级**问题，其严重程度超出常规"代码缺陷"范畴，建议项目负责人优先关注以下 10 项结论：

1. **多租户 RLS 隔离机制在整个系统中完全不生效**（R001）。数据库连接使用 `postgres` 超级用户（天生 BYPASSRLS），应用层从未执行 `SET app.current_tenant`，专为此设计的 `internal/shared/middleware` 方案完全未接入生产路由。二期全部多租户能力（FR-241~251）在当前实现下没有数据库层防护。
2. **项目当前无法通过 `go build ./...`**（R016 附属证据 / OP-002、OP-003；R033 / CR-001）。`internal/order/handler/outbound_booking_handler.go` 与 `internal/cruise/handler/router.go` 存在类型不匹配和参数个数错误的编译错误；`go.mod` 缺少 OpenTelemetry 依赖。这意味着本报告中大量"生产是否可达"的判断需要以"此编译错误被修复"为前提。
3. **供应商开放平台与二级分销体系（spec 002 全部 FR-125~160）的全部 HTTP API 从未注册到运行中的服务器**（R040）,前端/契约文档与后端实现完全脱节。
4. **多租户管理模块（`internal/tenant`）与营销系统（`internal/marketing` 除数据分析外）同样从未接入生产路由**（R053、R054）。
5. **支付回调链路名不副实**：支付宝/微信真实 webhook 收到通知后从不更新订单状态（R022）；银联签名验证是恒定放行的桩代码（R020、R021）；银联网关整体未接入路由（R023）。
6. **邮轮下单接口会真实预扣库存但从不创建订单记录**（R039 / CR-007），且库存预扣后 30 分钟自动释放的任务从未启动（R036 / CR-003），意味着邮轮库存会持续净损耗至耗尽。
7. **管理员密码哈希编码不一致，导致正常创建的管理员账号无法用正确密码登录**（R003 / UA-002），叠加 `admin_user` 表缺少代码引用的三个列（R002 / UA-001），后台管理员认证体系在真实数据库上很可能完全不可用。
8. **MFA 双因素认证是"注册即放行"的空壳实现**（R005 / UA-004），FR-030 要求的退款审批/权限变更 MFA 保护事实上从未生效。
9. **优惠券核销接口存在完整的 IDOR 越权漏洞链**，任意用户可窃取/挪用他人优惠券（R058 / MTA-006），叠加 `CouponClaimRepository` 全线缺失 `tenant_id` 过滤（R057 / MTA-004）。
10. **测试覆盖率的"真实性"存在系统性问题**：`backend/tests/`（已确认为孤立死代码树）、`internal/distribution/service/commission_service_test.go`、`tests/unit/guest_validation_test.go`、`internal/admin/repository/admin_user_repo_test.go` 等多处测试并未调用生产代码，而是在测试文件内重新实现一份简化逻辑并自我验证，构成 Constitution "≥70% 覆盖率" 要求的**虚假达标**。

**关于本报告的解读方式**：许多 CRITICAL 发现的直接后果是"功能在生产环境不可达"（路由未注册、服务未接线），这意味着对应的越权/注入类风险目前尚不能被外部攻击者直接利用；但这些都是**上线前必须修复的阻断性缺陷**，且一旦接入路由但未同步修复其中的安全缺陷（如 IDOR、明文存储、签名校验缺失），将立即成为可被利用的生产漏洞。报告在具体条目中对此做了区分说明。

---

## 一、发现汇总表

> 说明：为便于溯源，每条发现保留了子审查报告中的原始编号（括号内）。详细描述见"四、详细发现"章节对应 ID。

### 1.1 CRITICAL 级别（65 项）

| ID | 类型 | 位置 | 问题描述 | 修复建议 |
|----|------|------|----------|----------|
| R001 | 安全漏洞 | `configs/config.yaml`; `migrations/034_rls_policies.sql`等; `internal/common/router/router.go`; `internal/shared/middleware/*` | 多租户RLS会话变量`app.current_tenant`从未被应用层设置，DB用户为postgres超级用户天生绕过RLS，专门设计的RLS连接管理方案完全未接入生产路由 | 更换非超级用户DB角色；在请求生命周期内于同一连接上执行`SET LOCAL app.current_tenant`并保证同一连接执行业务查询；接入`internal/shared/middleware`方案或重新设计 |
| R002 (UA-001) | 数据模型 | `migrations/005_create_admin.up.sql`; `internal/admin/model/admin.go` | `AdminUser`模型引用的`password_changed_at`/`login_fail_count`/`locked_until`三列在迁移中不存在，真实DB上INSERT/UPDATE会报SQL错误 | 补充迁移文件添加三列 |
| R003 (UA-002) | 安全漏洞 | `internal/admin/service/rbac.go:340-349`; `internal/admin/handler/auth.go:218-260` | 密码哈希生成用hex编码，校验用base64解码，编码不匹配导致正常密码永远校验失败 | 统一编码方案（推荐base64.RawStdEncoding），补充hash→verify往返测试 |
| R004 (UA-003) | 安全漏洞 | `internal/admin/handler/auth.go:221-230` | `verifyPassword`对非标准格式哈希"fail open"（非空即通过），认证绕过 | 改为fail closed，非法格式一律拒绝 |
| R005 (UA-004) | 安全漏洞 | `internal/common/middleware/mfa.go:44-48`; `internal/admin/handler/rbac.go:294-336` | MFA未注册时直接放行；MFASetup/MFAVerify均为桩代码，从未真正生成/校验TOTP密钥 | 实现真实TOTP注册/校验流程；评估未注册时是否应拒绝敏感操作 |
| R006 (UA-005) | 安全漏洞 | `internal/admin/service/refund_review.go`; `internal/common/router/router.go:399-404` | 退款审核路由未挂`SupplierDataIsolation`中间件，任意供应商角色可查看/审批其他供应商的退款 | 补充中间件+repository层supplier_id过滤 |
| R007 (UA-006) | 功能遗漏 | `migrations/005_create_admin.up.sql`; 全admin/user域 | RBAC"字段权限"维度完全空白，只有一刀切的展示脱敏，没有按角色决定字段可见/可编辑的机制 | 增加field类型权限点+校验逻辑 |
| R008 (UA-007) | 安全漏洞 | `migrations/001_create_users.up.sql`; `internal/user/model/user.go` | 手机号（宪法明确列举的敏感字段）全部明文存储，从未加密 | 引入phone_hash盲索引+AES-GCM加密展示分离方案 |
| R009 (PR-001) | 安全漏洞 | `internal/product/model/product.go`; 全product repository | 产品域全部表无tenant_id列/过滤，Country/VisaMaterialTemplate虽有字段但查询未使用 | 补充tenant_id列并在所有查询中过滤 |
| R010 (PR-002) | 安全漏洞 | `internal/product/service/search_sync_service.go`; `internal/shared/search/tenant_search.go` | Meilisearch同步硬编码单一索引"products"，正确的按租户分片方案(tenant_search.go)零调用 | 改用`products_tenant_{tenant_id}`分片索引 |
| R011 (PR-003) | 安全漏洞 | `internal/product/handler/search_handler.go:163-186` | Meilisearch过滤表达式用fmt.Sprintf拼接用户输入，无转义，存在过滤语言注入 | 改用SDK结构化过滤或转义引号 |
| R012 (PR-004) | 数据模型 | `migrations/002_outbound_tables.sql`等30+文件; CI/deploy脚本 | 迁移文件命名不符合golang-migrate规范(缺.up/.down后缀)，会被静默忽略不执行 | 重命名全部迁移文件并加CI校验 |
| R013 (PR-005) | 数据模型 | `migrations/002_outbound_tables.sql:38-45` | 引用不存在的product.tenant_id列建索引，语句本身会报错 | 先补充tenant_id列再建索引 |
| R014 (PR-006) | 安全漏洞 | `migrations/034_rls_policies.sql:78-83` | 表名判断用复数"products"，真实表名为单数"product"，条件永不匹配，RLS从未对product表启用 | 修正表名，改用显式ALTER TABLE而非反射式EXECUTE |
| R015 (PR-007) | 数据模型 | `internal/product/model/country.go:86`; `migrations/002_outbound_tables.sql:51-64` | VisaMaterialTemplate模型有created_at字段，迁移表定义中不存在该列 | 迁移补充created_at列 |
| R016 (OP-001) | 安全漏洞/数据模型 | `migrations/003/004_*.sql`; order/payment repository全部 | main_order/payment_transaction/refund_record等核心表完全没有tenant_id列 | 补充tenant_id列+索引+查询过滤 |
| R017 (OP-002) | 代码质量 | `internal/order/handler/outbound_booking_handler.go` | 引用不存在的类型/字段（PassportRepository、字段名不匹配），导致internal/order/handler包编译失败 | 修复字段引用或临时移出构建 |
| R018 (OP-003) | 代码质量 | `internal/common/middleware/tracing.go`; `go.mod` | 导入OpenTelemetry包但go.mod未声明依赖，全项目编译失败 | 补充go.mod依赖并go mod tidy |
| R019 (OP-004) | 安全漏洞 | `internal/payment/gateway/unionpay.go:164-186` | 银联回调签名验证`VerifyNotification`恒定返回true，未实现RSA-SHA256验签 | 接入真实验签SDK，失败必须拒绝 |
| R020 (OP-005) | 安全漏洞 | `internal/payment/service/wechat.go:218-249` | 微信支付回调签名验证只检查请求头非空，从未真正验签 | 用wechatpay-go SDK做真实验签 |
| R021 (OP-006) | 功能遗漏/安全漏洞 | `internal/payment/handler/payment.go:89-158` | 支付宝/微信真实webhook验签后计算结果被丢弃，从未调用HandleCallback更新状态 | 解析订单号并调用真实回调处理 |
| R022 (OP-007) | 功能遗漏 | `internal/common/router/router.go` | 银联网关/回调handler从未实例化注册，银联支付渠道生产不可达 | 补充路由注册 |
| R023 (OP-008) | 安全漏洞 | `internal/payment/handler/unionpay_notify.go:100-131` | 银联后台通知未校验交易金额与订单应付金额一致 | 增加金额比对，不一致拒绝 |
| R024 (OP-009) | 功能遗漏/业务规则 | `internal/payment/handler/partial_refund_handler.go` | 部分退款API全为空壳桩代码且未接入路由，恒定返回硬编码成功 | 删除或补全真实实现并接入路由 |
| R025 (OP-010) | 业务规则/安全漏洞 | `internal/order/service/refund.go:90-188` | 退款申请存在TOCTOU竞态，退款金额计算未扣减历史已退款，可能累计超退 | 加事务/唯一约束，累计校验已退款额 |
| R026 (OP-011) | 安全漏洞/代码质量 | `internal/order/service/refund.go:300-330` | `executeRefund`从不调用真实支付渠道退款API，无条件标记退款成功（当前为死代码但设计危险） | 删除或补齐真实渠道调用 |
| R027 (OP-012) | 功能遗漏 | `internal/order/handler/passport_handler.go:71,157` | 护照信息CreatePassport/GetPassportList从不落库，PassportRepository不存在 | 实现真实持久化 |
| R028 (OP-013) | 业务规则 | `internal/order/service/order.go` (CreateOrder) | 通用下单主链路完全没有护照有效期校验，FR-121强制拦截要求可被绕过 | 前移护照校验到CreateOrder |
| R029 (OP-014) | 安全漏洞/业务规则 | `internal/order/service/pricing.go:106-186` | 出行人is_child/is_infant完全由客户端决定，未与出生日期交叉校验，价格可被篡改 | 用IsChildByBirthDate等函数交叉校验 |
| R030 (OP-015) | 功能遗漏 | `internal/common/router/router.go` | 签证服务模块(F-V-001~015)全部handler从未接入路由 | 补充路由注册 |
| R031 (OP-016) | 功能遗漏 | `internal/common/router/router.go`; deposit/balance/overdue/proactive_query/reconciliation服务 | 定金尾款/主动查询/自动对账五大服务整体未接入路由，且回调方法只改内存对象不落库 | 接入路由+补充持久化调用 |
| R032 (OP-017) | 数据模型/业务规则 | `migrations/007_payment_extension.sql:16-31` | 定金/优惠金额列用DECIMAL(12,2)，与Go侧int64"分"约定冲突，存在100倍金额错误风险 | 统一为整数分类型 |
| R033 (CR-001) | 代码质量 | `internal/cruise/handler/router.go:47-51` | 5处服务构造函数调用参数个数不匹配真实签名，编译错误，阻塞整条依赖链 | 修正调用参数 |
| R034 (CR-002) | 数据模型/安全漏洞 | `migrations/034_rls_policies.sql`对比017-020 | 对同4张表重复CREATE POLICY，会报错导致整个034事务回滚，使多张表RLS从未真正启用 | 改为DROP IF EXISTS再CREATE，或删除重复语句 |
| R035 (CR-003) | 功能遗漏 | `internal/cruise/task/inventory_release_task.go` | 30分钟未支付自动释放库存任务从未被实例化/启动 | 接入真实调度(Asynq/cron) |
| R036 (CR-004) | 功能遗漏 | `internal/cruise/service/cabin_room_service.go`; router.go cabin-rooms路由组 | 舱房号分配到订单的功能完全不存在，CabinRoom.OrderID从未被写入 | 新增AssignToOrder方法+路由 |
| R037 (CR-005) | 功能遗漏 | `internal/cruise/event/cabin_assigned_handler.go` | 舱房分配事件处理器从未注册为NATS订阅者，且两处subject常量定义不一致 | 补充事件发布+订阅注册，统一subject常量 |
| R038 (CR-006) | 功能遗漏 | `internal/cruise/task/checkin_reminder_task.go` | 出发前30天/7天值船提醒定时任务从未启动 | 接入真实调度 |
| R039 (CR-007) | 功能遗漏 | `internal/cruise/service/cruise_booking_service.go:124-163` | 邮轮下单接口真实预扣库存但从不创建订单记录，返回order_id=0的假订单 | 补充真实订单落库+支付发起，失败需回滚库存 |
| R040 (SD-001) | 功能遗漏 | `internal/distribution/handler/router.go`; `internal/supplier/handler/router.go`; `cmd/*/main.go` | 供应商与分销的全部HTTP API从未注册到运行中的服务器（约35个handler文件） | 接入路由或明确微服务化方案 |
| R041 (SD-002) | 功能遗漏 | `internal/distribution/handler/router.go:29-34` | 佣金/冻结/追佣/等级四大核心服务实例化后立即`_ = x`丢弃，无handler调用 | 通过事件/定时任务接入 |
| R042 (SD-003) | 功能遗漏 | `internal/distribution/`、`internal/supplier/`无task目录 | 佣金解冻、等级复核、结算超时提醒等自动化环节完全没有定时任务注册 | 新增task包+Asynq调度 |
| R043 (SD-004) | 代码质量 | `internal/distribution/service/commission_service_test.go` | 测试从未调用真实CalculateCommission，自我实现公式验证自己 | 重写为真实调用生产函数的测试 |
| R044 (SD-005) | 代码质量 | `internal/supplier/`、`internal/distribution/`service/repository/handler层 | 测试覆盖率接近0%（含佣金计算、反作弊、结算审批核心逻辑） | 补充真实单测 |
| R045 (SD-006) | 安全漏洞 | `internal/distribution/handler/application_handler.go`; `internal/supplier/handler/application_handler.go` | 身份证号/银行卡号明文写入，加密函数从未调用（仅TODO注释） | 调用现有加密函数并做历史数据重加密 |
| R046 (SD-007) | 功能遗漏/业务规则 | `internal/distribution/handler/admin_rule_handler.go` | 佣金规则配置API为TODO桩代码，不持久化，三级优先级引擎不存在 | 参照supplier域FindApplicableRate实现并落库 |
| R047 (SD-008) | 业务规则 | `internal/supplier/service/settlement_service.go:122-141` | 结算付款分级审批（1万/5万门槛）完全没有代码校验，仅注释 | 实现金额分级+角色校验 |
| R048 (SD-009) | 业务规则 | `internal/supplier/service/settlement_service.go:144-161` | 审批步骤(Step3)可被完全跳过直接打款(Step4) | 增加approved状态或校验ApprovedBy非空 |
| R049 (SD-010) | 功能遗漏 | `internal/supplier/service/settlement_service.go:56-100` | 结算单生成不聚合任何真实订单/佣金/退款数据，金额永远为0 | 实现真实数据聚合 |
| R050 (SD-011) | 安全漏洞/并发 | `internal/distribution/handler/withdrawal_handler.go:82-133` | 分销商提现TOCTOU竞态+无DB非负约束，可重复提现/负余额 | 事务内悲观锁或条件更新+CHECK约束 |
| R051 (SD-012) | 功能遗漏 | `internal/supplier/handler/withdrawal_handler.go:30-68` | 供应商提现API100%桩代码，不查余额不落库 | 参照分销侧实现补全 |
| R052 (SD-013) | 功能遗漏 | `internal/supplier/handler/workspace_order_handler.go`; `workspace_product_handler.go` | 供应商工作台订单/产品管理API完全没有查询逻辑，supplier_id取出即丢弃 | 实现真实查询+所有权校验 |
| R053 (MTA-001) | 功能遗漏 | `internal/tenant/handler/*`; `internal/common/router/router.go` | 多租户管理模块（FR-241~251）全部handler从未接入路由，前端UI已建但100%不可达 | 接入路由 |
| R054 (MTA-002) | 功能遗漏 | `internal/marketing/handler/router.go`; `internal/common/router/router.go` | 优惠券/促销活动/Banner(新版)/专题页/推荐位除数据分析外全部不可达 | 调用RegisterMarketingRoutes |
| R055 (MTA-003) | 安全漏洞 | `internal/admin/model/banner.go`; `migrations/006_create_homepage.up.sql` | 生产实际运行的Banner系统(homepage_banner表)结构上无tenant_id，跨租户无隔离 | 下线旧表或补tenant_id+RLS，推进新版上线 |
| R056 (MTA-004) | 安全漏洞 | `internal/marketing/repository/coupon_repo.go:130-260` | CouponClaimRepository全部9个方法缺失tenant_id过滤 | 补充tenant_id参数与过滤 |
| R057 (MTA-005) | 安全漏洞/功能遗漏 | `internal/marketing/handler/coupon_usage_handler.go`; `coupon_distribution_handler.go` | ValidateCoupon/ListAvailableCoupons硬编码tenantID=0，真实租户永远查不到 | 从context提取真实tenant_id |
| R058 (MTA-006) | 安全漏洞 | `internal/marketing/handler/coupon_usage_handler.go` | OccupyCoupon/UseCoupon/ReturnCoupon等未校验claim.UserID==当前用户，构成IDOR，可窃取他人优惠券 | 增加owner校验 |
| R059 (MTA-010) | 安全漏洞 | `internal/tenant/service/tenant_init_service.go:119-133`; `cmd/server/main.go:68` | 租户级JWT密钥生成后直接丢弃，全平台共用同一全局JWT密钥，租户隔离在JWT层不存在 | 持久化密钥或明确改为平台级共享+claims校验设计 |
| R060 (MTA-012) | 安全漏洞/业务规则 | `internal/tenant/service/tenant_quota_service.go:76-102` | 配额校验非原子操作（先GET后INCR），并发下可超限；SyncFromDB会覆盖回退计数器 | 改用Lua脚本原子操作 |
| R061 (MTA-017) | 功能遗漏 | `internal/common/router/router.go`; `internal/marketing/event/sales_aggregator.go` | 转化漏斗/销售聚合的NATS事件订阅从未注册，funnelTracker创建后即弃用 | 注册真实事件订阅 |
| R062 (MTA-018) | 功能遗漏 | `internal/marketing/task/*` | 全平台不存在任何Asynq worker进程，日销售聚合/RFM计算/专题页定时发布全部不会执行 | 新增worker进程并注册调度 |
| R063 (MTA-019) | 功能遗漏 | `internal/marketing/service/report_export_service.go:64-94` | SubmitExport只打日志不真正Enqueue异步任务，导出永远停留pending | 补充真实Asynq入队+worker |
| R064 (MTA-020) | 功能遗漏 | `internal/marketing/service/report_export_service.go:188-211` | 四个报表生成函数只拼接文件路径字符串，不生成任何真实文件 | 接入Excel/PDF生成库 |
| R065 (MTA-023) | 安全漏洞 | `internal/marketing/domain/campaign_page.go`; `internal/marketing/handler/public_handler.go` | 专题活动页组件Props无HTML转义，匿名公开接口直接返回，构成存储型XSS风险 | 后端HTML转义/富文本净化 |

### 1.2 HIGH 级别（44 项）

| ID | 类型 | 位置 | 问题描述 | 修复建议 |
|----|------|------|----------|----------|
| R066 (UA-008) | 功能遗漏 | `internal/user/model/user.go`; `internal/user/**` | FR-005用户密码策略/找回流程在C端用户域完全未实现，PasswordHash字段悬空 | 明确产品决策或补充实现 |
| R067 (UA-009) | 业务规则 | `internal/user/service/realname.go:57-92` | 实名认证未调用任何外部三要素核验接口，本地格式校验通过即自动verified | 接入第三方实名认证或转人工审核 |
| R068 (UA-010) | 业务规则 | `internal/user/service/realname.go` | 每身份证限5账号规则未实现，且AES-GCM随机nonce使得等值匹配架构上不可行 | 增加确定性盲索引列 |
| R069 (UA-011) | 功能遗漏 | `internal/user/service/wechat.go:186-192` | 微信OAuth secret硬编码为空字符串，FR-002在当前实现下必然失败 | 补充真实AppSecret配置 |
| R070 (UA-012) | 代码质量 | `internal/user/**`（12个文件） | User域不存在任何_test.go文件 | 补充核心逻辑单测 |
| R071 (UA-013) | 代码质量 | `internal/admin/handler/**`; `admin_user_repo_test.go`; `rbac_test.go` | Admin handler零测试；已有测试为"伪测试"未验证真实往返逻辑 | 重写为真实DB交互测试 |
| R072 (PR-008) | 业务规则 | `internal/product/repository/product_repo.go:292-298` | applyProductSort价格排序用非相关子查询，实际未按价格排序 | 改用相关子查询/窗口函数 |
| R073 (PR-009) | 业务规则 | `internal/product/repository/search_fallback_repo.go:52-102` | fallback搜索排序引用不存在的字段，触发降级时会500错误 | 增加JOIN departure_date |
| R074 (PR-010) | 功能遗漏 | `internal/product/service/product.go:54,161-176` | departure_date筛选参数被静默丢弃，从未参与查询 | ProductFilter增加字段并接入查询 |
| R075 (PR-011) | 功能遗漏 | `internal/product/service/search_sync_service.go` | Meilisearch同步从未被任何CRUD事件触发，索引在生产环境永远为空 | 在产品创建/审核通过等节点异步入队同步 |
| R076 (PR-013) | 业务规则 | `internal/product/service/outbound.go:304-307`; `internal/order/handler/passport_handler.go:95-96` | 护照有效期校验硬编码6个月，未读取各国可配置的PassportValidityMonths | 读取Country配置替换硬编码 |
| R077 (PR-022) | 代码质量 | `internal/product/service/{product,review,inventory}.go` | 核心服务（尤其库存两阶段锁）无任何单元测试 | 补充并发/边界测试 |
| R078 (PR-023) | 代码质量 | `internal/product/repository/*.go` | repository层（含价格排序bug所在文件）无任何测试 | 补充测试 |
| R079 (PR-025) | 代码质量 | `internal/product/handler/*.go` | 除search相关外，handler层0测试覆盖 | 补充httptest端到端测试 |
| R080 (OP-018) | 业务规则/功能遗漏 | `internal/order/model/visa_order.go:53-61` | 签证状态机reviewing→rejected为终态，缺少补件重审路径 | 增加"需补充材料"中间状态 |
| R081 (OP-019) | 业务规则 | `internal/order/service/refund.go:390-396` | 退款驳回恢复状态硬编码为paid_full，丢失订单真实前序状态 | 记录并恢复原状态 |
| R082 (OP-020) | 代码质量/业务规则 | `internal/order/model/order.go:159-169` | CanTransitionTo状态机校验函数从未被实际调用，无统一防线 | UpdateStatus内强制调用校验 |
| R083 (OP-021) | 功能遗漏 | `internal/payment/service/reconciliation_service.go:69-93` | RunReconciliation六步骤全为注释，返回空的"completed"结果 | 实现真实对账下载/解析/比对 |
| R084 (OP-022) | 功能遗漏 | `internal/order/service/ocr_adapter.go:73-101` | 护照OCR识别在当前实现下100%失败（token获取直接返回错误） | 接入真实OCR供应商 |
| R085 (OP-023) | 功能遗漏 | `internal/payment/service/{deposit,balance,overdue}_service.go` | 定金/尾款/逾期服务只修改内存对象，从不落库 | 补充repository持久化调用 |
| R086 (CR-008) | 功能遗漏 | `internal/cruise/service/ship_ticket_service.go:226-230` | 船票批量上传PDF内容读入内存后即丢弃，从未写入对象存储 | 接入真实文件存储SDK |
| R087 (CR-009) | 功能遗漏 | `internal/cruise/model/check_in_reminder.go:34-35` | "已完成值船"跳过条件完全没有对应字段/写入逻辑，只实现了一半 | 补充标记字段+校验分支 |
| R088 (CR-010) | 代码质量 | `tests/unit/guest_validation_test.go`; `sailing_template_test.go`; `tests/integration/test_checkin_reminder_skip.go` | 多个"合规"目录下的测试本地重写生产逻辑或只验证常量字符串，未调用生产函数 | 重写为真实调用生产代码的测试 |
| R089 (CR-011) | 业务规则 | `internal/cruise/service/sailing_service.go:220-238` | 航次取消只释放库存，未通知用户/未触发批量退款 | 补充退款+通知流程（依赖CR-007修复） |
| R090 (CR-012) | 代码质量 | `tests/unit/`、`tests/integration/` | cabin_inventory并发逻辑、booking编排、check_in_reminder真实跳过逻辑均无测试 | 补充并发/集成测试 |
| R091 (SD-014) | 业务规则 | `internal/distribution/service/anti_fraud_service.go:131-149` | 设备关联检测统计口径错误（统计点击次数而非关联账号数） | 改为COUNT DISTINCT distributor_id |
| R092 (SD-015) | 功能遗漏 | `internal/distribution/service/anti_fraud_service.go:23-28` | 违规处罚阶梯（警告/扣佣/冻结/注销）仅常量占位，无任何实现 | 实现ApplyPunishment升级逻辑 |
| R093 (SD-016) | 功能遗漏 | `internal/distribution/service/anti_fraud_service.go:184-217` | 自购禁止/身份隔离/设备关联三项检查从未接入下单流程 | 在订单创建/佣金计算前调用RunAllChecks |
| R094 (SD-017) | 业务规则/数据模型 | `internal/distribution/service/grade_service.go` | GradeService硬编码tenantID=0，真实租户等级评定完全失效 | 显式传入真实tenantID |
| R095 (SD-018) | 业务规则 | `internal/distribution/service/grade_service.go:59-100` | HasViolations字段从未赋值，"无违规"晋级条件恒为true | 查询真实违规记录赋值 |
| R096 (SD-019) | 功能遗漏 | `internal/distribution/service/commission_service.go:87-93` | 高级分销商T+3加速结算未实现，冻结天数不区分等级 | getFreezeDays增加等级参数 |
| R097 (SD-020) | 功能遗漏 | 供应商/分销多处handler/service | 供应商二审、协议签署、合同签署、结算复核、提现审核的SLA超时告警机制全部缺失 | 增加deadline字段+定时扫描任务 |
| R098 (SD-021) | 业务规则 | `internal/distribution/service/recovery_service.go:88-146` | 多次部分退款场景下佣金追回逻辑有缺陷，第二次退款差额永不追回 | 基于累计已退款金额计算增量追回 |
| R099 (SD-022) | 业务规则/数据模型 | `internal/distribution/domain/distributor.go`; `audit_handler.go:81-90` | 分销商缺少FR-139"待激活"独立状态，与"待审核"共用pending值 | 新增pending_activation状态 |
| R100 (SD-023) | 代码质量/架构 | `cmd/distribution-service/main.go` | 独立微服务是与真实实现完全脱节的重复桩代码 | 废弃或改为真实import |
| R101 (MTA-007) | 安全漏洞/业务规则 | `internal/marketing/handler/coupon_distribution_handler.go:91-101` | 优惠券设备限领为"先查后判断"无原子性保护，可被并发绕过 | 引入Redis原子计数或唯一约束 |
| R102 (MTA-011) | 功能遗漏 | `internal/tenant/service/tenant_init_service.go:60-106` | 租户初始化5分钟SLA无真正超时熔断，失败后卡在initializing无重试，goroutine无recover | 加context超时+failed状态+重试+recover |
| R103 (MTA-013) | 功能遗漏 | `internal/tenant/service/tenant_payment_config_service.go:200-214` | API密钥掩码展示是对密文而非明文做掩码，管理员无法核实真实密钥 | 先解密再掩码 |
| R104 (MTA-014) | 功能遗漏 | `internal/tenant/service/tenant_brand_service.go:61-95` | BannerConfig等四个品牌定制字段被API接收后完全丢弃不落库 | 补全字段赋值逻辑 |
| R105 (MTA-021) | 业务规则/功能遗漏 | `internal/marketing/service/finance_report_service.go` | 毛利/优惠成本/佣金/同比增长/供应商评分等财务指标大量硬编码为0 | 接入真实数据源计算 |
| R106 (MTA-022) | 代码质量/业务规则 | `internal/marketing/service/user_analytics_service.go:57-74` | 复购率计算Scan目标是匿名新建结构体，与外层变量无绑定，永远为0 | 定义具名结构体并正确Scan |
| R107 (MTA-024) | 功能遗漏/架构 | `internal/marketing/handler/router.go:107-112`; `public_handler.go` | 公开营销接口硬编码依赖context tenant_id但无中间件写入，永远拿到0 | 设计匿名请求租户解析中间件 |
| R108 (MTA-025) | 代码质量/功能遗漏 | `internal/shared/cache/tenant_cache.go` | 规范的租户缓存隔离工具类完全未被使用，各服务各自手写key拼接 | 统一改用或删除该工具类 |
| R109 (MTA-031) | 代码质量 | `internal/tenant/**`; `internal/marketing/**` | tenant域0测试；marketing域仅4个纯函数测试，核心IDOR/竞态/管道断裂问题均未被任何测试捕获 | 补充repository/handler/并发测试 |

### 1.3 MEDIUM 级别（42 项）

| ID | 类型 | 位置 | 问题描述 | 修复建议 |
|----|------|------|----------|----------|
| R110 (UA-014) | 数据模型 | `internal/user/service/user.go`; `user_repo.go:63` | UpdateLoginFailCount从未被调用，登录锁定实际由Redis单独实现，两套机制并存脱节 | 收敛为单一机制 |
| R111 (UA-015) | 数据模型 | `internal/user/repository/user_repo.go:95-98` | last_login复用updated_at字段，污染字段语义 | 新增独立列 |
| R112 (UA-016) | 业务规则 | `internal/user/service/traveller.go:89-100` | 常用出游人20人上限校验无事务/锁保护，并发可超限 | 加悲观锁或行级约束 |
| R113 (UA-017) | 代码质量 | `internal/admin/service/refund_review.go`; `order.go` | 多处GORM查询错误返回值被完全丢弃 | 显式判断err |
| R114 (UA-018) | 代码质量 | `internal/admin/handler/{product,order,rbac}.go` | `_ = c.ShouldBindJSON(...)`等模式吞掉真实解析错误 | 显式区分空body与格式错误 |
| R115 (UA-019) | 功能遗漏 | `internal/admin/model/admin.go:127-144`; 全admin域 | AuditLog模型定义完整但审核/审批/权限变更代码从未显式创建审计记录 | 关键写操作显式插入结构化审计记录 |
| R116 (PR-012) | 功能遗漏 | `internal/product/service/search_sync_service.go:213-256` | SyncSuggestions为空实现，搜索建议索引从未填充 | 实现建议数据聚合+定时任务 |
| R117 (PR-014) | 数据模型 | `internal/product/model/product.go`; `migrations/002_create_products.up.sql:146` | 评价只有整体rating，无各维度评分字段，与FR-012"各维度评分"要求不符 | 增加维度评分列或降级验收标准 |
| R118 (PR-015) | 功能遗漏 | `internal/product/repository/visa_template_repo.go:20-46` | 按职业个性化材料清单方法已实现但产品域内零调用 | 确认order域签证流程是否复用，否则删除 |
| R119 (PR-016) | 功能遗漏 | `internal/admin/service/price_calendar.go` | 批量调价五种模式缺"公式定价"，项目自身验收清单已记录 | 补充公式模式 |
| R120 (PR-017) | 功能遗漏 | `internal/admin/service/product.go` | 产品编号品类码用原始数字CategoryID而非业务编码字符串，与格式要求有出入 | 确认品类码定义并核实并发唯一性重试逻辑 |
| R121 (PR-018) | 性能 | `internal/product/repository/product_repo.go:131-137` | 价格区间子查询缺(status,adult_price)索引 | 增加部分索引 |
| R122 (PR-019) | 性能 | `internal/product/repository/product_repo.go:102,218` | origin_city筛选无索引 | 增加索引 |
| R123 (PR-024) | 代码质量 | `internal/product/repository/country_repo_test.go`; `search_fallback_repo_test.go` | 测试为"伪测试"，本地重写逻辑或只测struct字段存取，未覆盖真实repository方法 | 重写为真实调用 |
| R124 (OP-024) | 业务规则 | `internal/order/service/cancellation.go:44-108` | 产品未配置退改规则时静默按0%退款，未回退默认模板 | 显式回退GetDefaultCancellationRules |
| R125 (OP-025) | 代码质量 | `unionpay_refund_test.go`; `pricing_test.go`; `unionpay_test.go` | 多处测试断言不完整/只覆盖单一分支，掩盖桩实现 | 补充分支断言与正例用例 |
| R126 (OP-026) | 性能 | `internal/product/service/inventory.go:163-165` | 库存释放Redis IncrBy错误被忽略，可能计数漂移 | 记录日志+触发重新同步 |
| R127 (OP-027) | 性能/数据模型 | `migrations/003_create_orders.up.sql` | sub_order缺(supplier_id,created_at)复合索引 | 补充索引 |
| R128 (OP-028) | 性能/代码质量 | `internal/order/service/refund.go:234` | 退款执行用裸goroutine无持久化跟踪 | 改用Asynq等持久化任务队列 |
| R129 (OP-029) | 安全漏洞 | `internal/common/router/router.go:336-338` | 测试回调模拟端点仅靠Server.Mode配置门禁，无角色校验作为纵深防御 | 增加显式角色/密钥校验 |
| R130 (CR-013) | 业务规则 | `internal/cruise/service/cabin_price_service.go:43-46` | 舱房价格允许只配置部分序位，且两处算价逻辑对缺失序位行为不一致 | 增加完整性校验+统一兜底行为 |
| R131 (CR-014) | 业务规则 | `internal/cruise/service/check_in_reminder_service.go:74-82` | 已过期的提醒节点被压缩到now连续发送，而非跳过 | 标记skipped而非压缩 |
| R132 (CR-015) | 性能（并发） | `internal/cruise/service/check_in_reminder_service.go:126-145` | 提醒处理非原子check-then-act，未来接入并发worker后可能重复通知 | 增加原子认领锁 |
| R133 (CR-016) | 代码质量 | `internal/cruise/repository/cabin_inventory_repo.go:67-100` | Redis回滚错误被忽略，监控数据可能失真（不影响真实防超卖） | 记录日志+告警 |
| R134 (CR-017) | 性能 | `internal/cruise/service/cruise_search_service.go:196-217` | GetCalendar对每个sailing单独查询库存，N+1 | 改为IN查询批量聚合 |
| R135 (CR-018) | 安全漏洞（DoS） | `internal/cruise/service/ship_ticket_service.go:200-221` | ZIP批量上传先读入内存再判断大小，无预检查，存在资源耗尽风险 | 用UncompressedSize64预检查 |
| R136 (CR-019) | 功能遗漏 | `internal/cruise/service/ship_ticket_service.go:262-268` | 订单号解析失败的行被静默丢弃，不计入错误记录 | 生成失败记录供下载 |
| R137 (CR-020) | 代码质量 | `internal/cruise/service/ship_ticket_service.go:140-147` | 通知回调裸goroutine无recover，panic会崩溃整个进程 | 增加defer recover |
| R138 (CR-022) | 功能遗漏 | `internal/cruise/task/search_index_sync_task.go` | 搜索索引同步任务从未接入调度（当前搜索直查PG，影响存疑，建议确认设计意图） | 明确设计意图 |
| R139 (CR-024) | 业务规则 | `internal/cruise/service/cruise_booking_service.go:172-191` vs `cabin_price_service.go:212-219` | 两套按人计价逻辑对"缺配置"行为不一致（报错 vs 静默兜底） | 收敛为单一权威计价函数 |
| R140 (SD-024) | 代码质量 | `internal/distribution/domain/commission.go`; `internal/supplier/model/settlement.go` | 佣金/结算金额用float64，与order域int64分方案不一致 | 统一为整数分或decimal |
| R141 (SD-025) | 安全漏洞（防御纵深） | `internal/distribution/repository/distributor_repo.go`; `commission_repo.go` | 部分查询未加tenant_id过滤（有唯一索引兜底，风险较低但纵深不足） | 补充tenant_id参数 |
| R142 (SD-026) | 并发安全 | `internal/distribution/handler/promotion_handler.go:73-113` | 推广链接创建"先查后建"，虽有DB唯一索引兜底不产生脏数据，但冲突时返回500而非优雅处理 | 捕获唯一约束冲突并回退查询 |
| R143 (SD-027) | 代码质量 | `internal/distribution/service/recovery_service.go:105` vs `commission_service.go:135-137` | 佣金追回用截断取整，佣金计算用四舍五入，取整策略不一致 | 统一使用math.Round |
| R144 (MTA-008) | 数据模型/业务规则 | `internal/marketing/domain/coupon_claim.go:22`; `migrations/006_marketing_tables.sql:66` | GORM唯一索引tag与真实复合唯一索引不一致，且导致per_user_limit>1配置形同虚设 | 修正tag，或改造领取记录模型支持多次领取 |
| R145 (MTA-009) | 安全漏洞（防御纵深） | `internal/marketing/handler/coupon_analytics_handler.go:55-62` | 优惠券分析查询未加tenant_id（当前经前置校验不构成直接泄露） | 补充tenant_id条件 |
| R146 (MTA-015) | 数据模型/功能遗漏 | `internal/tenant/model/tenant.go:18`; `tenant_quota.go:60-75` | 域名配额支持多个但数据模型只有单一domain字段，无对应handler | 新增一对多域名表或调整配额定义 |
| R147 (MTA-016) | 代码质量/业务规则 | `internal/tenant/service/audit_log_service.go:24-58` | 审计日志写入与业务操作不在同一事务，失败静默丢弃 | 纳入同一事务+失败重试队列 |
| R148 (MTA-026) | 功能遗漏 | `internal/marketing/service/activity_engine.go`; `promotion_activity.go:165-170` | 促销活动只有折扣计算，缺少已售库存的实际扣减/预扣机制 | 参照Coupon模式增加原子扣减 |
| R149 (MTA-028) | 安全漏洞（设计）/代码质量 | `internal/marketing/service/banner_service.go:57-65`; `recommendation_service.go:59-67` | Update方法直接Save不重新校验tenant_id，依赖调用方自律 | 改为条件UPDATE带tenant_id |
| R150 (MTA-029) | 数据模型 | `internal/marketing/domain/recommendation.go:36` | TargetIDs声明jsonb但未实现Scan/Value接口，有序列化风险 | 显式声明serializer或实现接口 |
| R151 (MTA-030) | 数据模型 | `migrations/034_rls_policies.sql`对比031-033/035 | tenant_quota/tenant_brand/tenant_payment_config/tenant_audit_log四张治理表未配置RLS | 后续修复RLS方案时一并补充 |

### 1.4 LOW 级别（18 项）

| ID | 类型 | 位置 | 问题描述 | 修复建议 |
|----|------|------|----------|----------|
| R152 (UA-020) | 代码质量 | `internal/admin/service/order.go:409-415` | 本地重复实现maskPhone而非复用公共函数 | 复用response.MaskPhone |
| R153 (UA-021) | 性能 | `internal/admin/service/order.go` (ListOrders) | 子查询可优化为JOIN | 视性能瓶颈决定是否优化 |
| R154 (PR-020) | 性能 | `internal/product/repository/product_repo.go:98,115` | JSONB转文本ILIKE通配符查询无法用索引 | 引入pg_trgm+GIN索引 |
| R155 (PR-021) | 性能 | `internal/product/service/product.go` (GetProductDetail) | 评价汇总多余调用ListReviews造成一次无用查询 | 直接调用GetReviewSummary |
| R156 (PR-026) | 代码质量 | 产品域/cruise域/order域三处护照校验重复实现 | 收敛为共享函数 |
| R157 (PR-027) | 代码质量 | `internal/product/service/product.go`; `handler/homepage.go` | parseStringArray与parseStringArraySafe重复实现 | 提取公共工具函数 |
| R158 (PR-028) | 代码质量 | `internal/product/handler/homepage.go:9-14` | Product域直接依赖admin域repository，违反DDD跨域边界 | 改为显式接口调用 |
| R159 (PR-029) | 代码质量 | `internal/product/handler/homepage.go` | 数据库故障时静默返回硬编码兜底内容，无告警 | 增加fallback触发计数器告警 |
| R160 (PR-030) | 数据模型 | `migrations/002_create_products.up.sql:40` | product.supplier_id无外键约束 | 补充外键或应用层校验 |
| R161 (PR-031) | 数据模型 | 产品域新旧表 | TIMESTAMP与TIMESTAMPTZ混用 | 统一使用TIMESTAMPTZ |
| R162 (PR-032) | 数据模型 | `migrations/002_outbound_tables.sql:38` | ADD COLUMN IF NOT EXISTS对已存在列的DEFAULT声明是死语句 | 改用ALTER COLUMN SET DEFAULT或删除 |
| R163 (OP-030) | 代码质量 | `internal/order/service/payment_callback.go` vs `internal/payment/service/payment.go` | 支付成功处理存在两套并行实现，其一为死代码 | 删除未使用的重复实现 |
| R164 (CR-021) | 业务规则 | `internal/cruise/service/cruise_refund_rule_service.go:268-271` | 退改天数按小时截断计算，同一天不同时刻可能落入不同阶梯 | 截断到日历日再计算 |
| R165 (CR-023) | 业务规则 | `internal/cruise/service/guest_validation_service.go:47-54` | 紧急联系人校验仅比对姓名字符串，容错性弱 | 增加手机号交叉校验 |
| R166 (SD-028) | 业务规则 | `internal/distribution/service/anti_fraud_service.go:157-158` | IP频率限制"差一"偏差（>=10而非>10触发） | 改为count > limit |
| R167 (SD-029) | 代码质量 | `internal/supplier/handler/commission_handler.go:41-79` | 供应商佣金规则CreateRule缺ScopeID必填校验，与分销侧不一致 | 补充校验 |
| R168 (MTA-027) | 代码质量 | `internal/marketing/domain/coupon.go:59-67` | 优惠券金额用float64而非整数分 | 统一金额类型规范 |
| R169 (MTA-030) | 数据模型 | 见R151 | （同R151附属，按LOW单独归档的治理表RLS缺口完整性记录） | 见R151 |

---

## 二、按维度统计

| 维度 | 数量 | 占比 |
|------|------|------|
| 安全漏洞 | 31 | 18.3% |
| 功能遗漏 | 50 | 29.6% |
| 业务规则 | 26 | 15.4% |
| 性能 | 11 | 6.5% |
| 代码质量 | 34 | 20.1% |
| 数据模型 | 16 | 9.5% |
| **合计** | **169*** | 100% |

\* 部分发现横跨两个维度（如"安全漏洞/数据模型"），统计时按各子审查报告标注的主维度计入单一类别，个别加总可能有 ±1 的微小误差，不影响整体结论。

**按严重级别**：

| 严重级别 | 数量 | 占比 |
|---------|------|------|
| CRITICAL | 65 | 38.5% |
| HIGH | 44 | 26.0% |
| MEDIUM | 42 | 24.9% |
| LOW | 18 | 10.6% |
| **合计** | **169** | 100% |

**按业务域分布**：

| 业务域 | CRITICAL | HIGH | MEDIUM | LOW | 合计 |
|--------|:---:|:---:|:---:|:---:|:---:|
| 安全基础设施（本人直接审查） | 1 | 0 | 0 | 0 | 1 |
| User + Admin/RBAC | 7 | 6 | 6 | 2 | 21 |
| Product | 7 | 8 | 8 | 9 | 32 |
| Order + Payment + Visa | 17 | 6 | 6 | 1 | 30 |
| Cruise | 7 | 5 | 10 | 2 | 24 |
| Supplier + Distribution | 13 | 10 | 4 | 2 | 29 |
| Marketing + Tenant + Analytics | 13 | 9 | 8 | 2 | 32 |
| **合计** | **65** | **44** | **42** | **18** | **169** |

**关键观察**：Order/Payment（核心交易链路）与 Supplier/Distribution、Marketing/Tenant（尚在集成阶段的模块）的 CRITICAL 密度最高，且多个域都反复出现同一模式——**"写了完整业务逻辑代码，但从未接入生产路由/事件总线/定时任务调度"**（OP-015/016、CR-003/005/006、SD-001/002/003、MTA-001/002/017/018/019）。这说明当前代码库正处于"功能已实现但集成未完成"的阶段性状态，建议将"路由/事件/任务接线核查"作为后续每个 PR 合并前的强制检查项。

---

## 三、详细发现

### 3.1 CRITICAL 级别详细说明

#### R001 — 多租户 RLS 隔离机制在整个系统中完全不生效（本人直接审查发现）

- **严重级别**: CRITICAL
- **维度**: 安全漏洞
- **位置**: `configs/config.yaml`（database.user=postgres）; `migrations/017/018/019/020/021/022/034/040/041/042*.sql`（FORCE ROW LEVEL SECURITY）; `internal/common/router/router.go`（生产路由，从未 import `internal/shared/middleware`）; `internal/shared/middleware/{rls_hook.go, tenant_context.go, tenant_scope.go}`（正确方案但零调用点）
- **问题描述**:
  1. `configs/config.yaml` 中 `database.user: postgres`——PostgreSQL 默认超级用户，天生具有 `BYPASSRLS` 属性，会绕过包括 `FORCE ROW LEVEL SECURITY` 在内的一切行级安全策略。
  2. 多个迁移文件为 cruise/analytics/marketing 域的表启用了 `ENABLE ROW LEVEL SECURITY` + `FORCE ROW LEVEL SECURITY`，策略为 `USING (tenant_id = current_setting('app.current_tenant')::BIGINT)`（不带 `missing_ok` 参数）。
  3. 生产路由 `internal/common/router/router.go`（`cmd/server/main.go` 唯一入口）**全文没有任何一处执行 `SET app.current_tenant` 或 `SET LOCAL app.current_tenant`**，也没有 import 专为此设计的 `internal/shared/middleware` 包。
  4. `internal/shared/middleware/rls_hook.go` 定义的 `SetTenantOnConnection`/`SetTenantOnGormDB`/`WrapRLSConnection`——即正确的"获取专属连接→SET LOCAL→执行查询→RESET→归还连接池"方案——经全仓库 grep 确认**只在自身定义文件中出现，零外部调用**，是完全未被接入的死代码。
  5. 生产路由实际使用的 `internal/common/middleware/supplier_isolation.go` 的 `SupplierDataIsolation` 中间件通过 `gdb.Exec("SET app.current_supplier_id = ?", sid)` 在共享 `*gorm.DB` 连接池对象上执行 `SET`（非 `SET LOCAL`、非独占连接、非同一事务），存在三重风险：(a) 该 SET 命中的连接可能与后续业务查询实际使用的连接不是同一个；(b) Session 级 SET 在归还连接池前从未 RESET，可能造成会话变量残留跨请求泄露；(c) PostgreSQL 的 `SET` 语句原生不支持 bind 参数占位符，`SET x = ?` 在语法上高度可疑，需要在真实环境验证是否报错。
- **违反条款**: Constitution Principle III（Security-by-Design, NON-NEGOTIABLE）；spec 003 FR-242、FR-243；spec 003 SC-009（"跨租户数据查询测试100%被RLS策略拦截"）；spec 003 Edge Case "租户RLS会话泄露"
- **修复建议**:
  1. 生产环境数据库连接必须使用**非超级用户、非表所有者**的专用角色（或至少确认该角色不具备 `BYPASSRLS`）。
  2. 采用 `internal/shared/middleware` 中已经写好的连接管理方案：为每个请求获取独立 `*sql.Conn`，在同一连接的同一事务内先 `SET LOCAL app.current_tenant`，再执行该请求的全部业务查询，最后确保连接归还池前状态已重置（`SET LOCAL` 会在事务结束时自动失效，是更安全的选择）。
  3. 在此修复到位前，各业务域 repository 必须把应用层 `tenant_id` 过滤作为**强制的、不可选的**查询条件（而非依赖 RLS 兜底）——本报告后续大量发现（R009、R016、R056 等）已证明多个域的 repository 目前恰恰缺失这层防护。
  4. 建议增加集成测试：以真实（非超级用户）数据库角色运行 `tests/integration/test_rls_isolation.go`，验证跨租户查询确实被拦截，而不是像当前一样可能因使用超级用户连接而"假通过"。

#### R002（原 UA-001）— admin_user 表缺列，管理员创建/登录锁定/改密会在真实数据库报错

- **严重级别**: CRITICAL | **维度**: 数据模型
- **位置**: `migrations/005_create_admin.up.sql` 第4-17行 vs `internal/admin/model/admin.go` 第10-26行
- **问题描述**: `AdminUser` 模型定义了 `PasswordChangedAt`/`LoginFailCount`/`LockedUntil` 三个字段并在 `Create`/`ChangePassword`/`IncrementLoginFailCount`/`ResetLoginFailCount` 中被引用，但对全部迁移文件（001~042）穷举检索，`admin_user` 表从未包含这三列。生产路径没有任何 `AutoMigrate` 调用（唯一使用点在孤立死代码 `backend/internal/shared/testutil/helpers.go`）。真实 PostgreSQL 环境下，这些 INSERT/UPDATE 语句会直接报 "column does not exist" 错误。
- **违反条款**: Constitution Principle III；FR-005/FR-006
- **修复建议**: 补充迁移 `ALTER TABLE admin_user ADD COLUMN password_changed_at TIMESTAMP, ADD COLUMN login_fail_count INTEGER NOT NULL DEFAULT 0, ADD COLUMN locked_until TIMESTAMP;`；建议 CI 增加"GORM 模型字段 ⇔ 迁移列"一致性校验。

#### R003（原 UA-002）— 密码哈希编码不一致，导致正常密码永远校验失败

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/admin/service/rbac.go:340-349`（生成侧用 `hex.EncodeToString`）vs `internal/admin/handler/auth.go:218-260`（`splitArgon2Hash` 用 `base64.RawStdEncoding.DecodeString` 解析）
- **问题描述**: 由于十六进制字符集是 base64 字符集的子集，base64 解码不会报错但会得到完全错误的字节内容和长度（16字节salt被误解成24字节，32字节hash被误解成48字节）。结果是 `argon2.IDKey` 用错误的 salt 重新计算，与错误解码的存储哈希永远无法匹配——**任何通过正常渠道创建的管理员账号，用正确密码登录都会校验失败**。现有测试只检查 `"$argon2id$"` 前缀字符串，从未做过 hash→verify 往返验证。
- **违反条款**: Constitution 密码存储要求（Argon2id）；FR-005
- **修复建议**: 统一编码方案（推荐 `base64.RawStdEncoding.EncodeToString`），补充 hash→verify 往返单元测试。

#### R004（原 UA-003）— 密码校验函数对非标准哈希格式"fail open"

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/admin/handler/auth.go:221-230`
- **问题描述**:
```go
func verifyPassword(password, hash string) bool {
	if hash == "" { return false }
	parts := splitArgon2Hash(hash)
	if parts == nil {
		// Fallback for legacy non-argon2 hashes
		return hash != ""
	}
	...
}
```
只要 `password_hash` 字段非空且不是标准 6 段式 `$argon2id$...` 格式，函数直接返回验证成功，无论输入什么密码。这是典型的 OWASP A07:2021 身份鉴别失效（fail open）。
- **违反条款**: Constitution 密码安全要求（NON-NEGOTIABLE）
- **修复建议**: 删除该 fallback，非法格式一律 `return false`；如需兼容历史哈希应显式按算法分支校验。

#### R005（原 UA-004）— MFA 未注册时直接放行，注册/验证接口均为桩代码

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/common/middleware/mfa.go:44-48`; `internal/admin/handler/rbac.go:294-336`
- **问题描述**: `MFARequired` 中间件在 `totpSecret == ""` 时直接 `c.Next()` 放行。而唯一能让 `totp_secret` 从空变为非空的入口 `MFASetup`/`MFAVerify` 均为桩实现：`MFASetup` 从不调用 TOTP 服务生成密钥/二维码；`MFAVerify` 无条件返回 `{"verified": true}`，既不校验 TOTP 码也不持久化密钥。两者叠加意味着没有任何管理员账号能真正完成 MFA 注册，`mfaRequired` 对退款审批/角色权限变更等敏感操作永远走"未注册→放行"分支，FR-030 完全没有实际防护效果。
- **违反条款**: FR-030；Constitution Principle III（NON-NEGOTIABLE）
- **修复建议**: 实现真正的 `MFASetup`（生成密钥+QR Code URL，临时存储）和 `MFAVerify`（校验 TOTP 码通过后持久化）；评估未注册时是否应改为拒绝敏感操作而非放行。

#### R006（原 UA-005）— 退款审核接口缺失供应商数据隔离

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/admin/service/refund_review.go`（`ListRefundRequests`/`findRefundByID`）; `internal/common/router/router.go:399-404`
- **问题描述**: `adminRefund` 路由组只挂了 `RBACAny("refund:list","refund:manage")`，**没有挂 `SupplierDataIsolation`**（对比 `adminProd`/`adminOrder` 都正确挂载了）。对应地，`AdminRefundReviewService` 的查询完全没有 supplier_id 过滤。任何具备 refund 相关权限的供应商角色账号，可以查看并批准/拒绝其他供应商订单的退款申请。
- **违反条款**: FR-027；spec 001 line 211 验收场景
- **修复建议**: 补充 `adminRefund.Use(middleware.SupplierDataIsolation(r.DB))`；`AdminRefundReviewService` 增加 supplier_id 过滤参数。

#### R007（原 UA-006）— RBAC"字段权限"维度完全空白

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `migrations/005_create_admin.up.sql`（`permission_type` 只有 menu/button/api/data）; 全 admin/user 域代码
- **问题描述**: PRD 明确要求 RBAC 支持"功能权限（菜单/按钮/API）、数据权限（本人/本部门/全量）和字段权限（敏感字段查看/编辑）三个维度"，但 `permission_type` 枚举从未出现 "field" 类型，全仓库未发现任何按角色决定敏感字段可见/可编辑的授权代码——现有掩码逻辑是无条件应用于所有角色的一刀切展示脱敏，与"按权限决定是否脱敏"完全是两回事。
- **违反条款**: PRD 第233、2310行（等保三级要求）；FR-026
- **修复建议**: 增加 field 类型权限点及对应的读写校验逻辑；若短期不实现应在 spec 中明确降级说明，避免与等保合规声明冲突。

#### R008（原 UA-007）— 手机号明文存储

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `migrations/001_create_users.up.sql`; `migrations/005_create_admin.up.sql`; `internal/user/model/user.go`; `internal/admin/model/admin.go`
- **问题描述**: 宪法明确将手机号与身份证、护照、银行卡并列为必须 AES-256-GCM 加密存储的敏感字段，但 `user_account.phone`、`admin_user.phone`、`frequent_traveller.phone` 均为明文 VARCHAR，全域代码从未对 Phone 调用加密函数。
- **违反条款**: Constitution "敏感字段（身份证、护照、手机号、银行卡）必须 AES-256-GCM 加密存储"（NON-NEGOTIABLE）
- **修复建议**: 引入确定性盲索引（HMAC-SHA256）列做唯一索引/查询，phone 本身存 AES-GCM 密文用于展示解密脱敏。

#### R009（原 PR-001）— 产品域全部表/查询无 tenant_id 隔离

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/product/model/product.go`；`internal/product/repository/*.go` 全部文件
- **问题描述**: 产品域所有 repository 查询方法没有任何一处按 tenant_id 过滤；`product`/`category`/`destination`/`product_review` 表本身没有 tenant_id 列；`Country`、`VisaMaterialTemplate` 虽有 tenant_id 字段但对应查询未使用。这与 R001 叠加，构成从数据库到应用层的全链路多租户隔离缺失。
- **违反条款**: Constitution Principle III；FR-242/243；SC-009
- **修复建议**: 为 `Product`/`Category`/`Destination`/`ProductReview` 增加 tenant_id 列并回填；所有 repository 方法强制加入 tenant_id 过滤作为应用层兜底。

#### R010（原 PR-002）— Meilisearch 索引未按租户分片

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/product/service/search_sync_service.go:116,169`；`internal/shared/search/tenant_search.go`
- **问题描述**: 生产同步逻辑硬编码单一索引名 `"products"`，构造的文档也没有 tenant_id 字段；正确的按租户分片方案（`ProductIndexName(tenantID)` → `products_tenant_{tenant_id}`）已实现但零调用点。`tasks.md` T131 标记为已完成，但实际生产代码从未使用该实现，是虚假的任务完成标记。
- **违反条款**: Constitution Principle III；FR-242/243；tasks.md T131
- **修复建议**: `SearchSyncService` 改为使用 `TenantSearch` 的索引名/过滤方案；为已有共享索引执行数据清理重建。

#### R011（原 PR-003）— Meilisearch 过滤表达式注入

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/product/handler/search_handler.go:163-186`
- **问题描述**: `Continent`/`OriginCity`/`PriceRange` 等自由文本参数无枚举校验，直接用 `fmt.Sprintf` 拼接进 Meilisearch 过滤表达式的双引号字符串内，未转义。攻击者可注入形如 `x" OR 1=1 OR "` 的值破坏字符串边界，绕过末尾追加的 `status = "approved"` 限制，读取草稿/下架产品数据。
- **违反条款**: Constitution Principle III（禁止注入原则同样适用于查询DSL）
- **修复建议**: 改用 SDK 结构化过滤构造或对用户输入转义双引号；补充注入类单测。

#### R012（原 PR-004）— 30+ 迁移文件命名不符合 golang-migrate 规范，静默不执行

- **严重级别**: CRITICAL | **维度**: 数据模型
- **位置**: `migrations/002_outbound_tables.sql` 等30+文件；`.github/workflows/ci.yml`；`deploy/scripts/deploy.ps1`
- **问题描述**: `golang-migrate` 要求文件名严格匹配 `{version}_{title}.{up|down}.{ext}`，不带 `.up`/`.down` 后缀的文件会被静默忽略。绝大多数迁移文件（含出境游/签证/供应商/分销/邮轮/租户/营销等二三期全部内容）都不符合该命名规范。生产部署脚本只拷贝文件，未发现调用 `migrate` 工具的步骤。这是二/三期大量功能在真实环境中无法工作的根本原因之一。
- **违反条款**: FR-101~FR-107 等（依赖表结构未被创建）；Constitution Principle IV
- **修复建议**: 重命名全部迁移文件为规范格式并补充对应 `.down.sql`；CI 增加迁移后校验步骤；`deploy.ps1` 显式加入迁移执行步骤。

#### R013（原 PR-005）— 迁移引用不存在的列建索引，语句必然报错

- **严重级别**: CRITICAL | **维度**: 数据模型
- **位置**: `migrations/002_outbound_tables.sql:38-45`
- **问题描述**: 该文件从未给 `product` 表添加 `tenant_id` 列，但第45行 `CREATE INDEX ... ON product (tenant_id, product_type)` 引用了不存在的列，PostgreSQL 会直接报错，导致该迁移在此处失败回滚，阻塞后续所有迁移。
- **违反条款**: 数据模型一致性
- **修复建议**: 在该文件中补充 `tenant_id` 列后再建索引。

#### R014（原 PR-006）— RLS 迁移表名笔误，product 表从未启用 RLS

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `migrations/034_rls_policies.sql:78-83`
- **问题描述**: `information_schema.columns` 判断检查的是复数 `products`，而真实表名是单数 `product`，条件永远不匹配，该 `DO $$ ... END $$` 块永不执行。即便修复了 R001（会话变量问题），`product` 表本身仍未启用 RLS。
- **违反条款**: Constitution Principle III；SC-009
- **修复建议**: 修正表名并配合先补充 tenant_id 列；建议不使用容易笔误且失败无告警的反射式 EXECUTE，改为显式 `ALTER TABLE`。

#### R015（原 PR-007）— VisaMaterialTemplate 模型字段与迁移不一致

- **严重级别**: CRITICAL | **维度**: 数据模型
- **位置**: `internal/product/model/country.go:86`；`migrations/002_outbound_tables.sql:51-64`
- **问题描述**: Go 模型有 `CreatedAt` 字段，迁移表定义中不存在该列，相关 repository 方法在真实数据库上会因引用不存在的列而报错。
- **修复建议**: 迁移补充 `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`。

#### R016（原 OP-001）— 订单/支付域核心表完全没有 tenant_id 列

- **严重级别**: CRITICAL | **维度**: 安全漏洞/数据模型
- **位置**: `migrations/003_create_orders.up.sql`；`migrations/004_create_payments.up.sql`；`internal/order/repository/order_repo.go`；`internal/payment/repository/payment_repo.go`
- **问题描述**: `main_order`、`sub_order`、`order_status_log`、`order_traveller`、`payment_transaction`、`refund_record` 全部没有 tenant_id 列（对比同域较新的 `visa_order` 表已正确加入）。这不是"RLS会话变量未设置"层面的问题，而是更根本的问题：即使修复 RLS，订单/支付域也没有数据列可供隔离，任何租户都能通过 ID 遍历访问或篡改其他租户的交易数据。
- **违反条款**: Constitution Principle III（NON-NEGOTIABLE）；FR-242/243；SC-009
- **修复建议**: 为上述表补充 tenant_id 列+索引；repository 层强制加入过滤作为纵深防御。

#### R017（原 OP-002）— internal/order/handler 包编译失败

- **严重级别**: CRITICAL | **维度**: 代码质量
- **位置**: `internal/order/handler/outbound_booking_handler.go` 第25、33、109、147-152、168-169行
- **问题描述**: 引用了不存在的类型 `*repository.PassportRepository`；`model.PassportInfo`/`model.VisaOrder` 字段名不匹配（应为 `PassportNumber`/`MainOrderID`，且存在 `string` 赋值给 `time.Time` 类型的编译错误）；`orderservice.TravellerInput` 无 `Name` 字段（应为 `RealName`）。已用 `go build` 验证 model/repository 包本身正常，问题精确定位在该 handler 文件，但由于 Go 按包编译，整个 `internal/order/handler` 包（含已正确接入路由的 `OrderHandler`/`RefundHandler`）无法编译，`cmd/server/main.go` 无法构建。
- **违反条款**: Constitution 代码质量原则（可编译性是最低门槛）
- **修复建议**: 立即修复字段引用或临时移出构建；CI 加入 `go build ./...` 强制门禁。

#### R018（原 OP-003）— go.mod 缺失 OpenTelemetry 依赖，独立导致编译失败

- **严重级别**: CRITICAL | **维度**: 代码质量
- **位置**: `internal/common/middleware/tracing.go:18-25`；`go.mod`
- **问题描述**: 导入 8 个 `go.opentelemetry.io/otel` 相关包但 go.mod 未声明依赖。由于该文件几乎被全部业务域间接依赖，与 R017 相互独立，任一存在都会导致整个项目无法编译，说明当前代码库自身从未通过完整的 `go build ./...` 验证。
- **修复建议**: 补充 go.mod 依赖并执行 `go mod tidy`；CI 强制 `go build ./...`。

#### R019（原 OP-004）— 银联支付回调签名验证恒定放行

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/payment/gateway/unionpay.go:164-186`
- **问题描述**:
```go
func (g *UnionPayGateway) VerifyNotification(params map[string]string) bool {
    respCode, ok := params["respCode"]
    if !ok || respCode == "" { return false }
    if !g.IsConfigured() { return true }
    // Production: verify RSA-SHA256 signature ... (仅注释，未实现)
    return true
}
```
无论网关是否配置证书，只要请求体带非空 `respCode` 即通过验证，RSA-SHA256 签名校验完全没有落地代码。任何人构造 `respCode=00&orderId=<目标订单>` 即可伪造支付成功通知。
- **违反条款**: FR-161；Constitution 支付回调安全（NON-NEGOTIABLE）
- **修复建议**: 接入真实 RSA-SHA256 验签，验签失败必须拒绝且不更新任何状态。

#### R020（原 OP-005）— 微信支付回调签名验证未真正实现

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/payment/service/wechat.go:218-249`
- **问题描述**: 函数只检查四个标准请求头名是否非空，然后直接 `return true`，从未使用微信支付平台证书做 SHA256-RSA 验签。这四个头名都是公开标准头名，攻击者可任意构造非空值绕过。
- **违反条款**: FR-023；Constitution 支付回调安全（NON-NEGOTIABLE）
- **修复建议**: 使用 `wechatpay-go` SDK 的验签器实现真实验签。

#### R021（原 OP-006）— 支付宝/微信真实回调收到通知后从不更新状态

- **严重级别**: CRITICAL | **维度**: 功能遗漏/安全漏洞
- **位置**: `internal/payment/handler/payment.go:89-158`
- **问题描述**: `AlipayNotify`/`WechatNotify` 已在生产路由注册，验签通过后计算出 `success` 布尔值，但直接 `_ = success // placeholder` 丢弃，从未调用 `paymentService.HandleCallback`。真实支付渠道发出的成功回调不会更新任何支付/订单状态。唯一能触发状态更新的路径是客户端主动查询或仅测试模式下的模拟回调端点。
- **违反条款**: FR-024（支付回调幂等性处理，MUST）；FR-022/FR-023
- **修复建议**: 解析订单号后调用 `paymentService.HandleCallback`；补充端到端集成测试。

#### R022（原 OP-007）— 银联网关与回调 Handler 从未接入生产路由

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/common/router/router.go`
- **问题描述**: 全文 grep 未发现任何 `NewUnionPayGateway`/`NewUnionPayNotifyHandler` 调用。银联支付渠道（PC网关、WAP、云闪付）及配套退款在生产环境中 100% 不可用。
- **违反条款**: FR-161、FR-162、FR-167
- **修复建议**: 补充银联网关/回调 handler 的实例化与路由注册。

#### R023（原 OP-008）— 银联后台通知未校验交易金额

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/payment/handler/unionpay_notify.go:100-131`
- **问题描述**: 处理逻辑仅判断响应码成功后即标记订单已付款，全程未将通知中的交易金额与订单应付金额比对。结合 R019（签名恒为真），攻击者可用极小金额的合法交易伪造/重放回调，让系统把任意大额订单标记为已付款。
- **违反条款**: FR-162；Constitution 支付幂等/资金安全（NON-NEGOTIABLE）
- **修复建议**: 标记已支付前必须比对交易金额与本地记录，不一致则拒绝并告警。

#### R024（原 OP-009）— 部分退款 API 全为空壳桩代码

- **严重级别**: CRITICAL | **维度**: 功能遗漏/业务规则
- **位置**: `internal/payment/handler/partial_refund_handler.go`
- **问题描述**: 四个方法都不调用注入的 service，全部直接返回硬编码的"成功"JSON；且该 handler 从未在路由中被调用，是完全孤立的死代码。FR-166（部分退款金额校验）、FR-021/FR-178（分级审批）在这条路径上没有任何生产实现。
- **修复建议**: 删除死代码或补全真实实现并接入路由。

#### R025（原 OP-010）— 退款申请存在 TOCTOU 竞态且未扣减历史已退款

- **严重级别**: CRITICAL | **维度**: 业务规则/安全漏洞
- **位置**: `internal/order/service/refund.go:90-188`
- **问题描述**: `hasExistingRefund` 检查与创建退款记录之间无事务/行锁保护，`refund_record` 表没有 order_id 的唯一/部分唯一索引，并发退款请求可能都通过检查并各自成功插入。退款金额计算永远基于订单完整应付金额，从未减去历史已成功退款金额，可能导致累计退款超过实付金额。状态 CAS 更新失败时仅记录日志不返回错误，产生数据不一致。
- **违反条款**: FR-166；Constitution 支付/退款幂等与资金安全（NON-NEGOTIABLE）
- **修复建议**: 增加部分唯一索引或事务内行锁；退款金额计算改为 `min(应付-历史已退, 规则应退)`；错误应向上返回并回滚。

#### R026（原 OP-011）— 退款执行伪造网关调用结果（当前死代码但设计危险）

- **严重级别**: CRITICAL | **维度**: 安全漏洞/代码质量
- **位置**: `internal/order/service/refund.go:300-330`
- **问题描述**: `executeRefund` 从不调用任何真实支付渠道退款 API，无条件将退款标记为成功。已确认该方法当前未被任何 HTTP handler 调用（生产走的是 admin 层另一套实现），暂不直接造成资损，但一旦未来被误接线，将立即造成"标记已退款但用户实际未收到钱"的资金安全事故。
- **修复建议**: 删除这套未完成实现，或补齐真实网关调用；合入前不应保留"模拟成功"逻辑在可被生产调用的路径附近。

#### R027（原 OP-012）— 护照信息管理接口完全不落库

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/order/handler/passport_handler.go:71,157`
- **问题描述**: `CreatePassport` 校验完格式和有效期后从不写入数据库，却回包"创建成功"；`GetPassportList` 同样直接返回空数组。全代码库不存在 `PassportRepository` 的具体实现。
- **违反条款**: FR-120
- **修复建议**: 实现 `PassportRepository` 并接入真实持久化。

#### R028（原 OP-013）— 护照有效期拦截可在下单主链路被绕过

- **严重级别**: CRITICAL | **维度**: 业务规则
- **位置**: `internal/order/service/order.go`（`CreateOrder`）
- **问题描述**: 面向 `/api/v1/orders` 的真实生产可达下单入口完全没有护照有效期校验逻辑。唯一实现了拦截的 `OutboundBookingHandler` 本身编译不通过（R017）且从未注册路由。FR-121 明确要求"不满足则拦截预订流程"，当前没有任何服务端强制点。
- **修复建议**: 待 R017 修复后，把护照有效期校验前移进 `OrderService.CreateOrder`。

#### R029（原 OP-014）— 出行人年龄分类未与出生日期交叉校验，价格可被篡改

- **严重级别**: CRITICAL | **维度**: 安全漏洞/业务规则
- **位置**: `internal/order/service/pricing.go:106-186`；`internal/order/service/idcard.go:54,63`
- **问题描述**: `ValidateTravellers` 的 `departureDate` 参数在函数体内从未被使用，只统计前端传入的 `is_child`/`is_infant` 布尔值数量是否吻合，从未调用 `IsChildByBirthDate`/`IsInfantByBirthDate` 做交叉验证。任何用户可以把成人出行人标记为儿童/婴儿从而按更低价格计价。
- **违反条款**: Constitution 金额计算准确性；PRD §4.2.5
- **修复建议**: 在校验函数内对每个标记为儿童/婴儿的出行人做出生日期交叉校验，不一致则拒单。

#### R030（原 OP-015）— 签证服务模块整体未接入生产路由

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/common/router/router.go`
- **问题描述**: `visa_material_handler.go`、`visa_progress_handler.go`、`passport_handler.go`、`outbound_booking_handler.go` 对应的 Handler 构造函数没有一个在路由中被调用。F-V-001~015 全部15个签证功能点在部署的服务端上都没有注册路由（访问会404），前端/契约文档与后端实现完全脱节。
- **违反条款**: FR-105~FR-124
- **修复建议**: 补充这些 Handler 的实例化与路由组注册，并跑一遍 OpenAPI 契约测试。

#### R031（原 OP-016）— 定金尾款/主动查询/自动对账服务整体未接入路由且不落库

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/common/router/router.go`；`deposit_service.go`/`balance_service.go`/`overdue_service.go`/`proactive_query_service.go`/`reconciliation_service.go`
- **问题描述**: 五个服务类只在各自定义文件和单测中出现，路由/主入口均未实例化。且相关 `On*Success`/`ProcessOverdue` 方法只修改传入内存对象字段，从未调用 repository 持久化，即使接入路由也无法真正写库。
- **违反条款**: FR-163、FR-164、FR-165、FR-168、FR-177
- **修复建议**: 补充路由/定时任务装配；补充落库调用。

#### R032（原 OP-017）— 定金/优惠金额列类型与"分"单位约定冲突，存在100倍金额错误风险

- **严重级别**: CRITICAL | **维度**: 数据模型/业务规则
- **位置**: `migrations/007_payment_extension.sql:16-31`
- **问题描述**: 新增列用 `DECIMAL(12,2)`，而 `main_order.total_amount`/`payable_amount` 是 `INTEGER`（"分"，与 Go `int64` cents 约定一致）；Go 模型的 `DepositAmount`/`BalanceAmount`/`CouponDiscount` 按"分"处理。GORM 把整数"分"值写入 `DECIMAL(12,2)` 列时会原样存为小数形式，造成读写往返产生 100 倍的金额偏差。
- **违反条款**: Constitution 金额计算精确性（NON-NEGOTIABLE）
- **修复建议**: 统一为 `INTEGER`/`BIGINT`（分）类型；上线前用真实 DB 写入读出往返测试验证。

#### R033（原 CR-001）— cruise/handler/router.go 参数不匹配导致编译失败

- **严重级别**: CRITICAL | **维度**: 代码质量
- **位置**: `internal/cruise/handler/router.go:47-51`
- **问题描述**: 至少5处服务构造函数调用的参数个数与真实定义不符（如 `NewCheckInDocumentService` 实际需要3参数，调用处只传2个）。由于该文件与其他 cruise handler 同属一个 package，且被生产路由 import，整条依赖链（含 `cmd/server`）都会编译失败。
- **修复建议**: 修正5处调用参数；评估该文件是否为死代码（真实路由由 `internal/common/router/router.go` 独立正确装配）应予以删除。

#### R034（原 CR-002）— RLS 迁移重复 CREATE POLICY 导致整个事务回滚

- **严重级别**: CRITICAL | **维度**: 数据模型/安全漏洞
- **位置**: `migrations/034_rls_policies.sql` vs `017/018/019/020`
- **问题描述**: 034 对已经在 017-020 中创建过 `tenant_isolation` 策略的4张表重复执行 `CREATE POLICY`，PostgreSQL 不支持 `IF NOT EXISTS`，会报错。若 CI 用单事务执行迁移，该错误会导致 034 中此前对其余11张表执行的 RLS 启用语句全部一并回滚，且 `schema_migrations` 被标记为 dirty，阻塞后续所有迁移。这很可能是"RLS从未真正生效"的根本原因之一。
- **违反条款**: Constitution Principle III；FR-242/243；SC-009
- **修复建议**: 改为 `DROP POLICY IF EXISTS` 再 `CREATE POLICY`，或删除重复语句；核实生产库 `schema_migrations` 当前状态是否已 dirty。

#### R035（原 CR-003）— 库存30分钟自动释放任务从未启动

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/cruise/task/inventory_release_task.go`
- **问题描述**: `InventoryReleaseTask` 从未被实例化或启动，也不存在任何 Asynq Server 实例注册该任务。一旦预扣库存，若买家未在30分钟内支付，`reserved_count` 永久不会被释放，库存持续净损耗直至耗尽。
- **违反条款**: spec 003 Edge Case；PRD §6.1.10
- **修复建议**: 真正启动该任务循环或接入 Asynq Server 并注册。

#### R036（原 CR-004）— 舱房号分配到订单的功能完全不存在

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/cruise/service/cabin_room_service.go`；路由 cabin-rooms 组
- **问题描述**: `CabinRoom.OrderID` 字段"分配的订单ID"从未被任何生产代码写入，没有对应的 service 方法和路由端点。这直接导致值船提醒的第一个触发节点（舱房号分配后即时提醒）永远不会发生。
- **违反条款**: PRD §6.2.7 F-C-O01/F-C-O02；FR-215
- **修复建议**: 新增 `AssignToOrder` 方法+handler+路由，分配成功后发布事件。

#### R037（原 CR-005）— 舱房分配事件处理器从未注册订阅，且 subject 常量不一致

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/cruise/event/cabin_assigned_handler.go`
- **问题描述**: `CabinAssignedHandler` 从未被注册为 NATS 订阅者。同时 `internal/shared/event/events.go` 与 `internal/shared/nats/subjects.go` 对 `SubjectCabinAssigned` 定义了不同的字符串值，即便未来补上订阅/发布代码，若两端引用不同包的常量也会因 subject 不一致而永远收不到消息。
- **违反条款**: FR-215
- **修复建议**: 显式发布事件并统一 subject 常量来源；注册订阅。

#### R038（原 CR-006）— 出发前30天/7天值船提醒任务从未启动

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/cruise/task/checkin_reminder_task.go`
- **问题描述**: 与 R035 情形相同，负责两个后续提醒节点的周期性批处理任务从未在任何进程中启动。
- **违反条款**: FR-215；SC-003
- **修复建议**: 接入真实调度并配置堆积监控告警。

#### R039（原 CR-007）— 邮轮下单接口真实预扣库存但从不创建订单记录

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/cruise/service/cruise_booking_service.go:124-163`
- **问题描述**: `CreateOrder` 完整校验年龄/护照/紧急联系人并真实预扣库存、真实算价，但从未创建任何订单持久化记录（`OrderID: 0 // Placeholder`）。`OrderIntegrationService`/`PaymentIntegrationService` 全仓库0调用。结果：每次调用该接口都会真实扣减一间舱房库存，但客户端收到的是假订单，且因 R035（释放任务未启动）该预留永不释放——这是邮轮下单闭环完全不可用的最直接证据。
- **违反条款**: FR-224~231；PRD §4.4.2、§6.1.3
- **修复建议**: 校验+预扣库存后调用真实订单创建与支付发起服务，失败路径需回滚库存预扣。

#### R040（原 SD-001）— 供应商与分销的全部 HTTP API 从未注册到运行中的服务器

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/distribution/handler/router.go`；`internal/supplier/handler/router.go`；`cmd/server/main.go`；`cmd/distribution-service/main.go`
- **问题描述**: `RegisterSupplierRoutes`/`RegisterDistributionRoutes` 两个函数全仓库只有自身定义，无调用点。`cmd/distribution-service/main.go` 是独立手写的假桩，不 import 真实实现。`cmd/supplier-service` 根本不存在。约35个 handler 文件在任何已知运行方式下都不可访问——整个供应商开放平台与二级分销体系（FR-125~160）当前完全不可用。
- **修复建议**: 在生产路由中显式注册这两套路由，或明确微服务化方案并让独立服务真正复用生产代码。

#### R041（原 SD-002）— 佣金/冻结/追佣/等级四大核心服务实例化后立即丢弃

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/distribution/handler/router.go:29-34`
- **问题描述**: `commissionService`/`freezeService`/`recoveryService`/`gradeService` 创建后被 `_ = x` 丢弃，没有任何 handler 调用它们。即便 R040 被修复，佣金计算、冻结解冻、退款追佣、等级评定这些核心业务逻辑仍连接不到任何 HTTP 入口。
- **违反条款**: FR-148、FR-149、FR-150、FR-141
- **修复建议**: 通过订单支付成功/退款事件触发佣金计算/追佣；新增定时任务挂载冻结解冻与等级复核。

#### R042（原 SD-003）— 分销/供应商域无任何 Asynq 定时任务

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/distribution/`、`internal/supplier/` 均无 task 子目录
- **问题描述**: 佣金到期解冻、分销商等级复核、供应商结算超时提醒、合同签署超时全部永远不会自动执行。
- **修复建议**: 新增 task 包并用 `asynq.NewScheduler` 注册周期任务。

#### R043（原 SD-004）— commission_service_test.go 是"假测试"

- **严重级别**: CRITICAL | **维度**: 代码质量
- **位置**: `internal/distribution/service/commission_service_test.go`
- **问题描述**: 该文件在正确的生产包路径下，本应是可信证据，但全文件没有一次 `NewCommissionService` 或 `CalculateCommission` 调用，而是在测试体内重新手写佣金计算公式并对自己的公式做断言。`CalculateCommission` 真实行覆盖率为0%。
- **违反条款**: Constitution Code Quality（≥70%覆盖率要求，此为无效覆盖）
- **修复建议**: 重写测试，真正构造 `CommissionService` 并调用其方法断言返回值。

#### R044（原 SD-005）— supplier/distribution 服务层测试覆盖率接近0%

- **严重级别**: CRITICAL | **维度**: 代码质量
- **位置**: `internal/supplier/{repository,service,handler}/*`；`internal/distribution/{service,repository,handler}/*`
- **问题描述**: 逐目录核实，repository/service/handler 三层几乎全部0测试（除 model 层部分正确的测试外）。核心资金风控逻辑（佣金计算50%上限、反作弊5类规则、结算分级审批）实际有效覆盖率为0%。
- **修复建议**: 优先为佣金计算、反作弊、结算审批补充真实调用生产代码的单测。

#### R045（原 SD-006）— 身份证号/银行卡号明文存储

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/distribution/handler/application_handler.go`；`internal/supplier/handler/application_handler.go`
- **问题描述**: 两处均有 `// TODO: Encrypt with AES-256-GCM` 注释，但从未真正调用加密函数，模型层同时写着"AES-256-GCM encrypted"的误导性注释。身份证号、银行卡号、企业法人身份证号均以明文落库。
- **违反条款**: Constitution Security-by-Design（NON-NEGOTIABLE）；FR-137
- **修复建议**: 调用 `internal/common/encrypt` 加密并对历史数据补充一次性重加密迁移。

#### R046（原 SD-007）— 佣金规则配置 API 完全是 TODO 桩代码

- **严重级别**: CRITICAL | **维度**: 功能遗漏/业务规则
- **位置**: `internal/distribution/handler/admin_rule_handler.go`
- **问题描述**: `ListCommissionRules`/`CreateCommissionRule` 从不查询/写入数据库，`CreateCommissionRule` 校验通过后直接原样回显请求内容。FR-147 要求的三级优先级匹配引擎在整个 distribution 树中不存在任何实现（`CommissionService.CalculateCommission` 的费率是由调用方直接传入的裸参数）。
- **违反条款**: FR-147
- **修复建议**: 参照 supplier 域已正确实现的 `FindApplicableRate` 范式重建三级优先级引擎并落库。

#### R047（原 SD-008）— 供应商结算付款分级审批完全没有代码校验

- **严重级别**: CRITICAL | **维度**: 业务规则
- **位置**: `internal/supplier/service/settlement_service.go:122-141`
- **问题描述**: 函数文档明确写出三档金额门槛（1万/5万），但函数体只有 `// TODO: check approval authority based on payable amount` 一行注释，approverID 角色从未与金额比对。任何有权限账号可对任意金额结算单"审批"。
- **违反条款**: FR-134；Constitution 资金结算精确性与风控
- **修复建议**: 根据金额决定所需角色并强制 RBAC 校验；>5万要求双人会签。

#### R048（原 SD-009）— 结算审批步骤可被完全跳过

- **严重级别**: CRITICAL | **维度**: 业务规则
- **位置**: `internal/supplier/service/settlement_service.go:144-161`
- **问题描述**: `ApprovePayment`（Step3）只更新字段不改变状态，`ExecutePayment`（Step4）判断条件仅为 `Status==confirmed`，从未检查 `ApprovedBy` 是否非空，可以完全跳过审批步骤直接打款。
- **违反条款**: FR-134
- **修复建议**: 增加独立 `approved` 状态或校验 `ApprovedBy != nil`。

#### R049（原 SD-010）— 结算单生成不聚合任何真实数据

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/supplier/service/settlement_service.go:56-100`
- **问题描述**: 结算单五步流程第一步只创建了一条金额全0的壳记录，未查询任何订单/佣金/退款数据。
- **修复建议**: 实现真实数据聚合与佣金计算调用。

#### R050（原 SD-011）— 分销商提现 TOCTOU 竞态 + 无数据库非负约束

- **严重级别**: CRITICAL | **维度**: 安全漏洞/并发
- **位置**: `internal/distribution/handler/withdrawal_handler.go:82-133`
- **问题描述**: 余额校验在事务外基于旧快照，扣减在事务内用原子表达式，但两步之间存在竞态窗口，并发提现请求可能都通过校验从而重复扣减，产生负余额、超额提现。数据库列也没有 CHECK 非负约束兜底。
- **违反条款**: Constitution 并发安全；FR-151
- **修复建议**: 校验放入事务内加悲观锁或用条件更新+RowsAffected校验；补充 CHECK 约束。

#### R051（原 SD-012）— 供应商提现 API 100% 桩代码

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/supplier/handler/withdrawal_handler.go:30-68`
- **问题描述**: 只做金额>0和供应商状态校验，之后直接返回"提交成功"却不查余额、不落库。
- **违反条款**: FR-136
- **修复建议**: 参照分销侧实现补齐。

#### R052（原 SD-013）— 供应商工作台订单/产品管理 API 完全没有查询逻辑

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/supplier/handler/workspace_order_handler.go`；`workspace_product_handler.go`
- **问题描述**: 所有方法取得 `supplierID` 后立即 `_ = supplierID` 丢弃，只返回硬编码空数组。四大工作台功能域中最核心的两个（产品、订单）完全没有接入数据库查询，也没有真正的所有权校验代码。**当前无法判定 supplier_id 是否可被伪造，因为压根没有使用它去查询任何数据**——这本身就是功能缺陷，需在补全查询时高度警惕不要从请求参数直接取 supplier_id。
- **违反条款**: FR-130、FR-131
- **修复建议**: 实现真实查询，务必使用服务端 `getSupplierID(c)`（来自JWT/中间件），而非请求参数；写操作增加显式所有权校验。

#### R053（原 MTA-001）— 多租户管理模块全部路由从未接入

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/tenant/handler/*`；`cmd/tenant-service/main.go`；`internal/common/router/router.go`
- **问题描述**: 全仓库 grep 租户相关 Handler 构造函数均无调用点。`cmd/tenant-service/main.go` 注释声称存在的 `RegisterTenantRoutes()` 函数根本不存在。前端 `admin-web` 已实现相应页面并请求对应 API，但后端 0 路由响应。FR-241~251 描述的多租户管理模块 100% 不可达。
- **违反条款**: FR-241~251；tasks.md T125/T126/T127（标记完成但产出物不可达）
- **修复建议**: 在生产路由中实例化并注册租户相关路由组。

#### R054（原 MTA-002）— 营销路由（除数据分析外）从未接入

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/marketing/handler/router.go`；`internal/common/router/router.go`
- **问题描述**: `RegisterMarketingRoutes` 从未被调用，生产路由只接入了数据分析部分。优惠券 CRUD/领取/核销、促销活动、Banner（新版）、专题页、推荐位、C端公开营销接口全部不可达。
- **违反条款**: FR-169~182；FR-252~255
- **修复建议**: 在路由中调用 `RegisterMarketingRoutes`。

#### R055（原 MTA-003）— 生产实际运行的 Banner 系统结构性无租户隔离

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/admin/model/banner.go`；`migrations/006_create_homepage.up.sql`
- **问题描述**: 与 R054 形成尖锐对比——真正被路由接入、可通过 HTTP 访问的 Banner 管理是遗留的 `internal/admin` 模块，其表 `homepage_banner` 完全没有 `tenant_id` 字段。任何拥有权限的租户管理员创建/编辑/删除的 Banner 会被所有租户的 C端用户看到，也能删除其他租户的配置。这不是查询漏了过滤，而是表设计本身不区分租户。
- **违反条款**: Constitution Principle III；FR-252
- **修复建议**: 下线该路由或补充 tenant_id+RLS；推进新版租户感知 Banner 系统上线并制定数据迁移方案。

#### R056（原 MTA-004）— CouponClaimRepository 全部方法缺失 tenant_id 过滤

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/marketing/repository/coupon_repo.go:130-260`
- **问题描述**: `CouponClaim` 模型含 TenantID 字段，但 `FindByID`、`FindByUserAndCoupon`、`OccupyClaim`、`UseClaim`、`ReturnClaim`、`VoidClaim`、`ListByUser` 等9个方法全部没有 tenant_id 过滤，与同文件的 `CouponRepository`/`PromotionActivityRepository`（均正确过滤）形成鲜明对比。
- **违反条款**: Constitution Principle III；FR-176
- **修复建议**: 为全部方法增加 tenant_id 参数并加入 WHERE 条件。

#### R057（原 MTA-005）— 优惠券核销硬编码 tenantID=0

- **严重级别**: CRITICAL | **维度**: 安全漏洞/功能遗漏
- **位置**: `internal/marketing/handler/coupon_usage_handler.go`；`coupon_distribution_handler.go:244`
- **问题描述**: `ValidateCoupon`/`ListAvailableCoupons` 显式硬编码 `tenantID=0` 并留 TODO，真实租户（tenant_id≠0）的优惠券在生产环境将100%查询失败。
- **违反条款**: FR-176
- **修复建议**: 从 context 提取真实 tenant_id。

#### R058（原 MTA-006）— 优惠券核销接口 IDOR，可窃取他人优惠券

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/marketing/handler/coupon_usage_handler.go`（ValidateCoupon/OccupyCoupon/UseCoupon/ReturnCoupon）
- **问题描述**: 这4个方法都以请求体中可枚举的 `ClaimID` 直接操作，从未校验该 claim 的 UserID 是否等于当前登录用户。结合 R056（无tenant_id过滤），任意登录用户（甚至跨租户）只需遍历 claimId，即可窃取他人可用优惠券、伪造他人优惠券已使用/已退还状态。
- **违反条款**: OWASP A01:2021 Broken Access Control；Constitution Principle III
- **修复建议**: 增加 `claim.UserID != currentUserID → 403` 及 `claim.TenantID != currentTenantID → 403` 校验。

#### R059（原 MTA-010）— 租户级 JWT 密钥"生成即丢弃"，全平台共用同一全局密钥

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/tenant/service/tenant_init_service.go:119-133`；`cmd/server/main.go:68`
- **问题描述**:
```go
func (s *TenantInitService) initJWTKeyPair(tenantID int64) error {
    _, _, err := middleware.GenerateKeyPairPEM()   // 生成结果直接丢弃！
    ...
    s.logger.Info("JWT key pair generated for tenant", ...)  // 误导性日志
    return nil
}
```
密钥生成后未落盘、未写入 Consul、未做任何持久化。同时 `cmd/server/main.go` 显示全平台仅有一个全局 `JWTManager`，供所有租户共用同一套 RS256 密钥签发/校验 Token。"租户级 JWT 密钥隔离"是纯粹的表演性代码。
- **违反条款**: PRD §9.2；FR-243；Constitution Principle III
- **修复建议**: 要么明确产品决策为平台级共享密钥+claims校验（去除误导性代码/日志），要么真正实现按租户持久化和动态加载密钥。

#### R060（原 MTA-012）— 租户配额校验非原子操作，存在并发超限

- **严重级别**: CRITICAL | **维度**: 安全漏洞/业务规则
- **位置**: `internal/tenant/service/tenant_quota_service.go:76-102`
- **问题描述**: `CheckQuota`+`IncrementQuota` 是"读取→判断→再写入"两次独立 Redis 往返，与注释声称的"原子性"矛盾，并发请求可能都通过检查导致超限。`SyncFromDB` 用非增量 `Set` 覆盖计数器，可能与并发中的 `IncrBy` 交错造成计数器回退丢失合法增量。
- **违反条款**: spec 003 Edge Case"租户配额并发超限"；FR-244
- **修复建议**: 用 Lua 脚本实现检查+扣减原子化；`SyncFromDB` 改为 `SETNX`。

#### R061（原 MTA-017）— 转化漏斗/销售聚合的事件订阅从未注册

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/common/router/router.go:718-719`；`internal/marketing/event/sales_aggregator.go`
- **问题描述**: `funnelTracker`/`salesAggregator` 创建后立即 `_ =` 丢弃，全仓库无任何 NATS 订阅注册代码将其绑定到订单/支付事件。`FunnelService.GetFunnel()` 读取的 Redis key 永远不会被写入，报表将永远返回全0数据。
- **违反条款**: FR-232~240
- **修复建议**: 在 NATS 客户端初始化处显式订阅相关事件主题并绑定处理器。

#### R062（原 MTA-018）— 全平台不存在任何 Asynq worker 进程

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/marketing/task/*`
- **问题描述**: 全仓库无 `asynq.NewServer`/`asynq.NewMux` 调用。日销售聚合、RFM 计算、专题页定时发布任务虽实现完整、SQL逻辑正确，但从未被调度执行。连锁后果：`analytics_daily_sales`/`user_rfm` 永不会被填充，已正确接入路由的销售看板/热销产品/RFM分析/财务报表/供应商绩效全部返回空/零值。
- **违反条款**: FR-232~240；spec 003 §12.3
- **修复建议**: 新增独立 worker 进程，注册任务处理器与 `asynq.NewScheduler` 定时调度。

#### R063（原 MTA-019）— 报表导出提交只打日志，从不真正入队

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/marketing/service/report_export_service.go:64-94`
- **问题描述**: `SubmitExport` 的构造函数根本没有 `asynqCli` 字段，注释声称"Enqueue Asynq task"，实际只记录日志。导出任务永久停留在 pending 状态。
- **违反条款**: FR-240
- **修复建议**: 补充 asynq 客户端字段并真正入队，配合 R062 的 worker 基础设施。

#### R064（原 MTA-020）— 报表生成函数只拼接文件路径字符串，不生成任何真实文件

- **严重级别**: CRITICAL | **维度**: 功能遗漏
- **位置**: `internal/marketing/service/report_export_service.go:188-211`
- **问题描述**: 四个报表生成函数（sales/finance/user/refund）均只拼接一个文件路径字符串返回，没有任何 Excel/PDF 库调用，也没有写盘操作。即使任务被消费，下载时文件路径下什么都没有。
- **违反条款**: FR-240
- **修复建议**: 引入 Excel/PDF 生成库并真实渲染写入对象存储；需同步补充敏感信息脱敏。

#### R065（原 MTA-023）— 专题活动页组件配置存储型 XSS 风险

- **严重级别**: CRITICAL | **维度**: 安全漏洞
- **位置**: `internal/marketing/domain/campaign_page.go:48-74`；`internal/marketing/handler/public_handler.go:94-131`
- **问题描述**: `ComponentConfig.Validate()` 只检查类型白名单和非空，`Props` 内部任意字符串没有任何 HTML/脚本内容校验或转义。无鉴权的公开接口 `GetPublicCampaignPage` 将其原样序列化返回给匿名互联网用户的浏览器渲染。若前端对 `Props` 采用非转义方式插入 DOM，恶意/被盗用的租户管理员可注入脚本，构成面向公众的存储型 XSS。
- **违反条款**: OWASP A03:2021；Constitution Principle III
- **修复建议**: 后端对 `Props` 中字符串做 HTML 转义或富文本白名单净化；前端不可信字段禁止 `v-html`/`innerHTML`；建议叠加 CSP。

---

### 3.2 HIGH 级别详细说明

#### R066（原 UA-008）— C端用户密码策略/找回流程未实现
**位置**: `internal/user/model/user.go`；`internal/user/**`。FR-005要求的密码策略/找回在用户域完全没有代码；`PasswordHash`字段悬空未使用（C端走手机号+验证码，不涉密码）。**修复建议**: 明确产品决策（是否需要）或补充实现，复用admin域`password_policy.go`逻辑。

#### R067（原 UA-009）— 实名认证未接入外部核验，本地格式校验即自动通过
**位置**: `internal/user/service/realname.go:57-92`。PRD要求"姓名+身份证号+人脸照片"三要素核验，实际只做身份证校验码格式校验后即标记`verified`，无人脸采集环节。**修复建议**: 生产模式接入第三方实名核验服务，或降级为`pending`走人工审核。

#### R068（原 UA-010）— 每身份证限5账号规则未实现
**位置**: `internal/user/service/realname.go`。无统计逻辑；且AES-GCM随机nonce使等值匹配架构上不可行。**修复建议**: 新增确定性盲索引列（HMAC-SHA256）支持统计与限制。

#### R069（原 UA-011）— 微信OAuth secret硬编码为空，FR-002必然失败
**位置**: `internal/user/service/wechat.go:186-192`。`url := fmt.Sprintf(...&secret=%s..., "")`。**修复建议**: 补充真实AppSecret配置项并正确传参；`http.Get`增加超时。

#### R070（原 UA-012）— User域无任何测试文件
**位置**: `internal/user/**`（12文件）。核心认证/加密/校验逻辑0覆盖。**修复建议**: 优先覆盖身份证校验码、20人上限、实名认证。

#### R071（原 UA-013）— Admin handler零测试，已有测试为伪测试
**位置**: `internal/admin/handler/**`；`admin_user_repo_test.go`；`rbac_test.go`。`TestAdminUserRepository_Create`从未调用`repo.Create()`；`TestHashPassword`只检查前缀字符串，未做hash→verify往返（这正是R003未被发现的直接原因）。**修复建议**: 重写为真实DB交互和往返验证测试。

#### R072（原 PR-008）— 产品列表价格排序功能实际失效
**位置**: `internal/product/repository/product_repo.go:292-298`。`applyProductSort`用非相关子查询，`ORDER BY <布尔表达式>`并未按价格排序，FR-011价格升降序对境内游和出境游列表均完全失效。**修复建议**: 改用相关子查询/窗口函数计算每产品最低价再排序。

#### R073（原 PR-009）— 降级搜索路径引用不存在字段，触发时500错误
**位置**: `internal/product/repository/search_fallback_repo.go:52-102`。Meilisearch不可用降级到DB查询时，若用户选择价格排序会因引用`departure_date`表独有列而报错，"容错路径"本身不可靠。**修复建议**: 增加LEFT JOIN departure_date。

#### R074（原 PR-010）— 出发日期筛选参数被静默丢弃
**位置**: `internal/product/service/product.go:54,161-176`。`ProductFilter`无对应字段，参数从未参与查询。**修复建议**: 补充字段并接入查询条件。

#### R075（原 PR-011）— Meilisearch同步从未被产品CRUD事件触发
**位置**: `internal/product/service/search_sync_service.go`。无Asynq任务注册、无路由/DI装配，生产索引永远为空，主搜索路径实质总返回空结果。**修复建议**: 在产品创建/审核通过/下架节点异步入队同步任务。

#### R076（原 PR-013）— 护照有效期校验硬编码6个月，未读取国家可配置项
**位置**: `internal/product/service/outbound.go:304-307`；`internal/order/handler/passport_handler.go:95-96`。`Country.PassportValidityMonths`字段定义但从未被任何业务逻辑读取，所有国家一律硬编码6个月。**修复建议**: 校验时按country_id查询实际配置值。

#### R077（原 PR-022）— 核心服务（含库存两阶段锁）无单元测试
**位置**: `internal/product/service/{product,review,inventory}.go`。`InventoryService`（超卖风险核心）0%覆盖，违反宪法明确列举的核心业务逻辑覆盖率要求。**修复建议**: 补充并发场景/降级场景/边界测试。

#### R078（原 PR-023）— repository层（含价格排序bug所在文件）无测试
**位置**: `internal/product/repository/*.go`。**修复建议**: 补充针对各筛选维度和排序方式的正确性测试。

#### R079（原 PR-025）— 除搜索外handler层0测试覆盖
**位置**: `internal/product/handler/{product,outbound_handler,pretrip_handler,homepage,destination}.go`。**修复建议**: 补充httptest端到端测试。

#### R080（原 OP-018）— 签证状态机缺少补件重审路径
**位置**: `internal/order/model/visa_order.go:53-61`。`reviewing→rejected`为终态，材料审核不通过与使领馆正式拒签被混为一谈，用户无法补件重审。**修复建议**: 增加"需补充材料"中间状态。

#### R081（原 OP-019）— 退款驳回恢复状态硬编码
**位置**: `internal/order/service/refund.go:390-396`。无论订单原状态是`paid_full`还是`pending_travel`，拒绝退款后一律恢复为`paid_full`，可能与真实业务阶段错位。**修复建议**: 记录并恢复原状态。

#### R082（原 OP-020）— 订单状态机校验函数从未被调用
**位置**: `internal/order/model/order.go:159-169`。所有状态变更调用点都直接传固定的from/to给数据库CAS更新，`CanTransitionTo`形同摆设，无统一防线。**修复建议**: 在`UpdateStatus`内部强制校验。

#### R083（原 OP-021）— 自动对账服务完全是注释桩代码
**位置**: `internal/payment/service/reconciliation_service.go:69-93`。六步骤全部只是注释，直接返回空的"completed"结果，FR-177要求的每日自动对账不存在。**修复建议**: 实现真实渠道对账单下载/解析/比对流程。

#### R084（原 OP-022）— 护照OCR识别100%失败
**位置**: `internal/order/service/ocr_adapter.go:73-101`。Token获取直接返回错误，无真实百度OAuth请求。降级到手动填写的路径存在，但主功能完全不可用。**修复建议**: 实现真实OCR供应商调用。

#### R085（原 OP-023）— 定金/尾款/逾期服务只改内存对象不落库
**位置**: `internal/payment/service/{deposit,balance,overdue}_service.go`。即便接入路由，调用方若不额外落库，状态变更也不会写入数据库。**修复建议**: 服务内部直接接收repository依赖并完成持久化。

#### R086（原 CR-008）— 船票批量上传文件从未真正写入对象存储
**位置**: `internal/cruise/service/ship_ticket_service.go:226-230`。ZIP+Excel解析正确，但PDF字节内容读入内存后即丢弃，`file_url`指向不存在的路径，用户下载会404。**修复建议**: 接入真实对象存储SDK。

#### R087（原 CR-009）— "已完成值船"跳过条件只实现一半
**位置**: `internal/cruise/model/check_in_reminder.go:34-35`。只检查已下载船票，没有任何字段/逻辑支持"已标记完成值船"，导致该场景下用户仍会持续收到提醒。**修复建议**: 补充标记字段+运营端操作入口+校验分支。

#### R088（原 CR-010）— 多处"合规目录"测试实为自我模拟，未测生产代码
**位置**: `tests/unit/guest_validation_test.go`；`sailing_template_test.go`；`tests/integration/test_checkin_reminder_skip.go`。本地重新实现函数并测试自己，或只验证常量字符串，真正的生产函数从未被调用。**修复建议**: 重写为直接import生产包的黑盒测试。

#### R089（原 CR-011）— 航次取消未通知用户/未触发批量退款
**位置**: `internal/cruise/service/sailing_service.go:220-238`。取消流程仅释放库存计数，没有查询关联订单、没有触发退款、没有发送通知。**修复建议**: 依赖R039修复真实订单后，补充批量退款+通知流程。

#### R090（原 CR-012）— 关键子系统测试覆盖缺口
**位置**: `tests/unit/`、`tests/integration/`。cabin_inventory并发/booking编排/check_in_reminder真实跳过逻辑等复杂集成点均无测试。**修复建议**: 优先补充库存并发（-race）与订单创建失败分支测试。

#### R091（原 SD-014）— 设备关联反作弊检测口径错误
**位置**: `internal/distribution/service/anti_fraud_service.go:131-149`。统计的是"同一设备对同一分销商"的点击次数，而非"设备关联的不同分销商数"，无法识别多账号薅羊毛场景。**修复建议**: 改为`COUNT(DISTINCT distributor_id)`。

#### R092（原 SD-015）— 违规处罚阶梯机制仅常量占位
**位置**: `internal/distribution/service/anti_fraud_service.go:23-28`。警告/扣佣/冻结/注销四个常量从未被任何函数引用来实际执行处罚。**修复建议**: 实现`ApplyPunishment`升级逻辑并与账号状态联动。

#### R093（原 SD-016）— 反作弊检查从未接入下单流程
**位置**: `internal/distribution/service/anti_fraud_service.go:184-217`。`RunAllChecks`零外部调用，自购/身份隔离检查在下单时完全不会被拦截，只有点击环节的IP频率检测被接入。**修复建议**: 在佣金计算前调用完整检查并清除违规订单的推广关联。

#### R094（原 SD-017）— GradeService硬编码tenantID=0
**位置**: `internal/distribution/service/grade_service.go:66,114,142,172`。真实租户下的分销商因tenant_id≠0而永远查询不到，等级晋升/降级对所有真实租户失效。**修复建议**: 显式接收并传入真实tenantID。

#### R095（原 SD-018）— HasViolations字段从未赋值
**位置**: `internal/distribution/service/grade_service.go:59-100`。"无违规记录"晋级条件恒为true，形同虚设。**修复建议**: 查询真实违规记录后赋值。

#### R096（原 SD-019）— 高级分销商T+3加速结算未实现
**位置**: `internal/distribution/service/commission_service.go:87-93`。冻结天数计算不参考分销商等级。**修复建议**: 增加等级参数，高级分销商统一按3天计算。

#### R097（原 SD-020）— 全链路SLA超时告警机制缺失
**位置**: 供应商二审、协议签署15天、合同签署7/30天、结算7日核对、提现24小时——均无deadline字段和超时扫描代码，相关"实现"注释均指向死代码`backend/internal`。**修复建议**: 各状态表增加deadline字段+定时扫描任务。

#### R098（原 SD-021）— 多次部分退款佣金追回缺陷
**位置**: `internal/distribution/service/recovery_service.go:88-146`。同一订单第二次退款时对应commission行已是终态`recovered`被跳过，差额永不追回。**修复建议**: 基于累计已退款金额计算增量追回。

#### R099（原 SD-022）— 分销商缺少"待激活"独立状态
**位置**: `internal/distribution/domain/distributor.go`；`audit_handler.go:81-90`。审核通过后与新申请共用`pending`状态值，管理员无法区分队列，代码注释坦承了这一妥协。**修复建议**: 新增`pending_activation`状态。

#### R100（原 SD-023）— distribution-service微服务与真实实现完全脱节
**位置**: `cmd/distribution-service/main.go`。独立注册假路由，不import任何真实代码，是第三处围绕分销主题的独立假实现。**修复建议**: 废弃或改为真实复用。

#### R101（原 MTA-007）— 优惠券设备限领非原子操作
**位置**: `internal/marketing/handler/coupon_distribution_handler.go:91-101`。纯"先查后判断"，无唯一索引/Redis原子操作兜底，并发可绕过限领。**修复建议**: 引入Redis原子计数或数据库唯一约束。

#### R102（原 MTA-011）— 租户初始化5分钟SLA无真正超时机制
**位置**: `internal/tenant/service/tenant_init_service.go:60-106`。`context.Background()`无超时；失败后状态仍为`initializing`无重试；goroutine无recover。**修复建议**: 加超时+failed状态+重试+recover+真实告警。

#### R103（原 MTA-013）— API密钥掩码展示的是密文而非明文
**位置**: `internal/tenant/service/tenant_payment_config_service.go:200-214`。对加密后的密文做"前4后4"截取，与真实密钥毫无关联。**修复建议**: 先解密再掩码。

#### R104（原 MTA-014）— 品牌定制多个字段被API丢弃不落库
**位置**: `internal/tenant/service/tenant_brand_service.go:61-95`。BannerConfig/RecommendationConfig/FooterConfig/MiniprogramTheme四字段完全未被赋值。**修复建议**: 补全字段处理逻辑。

#### R105（原 MTA-021）— 财务报表多项指标硬编码为0
**位置**: `internal/marketing/service/finance_report_service.go`。毛利、优惠成本、佣金、同比增长、供应商评分/履约率均为占位0值，报表"看起来完整"实则伪造。**修复建议**: 接入真实数据源。

#### R106（原 MTA-022）— 用户复购率计算永远为0
**位置**: `internal/marketing/service/user_analytics_service.go:57-74`。`Scan`目标是匿名新建的空结构体，与外层变量无绑定，纯编码错误。**修复建议**: 定义具名结构体正确Scan。

#### R107（原 MTA-024）— 公开营销接口依赖不存在的租户上下文
**位置**: `internal/marketing/handler/router.go:107-112`；`public_handler.go`。匿名C端接口读取`tenant_id`永远拿到0，缺少域名/子域名解析租户身份的中间件。**修复建议**: 设计并接入匿名请求租户解析中间件。

#### R108（原 MTA-025）— 租户缓存隔离工具类完全未被使用
**位置**: `internal/shared/cache/tenant_cache.go`。各服务自行手写Redis key拼接（目前未观察到遗漏，但无统一约束）。**修复建议**: 统一改用或删除该工具类，建立代码评审规范。

#### R109（原 MTA-031）— tenant/marketing域测试覆盖严重不足
**位置**: `internal/tenant/**`（0测试）；`internal/marketing/**`（仅4个纯函数测试）。本报告发现的多个CRITICAL问题（R059密钥丢弃、R060配额竞态、R058 IDOR等）均未被任何测试捕获。**修复建议**: 补充repository/handler/并发场景测试。

---

### 3.3 MEDIUM 级别汇总说明

以下 42 项为 MEDIUM 级别发现，采用条目化简述（详细代码上下文见对应子审查来源）：

- **R110**（数据模型）`UpdateLoginFailCount`从未被调用，登录锁定实际由Redis独立实现，两套机制脱节，建议收敛为单一机制。
- **R111**（数据模型）`user_account`最后登录时间复用`updated_at`字段，污染字段语义，建议新增独立列。
- **R112**（业务规则）常用出游人20人上限校验无并发保护，建议加悲观锁。
- **R113**（代码质量）admin服务层多处GORM查询错误返回值被完全丢弃，建议显式判断。
- **R114**（代码质量）多个handler用`_ = c.ShouldBindJSON(...)`吞掉真实解析错误，建议显式区分空body与格式错误。
- **R115**（功能遗漏）AuditLog模型完整但审核/审批/权限变更代码从未显式创建结构化审计记录，仅靠通用HTTP中间件兜底，建议关键操作补充业务语义审计记录。
- **R116**（功能遗漏）`SyncSuggestions`为空实现，搜索建议索引从未填充，建议实现并接入定时任务。
- **R117**（数据模型）产品评价只有整体rating无各维度评分，与FR-012要求不符，建议增加维度评分列或降级验收标准。
- **R118**（功能遗漏）按职业个性化材料清单方法已实现但产品域零调用，建议确认order域是否复用，否则删除。
- **R119**（功能遗漏）批量调价缺"公式定价"模式（项目自身验收清单已记录），建议补充。
- **R120**（功能遗漏）产品编号品类码用原始数字而非业务编码字符串，与格式要求有出入，建议核实定义与并发唯一性重试逻辑。
- **R121**（性能）价格区间查询缺`(status,adult_price)`索引，建议增加部分索引。
- **R122**（性能）`origin_city`筛选无索引，建议增加。
- **R123**（代码质量）`country_repo_test.go`/`search_fallback_repo_test.go`为伪测试，未覆盖真实repository方法，建议重写。
- **R124**（业务规则）产品未配置退改规则时静默按0%退款，未回退默认模板，建议显式回退`GetDefaultCancellationRules`。
- **R125**（代码质量）多处测试断言不完整（如只测空字符串分支），掩盖桩实现，建议补充完整断言。
- **R126**（性能）库存释放Redis写入错误被忽略，可能计数漂移（不影响真实防超卖），建议记录日志+触发重新同步。
- **R127**（性能/数据模型）`sub_order`缺`(supplier_id,created_at)`复合索引，建议补充。
- **R128**（性能/代码质量）退款执行用裸goroutine无持久化跟踪，建议改用Asynq。
- **R129**（安全漏洞）测试回调模拟端点仅靠`Server.Mode`门禁，无角色校验作纵深防御，建议增加显式校验。
- **R130**（业务规则）舱房价格允许只配置部分序位且两处算价逻辑行为不一致，建议增加完整性校验并统一兜底行为。
- **R131**（业务规则）已过期的提醒节点被压缩到now连续发送而非跳过，建议标记skipped。
- **R132**（性能/并发）提醒处理非原子check-then-act，未来并发worker下可能重复通知，建议增加原子认领锁。
- **R133**（代码质量）Redis回滚错误被忽略导致监控数据失真（不影响真实防超卖），建议记录日志。
- **R134**（性能）`GetCalendar`对每个sailing单独查询库存产生N+1，建议改为批量IN查询。
- **R135**（安全漏洞/DoS）ZIP批量上传先读入内存再判断大小，存在资源耗尽风险，建议用`UncompressedSize64`预检查。
- **R136**（功能遗漏）订单号解析失败的行被静默丢弃不计入错误记录，建议生成失败记录供下载。
- **R137**（代码质量）通知回调裸goroutine无recover，panic会致进程崩溃，建议增加defer recover。
- **R138**（功能遗漏）搜索索引同步任务从未接入调度（当前搜索直查PG，影响存疑），建议明确设计意图。
- **R139**（业务规则）两套按人计价逻辑对"缺配置"行为不一致（报错vs静默兜底），建议收敛为单一权威函数。
- **R140**（代码质量）佣金/结算金额用float64，与order域int64分方案不一致，建议统一。
- **R141**（安全漏洞/防御纵深）distribution域部分查询未加tenant_id过滤（有唯一索引兜底风险较低），建议补充。
- **R142**（并发安全）推广链接创建"先查后建"存在TOCTOU窗口（DB唯一索引兜底不产生脏数据），并发冲突时返回500而非优雅处理，建议捕获约束冲突并回退查询。
- **R143**（代码质量）佣金追回用截断取整、佣金计算用四舍五入，取整策略不一致，建议统一`math.Round`。
- **R144**（数据模型/业务规则）GORM唯一索引tag与真实复合唯一索引不一致，且导致`per_user_limit>1`配置形同虚设，建议修正tag或改造领取记录模型。
- **R145**（安全漏洞/防御纵深）优惠券分析查询未加tenant_id（当前经前置校验不构成直接泄露），建议补充。
- **R146**（数据模型/功能遗漏）域名配额支持多个但数据模型只有单一domain字段，建议新增一对多表或调整配额定义。
- **R147**（代码质量/业务规则）租户审计日志写入与业务操作不在同一事务，失败静默丢弃，建议纳入事务+重试队列。
- **R148**（功能遗漏）促销活动只有折扣计算，缺少已售库存的实际扣减/预扣机制，建议参照优惠券模式增加原子扣减。
- **R149**（安全漏洞设计/代码质量）Banner/推荐位`Update`方法直接`Save`不重新校验tenant_id，依赖调用方自律，建议改为条件UPDATE。
- **R150**（数据模型）`TargetIDs`声明jsonb但未实现Scan/Value接口，有序列化风险，建议显式声明serializer。
- **R151**（数据模型）`tenant_quota`/`tenant_brand`/`tenant_payment_config`/`tenant_audit_log`四张治理表未配置RLS，建议后续一并补充。

---

### 3.4 LOW 级别汇总说明

以下 18 项为 LOW 级别发现，采用条目化简述：

- **R152** admin服务层本地重复实现`maskPhone`而非复用公共函数，建议复用`response.MaskPhone`。
- **R153** 订单列表子查询可优化为JOIN，视性能瓶颈决定是否优化。
- **R154** JSONB转文本ILIKE查询无法用索引，建议引入`pg_trgm`+GIN索引。
- **R155** 产品详情获取评价汇总时多余调用产生一次无用查询，建议直接调用汇总方法。
- **R156** 护照有效期校验在产品/邮轮/订单三处重复实现，建议收敛为共享函数。
- **R157** 字符串数组解析函数在service和handler包各自重复实现，建议提取公共工具。
- **R158** Product域handler直接依赖Admin域repository，违反DDD跨域边界，建议改为显式接口调用。
- **R159** 首页数据库故障时静默返回硬编码兜底内容且无告警，建议增加触发计数器告警。
- **R160** `product.supplier_id`无外键约束，建议补充或应用层校验。
- **R161** 产品域新旧表TIMESTAMP与TIMESTAMPTZ混用，建议统一。
- **R162** 迁移中对已存在列的`ADD COLUMN IF NOT EXISTS ... DEFAULT`声明是死语句，建议改用`ALTER COLUMN SET DEFAULT`或删除。
- **R163** 支付成功处理存在两套并行实现其一为死代码，建议删除未使用实现。
- **R164** 邮轮退改天数按小时截断计算，同一天不同时刻可能落入不同阶梯，建议截断到日历日再计算。
- **R165** 紧急联系人校验仅比对姓名字符串容错性弱，建议增加手机号交叉校验。
- **R166** IP频率限制"差一"偏差（>=10而非>10触发），建议按规则原文调整或更新FR措辞。
- **R167** 供应商佣金规则`CreateRule`缺ScopeID必填校验，与分销侧不一致，建议补充。
- **R168** 优惠券金额用float64而非整数分，建议统一金额类型规范。
- **R169** 见R151，租户治理表RLS配置缺口的完整性记录（与R151同一问题的LOW侧记录）。

---

## 四、按业务域的功能可达性对照（重要架构性总结）

审查过程中反复出现"业务逻辑代码已实现，但从未接入生产路由/事件总线/定时任务调度"的模式。为便于项目负责人快速评估"当前系统实际能做什么"，汇总如下：

| 业务域 | 代码实现程度 | 生产可达性 | 关键阻断点 |
|--------|:---:|:---:|------|
| 境内游用户/产品/预订/支付（MVP核心） | 较完整 | 部分可达 | 编译错误（R017/R018）需先修复；支付回调不生效（R021） |
| 出境游签证服务（F-V-001~015） | 完整 | **不可达** | 路由从未注册（R030） |
| 银联支付 | 完整 | **不可达** | 路由从未注册（R022），且签名验证是桩代码（R019/R023） |
| 定金+尾款/自动对账 | 完整 | **不可达** | 路由从未注册（R031） |
| 供应商开放平台（FR-125~136） | 完整 | **不可达** | 路由从未注册（R040），且核心流程（结算审批）本身也有严重缺陷（R047/R048/R049） |
| 二级分销体系（FR-137~160） | 较完整 | **不可达** | 路由从未注册（R040），核心服务未接线（R041），定时任务缺失（R042） |
| 邮轮产品管理（后台CRUD） | 完整 | 可达 | 编译错误（R033）需先修复 |
| 邮轮C端预订闭环 | 部分 | **功能性不可用** | 下单不创建真实订单（R039），库存永不释放（R035） |
| 值船提醒/船票分发 | 完整 | **不可达** | 定时任务/事件订阅从未启动（R035/R036/R037/R038） |
| 多租户管理（FR-241~251） | 完整 | **不可达** | 路由从未注册（R053） |
| 营销系统-优惠券/促销/Banner新版/专题页 | 完整 | **不可达** | 路由从未注册（R054） |
| 数据分析报表 | 部分 | **数据管道断裂** | 路由已接入，但事件订阅/定时任务/报表生成全部缺失（R061/R062/R063/R064），报表将持续返回空/零值 |

**核心建议**：在修复任何具体的业务规则/安全问题之前，建议先解决编译错误（R017、R018、R033）与路由/任务接线问题（R040、R053、R054、R062等），否则大量后续修复的价值无法在生产环境体现。建议将"新功能的路由注册、事件订阅、定时任务调度"纳入代码评审的强制检查清单（checklist），并在 CI 中增加针对 `gin.Engine.Routes()` 的路由快照测试，防止"写了代码但忘记接线"再次发生。

---

## 五、修复优先级路线图建议

### 阶段一（立即，阻断性）
1. 修复编译错误：R017（`outbound_booking_handler.go`）、R018（go.mod OpenTelemetry依赖）、R033（`cruise/handler/router.go`参数）。
2. 修复 R034（RLS迁移重复CREATE POLICY导致事务回滚），并核实生产/预发库 `schema_migrations` 是否已处于 dirty 状态。
3. 修复 R012（迁移文件命名不规范导致大面积迁移从未执行）及其连带的 R013、R015等。
4. 修复 R003（密码哈希编码不一致导致管理员无法登录）、R002（admin_user缺列）。

### 阶段二（上线前必须，安全与资金风控）
1. 落实 R001 多租户隔离方案（更换DB角色 + 正确的连接级SET LOCAL方案），并为 R009、R016等域补充tenant_id列与应用层过滤。
2. 修复支付安全链：R019、R020（签名验证桩代码）、R021（回调不生效）、R023（金额未校验）、R022（银联未接入）。
3. 修复 R058（优惠券IDOR）、R056/R057（优惠券tenant_id缺失）。
4. 修复 R005（MFA空壳）、R004（密码校验fail open）。
5. 修复 R045、R008（身份证/银行卡/手机号明文存储）。
6. 修复 R039、R035（邮轮下单不建真实订单+库存永不释放）——建议在此修复前评估是否应临时下线邮轮预订入口。

### 阶段三（上线前必须，功能完整性）
1. 接入路由：R030（签证）、R031（定金尾款/对账）、R040（供应商+分销）、R053（租户管理）、R054（营销）。
2. 补充定时任务/事件订阅基础设施：R042（供应商/分销）、R062（Asynq worker）、R061（NATS事件订阅）、R035/R038（邮轮提醒任务）。
3. 修复核心业务规则：R047/R048（结算审批分级）、R025（退款竞态）、R029（价格篡改）、R091/R092/R093（防薅羊毛规则未生效）。

### 阶段四（持续改进）
1. 补充测试：优先针对已发现"假测试"模式的模块（R043、R071、R088、R109）重写为真实调用生产代码的测试。
2. 清理重复实现：`internal/common` vs `internal/shared`（JWT/加密/MFA/中间件均有两套）、`backend/` 整个孤立目录树、`cmd/distribution-service` 假桩（R100）。
3. 数据模型收尾：R032（金额单位不一致）、R117/R144等。
4. 性能优化：R072/R073（价格排序）、R121/R122/R134（索引与N+1）。

---

## 六、审查方法论说明

本次审查采用"人工深度审查关键安全基础设施 + 6 个并行专项子审查覆盖全部业务域"的方式：

1. 本人直接逐行审查了 JWT（RS256签发/校验/黑名单）、RBAC中间件、MFA/TOTP、多租户RLS连接管理、AES-256-GCM加密、限流、审计日志、签名防重放、数据库连接池配置等安全基础设施代码，并通过全仓库 grep 交叉验证了各安全机制的实际调用链路（而非仅阅读定义），从而发现了 R001 这一贯穿全系统的架构级问题。
2. 派发 6 个独立子审查任务，分别覆盖 User+Admin/RBAC、Product、Order+Payment+Visa、Cruise、Supplier+Distribution、Marketing+Tenant+Analytics 六大业务域，每个子审查均要求：逐文件阅读全部生产代码与测试代码、对照 spec.md 的 FR 条款和 PRD 原文逐条验收、通过 grep 验证函数/服务/路由的真实调用链路（而非仅信任代码注释）、区分"生产可达但有缺陷"与"代码存在但未接入"两种不同性质的问题。
3. 所有发现均基于静态代码审查，未在真实数据库/运行环境中执行验证；部分"是否会在真实环境报错"的判断（如R016金额精度、R017编译错误）建议在修复前于测试环境实际复现确认。

---

*报告结束。共 169 项发现，详见上述章节。建议项目负责人按"四、按业务域的功能可达性对照"和"五、修复优先级路线图建议"两节确定具体排期。*
