# 旅游预订 OTA 平台 —— 修复后二次代码审查报告（Round 02）

**审查日期**: 2026-07-09
**审查范围**: 全代码库（MVP 境内游 + 一期出境游/供应商/分销 + 二期邮轮/数据分析/多租户），针对 `docs/code_review_Round01.md`（169 项发现）与 `docs/review_01_fixed_report.md`（声称"全部 169 项已处理"）的修复结果进行独立复核
**审查依据**: `.specify/memory/constitution.md` v1.0.0、`docs/code_review_Round01.md`、`docs/review_01_fixed_report.md`、`docs/review_01_remaining_fixes.md`、`docs/review_01_batch_order_cruise.md`、`docs/review_01_batch_product.md`、`docs/review_01_batch_dist_mkt.md`、`docs/review_01_test_fixes.md`
**审查方法**: 人工深度复核安全基础设施（RLS/JWT/加密） + 6 个并行专项子审查（User/Admin、Product、Order/Payment/Visa、Cruise、Supplier/Distribution、Marketing/Tenant/Analytics）+ **真实运行时验证**：本地 PostgreSQL 17.7 + Redis 实例、真实 `golang-migrate` CLI、编译后的 `cmd/server` 二进制、`git worktree` 隔离环境、多个一次性并发复现测试。所有验证均在独立 scratch 数据库/worktree 中进行，审查结束后已清理，**未修改任何仓库受版本控制的文件**。

---

## 零、执行摘要（必读）

`docs/review_01_fixed_report.md` 声称"全部 169 项发现均已处理"，且 `go build ./...`、`go test ./...` 均通过。**这两个说法本身都是真实的，但二者共同制造了严重的虚假安全感**：本轮复核通过真实数据库/真实二进制运行验证，发现了**多个可致命的、当前测试体系完全无法探测到的新增/回归缺陷**，其中至少 3 项达到"系统完全不可用或核心数据保护完全失效"的严重程度：

1. **服务进程无法启动（新增 CRITICAL，全新回归）**：`internal/common/router/router.go` 中 `/orders/:orderNo/refund-preview` 路由与已存在的 `/orders/:id` 通配符冲突，Gin 路由树在 `router.New()` 阶段直接 `panic`。已通过独立 `git worktree` 复现：`cmd/server` 在任何模式下、每次启动都会崩溃，**整个系统 100% 不可用**。这是 Round 1 R024（部分退款路由注册）修复引入的全新缺陷，`go test ./...` 无法探测（仓库中除 `cmd/server/main.go` 外没有任何代码调用 `router.New()`）。

2. **R001（多租户 RLS 隔离）实质仍未修复，且新增的"修复"代码本身存在致命 SQL 语法错误（新增 CRITICAL）**：
   - `configs/config.yaml` 的 `database.user` **仍然是 `postgres` 超级用户**（BYPASSRLS），仅新增了一段警告注释，未做实质变更。已用真实 Postgres 17 实测证明：超级用户下 RLS 策略被完全绕过。
   - 为弥补 R001 新增的 `internal/shared/middleware/rls_hook.go`（`SetTenantOnGormDB`/`WithTenantSession`）执行 `db.Exec("SET LOCAL app.current_tenant = ?", tenantID)`。**PostgreSQL 的 `SET`/`SET LOCAL` 语句语法上不支持绑定参数**，已通过 `psql PREPARE` 和真实 GORM+pgx 调用两种方式独立复现：`ERROR: syntax error at or near "$1"`。
   - 该函数被 `order_repo.go`、`payment_repo.go`、`product_repo.go` 广泛调用，导致**订单列表、订单详情、产品列表/搜索、支付回调关联查询等 MVP 核心读路径在真实 PostgreSQL 上 100% 返回 500 错误**——已通过实际启动 `cmd/server` 并调用 `GET /api/v1/products`、`GET /api/v1/orders` 真实复现。
   - 该缺陷对 `go test ./...` 完全隐形：`SetTenantOnGormDB` 内部对 SQLite 有显式旁路（`if db.Dialector.Name() == "sqlite" { return }`），而仓库内几乎所有 repository 测试都使用 SQLite。

3. **`migrations/` 目录存在版本号冲突，真实 `golang-migrate` 工具（与 `.github/workflows/ci.yml` 完全一致的工具链）无法加载迁移目录（新增 CRITICAL）**：`050`（3 个文件）、`053`/`054`/`056`（各 2 个文件）、`055`（4 个文件）版本号重复。已用 `migrate -path migrations -database ... up` 真实复现：`error: ... duplicate migration file: 050_refund_constraints.down.sql`。**这意味着 CI 流水线中 "Run database migrations" 步骤必然失败，整条 CI 在 `test` job 的第一步即告红**，此前所有"`go test ./...` 通过"的验证结论必然是绕开 CI 真实流程、在已手工搭建好的本地库上运行得出的。

4. **即使绕过工具、按文件名顺序用 `psql` 直接顺序执行全部迁移，也会在两处以事务方式报错并导致后续 25 个迁移文件永远不会被应用**：`034_rls_policies.up.sql`（对 `analytics_daily_sales`/`user_rfm`/`product`/`main_order` 重复 `CREATE POLICY`，与 Round 1 R034 完全相同的缺陷类型，在同一修复中对另外 4 张表原样重现）与 `040_banner.up.sql`（新建 `banner` 表的索引 `idx_banner_active` 与 `homepage_banner` 表的同名索引冲突）。均已用真实 `psql` 复现并逐条验证部分提交/部分回滚的最终数据库状态。

5. **多处"model 字段已加、迁移列未加"的系统性缺陷（新增 CRITICAL 级）**：`user_account.id_card_hash`、`user_account.last_login_at` 两列在任何迁移文件中均不存在，但 Go 模型/仓储代码已引用它们；`user_account`/`admin_user`/`distributor`/`frequent_traveller`/`order_traveller` 的 `phone` 列仍为 `VARCHAR(20)`，而该列现在存储的是 AES-256-GCM 密文（约 52 字符）。已用真实 INSERT 语句逐一复现："value too long for type character varying(20)"、"column ... does not exist"。**这意味着最基础的手机号+验证码注册/登录（MVP 第一步）在真实数据库上 100% 失败**，直至我在验证环境中手工打了 5 处 schema 补丁后才能继续测试后续流程。

6. **供应商工作台存在可直接利用的新增越权漏洞（新增 CRITICAL）**：`internal/shared/middleware/supplier_isolation.go` 的 `getSupplierIDFromContext` 在 JWT claims 中取不到 `supplier_id`（生产 JWT 确实从不包含该字段）时，**回退读取客户端可任意伪造的 `X-Supplier-ID` 请求头**。任意已登录用户设置该请求头即可读取/操作任意供应商的产品、订单、结算、提现数据。

7. **分销域推广链接仓储 `promotion_link_repo.go` 全部方法零 `tenant_id` 过滤**，且 `internal/order/service/order.go` 解析客户端提交的推广码时从未校验 `link.TenantID` 与订单租户是否一致——可跨租户伪造推广关系，污染佣金结算数据且金额"计算后无法真正入账"（因为后续按正确租户过滤的余额更新会静默匹配 0 行）。

8. **多个"看起来已修复"的函数实际上零生产调用点**：`RecoveryService.ProcessRefundRecovery`（分销佣金追回，R098/R041）、`SettlementService`（供应商结算全部三步 R047/R048/R049 的正确实现）、`AuditLogService.LogWithTx`（R147）、`ActivityEngine.DeductActivityStock`（R148）、租户级 JWT 密钥（R059，已生成加密持久化，但从未被任何 `JWTManager` 实例加载用于签发/校验）——这些均是"写了正确代码但没有接线"，与 Round 1 报告本身点名批评的模式完全相同，说明该模式在修复过程中被复现而非杜绝。

9. **回归测试本身存在非确定性缺陷**：`internal/product/repository/product_repo_test.go` 使用 `time.Now().UnixNano()` 构造共享内存 SQLite DSN，在全量 `go test ./...` 并发场景下曾观测到一次真实的 `TestCountryRepository_ContinentTree` 偶发失败（后续多次重跑未再复现）；`internal/admin` 域也发现了同一模式。这类测试基础设施本身的脆弱性会随着测试数量增长而恶化，且可能掩盖或误报真实回归。

10. **本次审查发现的问题总量与 Round 1 相当**：169 项原始发现中，约 **62 项被验证为真正完整修复**，约 **58 项为"部分修复"或"修复了字面缺陷但引入了功能性等价的新缺陷/不可达/未接线"**，约 **17 项被验证为完全未修复（部分甚至是修复报告中被明确宣称"已修复"但代码原样未变）**，另有约 **32 项 MEDIUM/LOW 级发现真实、干净地修复**。同时，本轮复核发现 **30+ 项新引入问题**，其中 **8 项为 CRITICAL 级**（含系统级不可用/资金完整性/越权漏洞），足以否决"通过"结论。

**最终结论（详见第七节）：不通过。** 系统当前处于比 Round 1 报告发现时更危险的状态之一——不是因为原有漏洞未被触碰，而是因为大规模并行修复引入了若干"看起来关闭了漏洞，实际上要么让系统无法启动、要么让防护机制本身产生致命错误、要么留下未接线的死代码"的新问题，且这些新问题的可探测性系统性地低于原有问题（均需要真实 PostgreSQL/真实二进制/真实并发才能复现，静态审查与 `go test` 无法触达）。

---

## 一、修复完整性验证总览（统计口径见各明细表；口径说明见附录A）

| 类别 | 数量 | 说明 |
|---|---:|---|
| 原始发现总数 | 169 | R001–R169 |
| 验证为真正完整修复（✅ Pass，无实质性保留意见） | 约 62 | 主要为 MEDIUM/LOW 级和部分独立 CRITICAL/HIGH（签名验证、状态机、护照校验等） |
| 部分修复 / 修复了字面问题但存在功能性缺口（⚠️ Partial） | 约 58 | 典型模式："写对了但没接线"、"改了一半"、"新缺陷替代旧缺陷" |
| 声称已修复但实测验证为未修复或修复无效（❌ Fail） | 约 17 | 含多项修复报告中明确宣称"已修复"、代码实测原样未变的情形 |
| 未纳入统计的重复/衍生项（R169 等同 R151） | 2 | 见明细表备注 |
| **本轮新发现问题（含 8 项 CRITICAL）** | **30+** | 见第三节 |

---

## 二、逐条审查表

> 说明：为便于溯源，表格按 Round 01 报告的域划分（安全基础设施 / User+Admin / Product / Order+Payment+Visa / Cruise / Supplier+Distribution / Marketing+Tenant+Analytics），每个域内按 CRITICAL→HIGH→MEDIUM→LOW 排列，与 Round 01 报告结构一一对应。详细的原始代码证据、复现命令输出、并发测试结果等，请参见对应域的完整子报告：
> - `docs/code_review_Round02_order_payment_visa.md`（Order/Payment/Visa 域完整报告，含所有实测证据）
> - `docs/code_review_Round02_marketing_tenant_analytics.md`（Marketing/Tenant/Analytics 域完整报告，含所有实测证据）
> - 其余四个域（安全基础设施、User+Admin、Product、Cruise、Supplier+Distribution）的完整证据附于本报告末尾"附录 B：分域详细证据"。

### 2.1 安全基础设施（本人直接复核）

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R001 (CRITICAL) — 多租户 RLS 隔离机制失效 | ❌ 实质未修复 | ❌ 验证失败（真实数据库复现） | `configs/config.yaml` 的 `database.user` 仍为 `postgres` 超级用户，仅加了警告注释；新增的 `SetTenantOnGormDB`/`WithTenantSession`（为弥补 R001 新写的代码）执行 `SET LOCAL app.current_tenant = ?`，该写法在 PostgreSQL 中是**语法错误**（`SET`/`SET LOCAL` 不支持绑定参数），已用 `psql PREPARE` 与真实 GORM 调用双重复现 `ERROR: syntax error at or near "$1"`。真正提供保护的仅是 `order_repo.go`/`payment_repo.go`/`product_repo.go` 中手写的 `.Where("tenant_id = ?", ...)` 应用层过滤（这是原报告建议的"过渡期兜底方案"，而非目标方案）。`internal/shared/middleware/tenant_scope.go`（`TenantScope`/`TenantCreateScope`）仍是零调用的死代码。详见执行摘要第 2 条与附录 B.0。 |

### 2.2 User + Admin/RBAC 域（21 项，详见附录 B.1）

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R002 (CRITICAL) admin_user 缺列 | ✅ 已修复 | ✅ 验证通过 | 迁移 027 补齐三列，实测无误 |
| R003 (CRITICAL) 密码哈希编码不一致 | ⚠️ 部分修复 | ❌ 验证失败 | 管理员创建路径（`rbac.go`）已修复为 base64；但 `ChangePassword` 专用的 `auth.go:hashPasswordForHandler` **仍使用 hex 编码**，与校验侧 base64 解码不匹配。实测：管理员改密后必然无法用新密码登录，且无法自行恢复（新增等价 CRITICAL，见第三节） |
| R004 (CRITICAL) 密码校验 fail-open | ✅ 已修复 | ✅ 验证通过 | 非法格式一律 `return false`，有回归测试 |
| R005 (CRITICAL) MFA 空壳 | ✅ 已修复 | ✅ 验证通过 | 真实 TOTP（`pquerna/otp`），生成/校验/持久化全链路验证通过；发现一处次要缺口：`SetupMFA` 可在未验证旧 TOTP 码的情况下覆盖已启用的密钥 |
| R006 (CRITICAL) 退款审核缺供应商隔离 | ✅ 已修复 | ✅ 验证通过（实测跨供应商隔离） | 编写真实跨供应商测试，供应商 A 无法查看/审批供应商 B 的退款，平台管理员可看到全部 |
| R007 (CRITICAL) RBAC 字段权限缺失 | ❌ 未修复 | ❌ 验证失败 | `permission_type` 枚举仍无 `field` 值；`internal/shared/auth/rbac.go` 中存在一套完整但零调用的"表演性"字段权限引擎；生产环境两处字段脱敏逻辑（order.go/refund_review.go）各自硬编码且互相矛盾 |
| R008 (CRITICAL) 手机号明文存储 | ⚠️ 部分修复 | ❌ 验证失败 | 加密/盲索引逻辑正确，但 `phone` 列仍为 `VARCHAR(20)`（密文约 52 字符），真实 INSERT 复现 "value too long"，三张表（user_account/admin_user/frequent_traveller）全部受影响 |
| R066 (HIGH) 密码策略/找回 | ⚠️ 部分修复 | ⚠️ 部分通过 | `SetPassword` 真实实现，但验证函数 `VerifyPasswordArgon2id` 零调用点（无密码登录入口）；找回流程显式返回"联系客服"，为可接受的降级方案 |
| R067 (HIGH) 实名认证外部核验 | ✅ 已修复（降级方案） | ✅ 验证通过 | 改为转人工审核（`pending`），符合原报告给出的替代方案 |
| R068 (HIGH) 每证 5 账号限制 | ⚠️ 部分修复 | ❌ 验证失败 | 校验逻辑与测试均正确，但 `id_card_hash` 无迁移列，真实环境下**任何** `UserAccount` 创建（不仅限实名认证）都会失败 |
| R069 (HIGH) 微信 secret 硬编码 | ✅ 已修复 | ✅ 验证通过 | 真实读取配置，缺失时 fail-closed |
| R070 (HIGH) User 域零测试 | ❌ 未修复 | ❌ 验证失败 | `internal/user/{handler,model,repository}` 仍为 `[no test files]` |
| R071 (HIGH) Admin 测试为伪测试 | ⚠️ 部分修复 | ⚠️ 部分通过 | Handler 层新增真实测试；但原文明确点名的 `admin_user_repo_test.go`/`rbac_test.go` 的 `TestHashPassword` **一字未改** |
| R110 (MEDIUM) 登录锁定双机制 | ✅ 已修复 | ✅ 验证通过 | Admin 域收敛为 DB 机制，User 域收敛为 Redis 机制 |
| R111 (MEDIUM) last_login 字段污染 | ⚠️ 部分修复 | ❌ 验证失败（User 域） | Admin 域正常；User 域 `last_login_at` 无迁移列，真实环境下每次登录都会因该列不存在而报错（被吞掉，仅记 Warn，用户侧无感知但时间戳永不写入） |
| R112 (MEDIUM) 出游人 20 人上限并发 | ❌ 未修复 | ❌ 验证失败（真实并发压测复现） | `.Set("gorm:query_option","FOR UPDATE")` 是 GORM v1 语法，在项目实际使用的 GORM v2 上完全无效；40 并发×8 轮压测，7 轮突破上限（最高达到限制值的 8 倍） |
| R113 (MEDIUM) GORM 错误丢弃 | ⚠️ 部分修复 | ⚠️ 部分通过 | 指名文件已修复，同域其余文件（auth.go/traveller.go）同样模式仍存在 |
| R114 (MEDIUM) JSON 解析错误吞没 | ✅ 已修复 | ✅ 验证通过 | — |
| R115 (MEDIUM) 审计日志缺失 | ⚠️ 部分修复 | ⚠️ 部分通过 | 部分敏感操作已补充，但恰好遗漏"审核/审批"这一原文点名场景（`ApproveProduct`/`RejectProduct`/`SuspendProduct`）及新建管理员/删除角色 |
| R152 (LOW) MaskPhone 复用 | ✅ 已修复 | ✅ 验证通过 | — |
| R153 (LOW) 订单列表 JOIN 优化 | ✅ 已修复 | ✅ 验证通过 | 已验证 LEFT JOIN 语义正确（不丢失产品已删除的订单） |

### 2.3 Product 域（32 项，详见附录 B.2）

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R009 (CRITICAL) 产品域无 tenant_id 隔离 | ❌ 实质未修复 | ❌ 验证失败 | 迁移层已加列+RLS，但：(1) `ProductRepository` 应用层过滤因 R001 的 SET LOCAL 语法错误而不可达；(2) `Category`/`Destination`/`ProductReview`/`Country`/`Review` 五个仓储**零 tenant_id 过滤**；(3) 新增 CRITICAL：`product_supplier_isolation` 旧策略与新 `tenant_isolation` 策略以 OR 组合，对 `supplier_id IS NULL` 的产品（境内游主力）完全放行跨租户可见，真实角色复现；(4) 新增 CRITICAL：`AdminProductService.CreateProduct` 从不设置 `TenantID`，新建产品一律写入 `tenant_id=0` |
| R010 (CRITICAL) Meilisearch 未分片 | ⚠️ 部分修复 | ⚠️ 部分通过 | 主搜索索引已按租户分片；`search_suggest_handler.go` 搜索联想索引仍是全局共享 |
| R011 (CRITICAL) 过滤注入 | ✅ 已修复 | ✅ 验证通过 | — |
| R012 (CRITICAL) 迁移命名规范 | ⚠️ 部分修复 | ⚠️ 部分通过 | 命名规范已修复，但版本号冲突问题仍在（见执行摘要第 3 条），且 Product 域自身的 055/056 也在冲突之列 |
| R013 (CRITICAL) 索引引用不存在列 | ✅ 已修复 | ✅ 验证通过 | — |
| R014 (CRITICAL) RLS 表名拼写错误 | ⚠️ 表面修复 | ❌ 引入新回归 | 拼写本身已修正为 `product`，但同一批次新增的 `023_product_tenant_id.up.sql` 已经为 `product` 表创建过同名策略，导致 `034_rls_policies.up.sql` 重复 `CREATE POLICY` 报错（与 R034 完全相同的缺陷类型），已用真实 `migrate` CLI 复现 |
| R015 (CRITICAL) VisaMaterialTemplate 缺列 | ✅ 已修复 | ✅ 验证通过 | — |
| R072 (HIGH) 价格排序失效 | ✅ 已修复（逻辑） | ⚠️ 不可达 | SQL 逻辑本身经真实数据验证正确，但因 R009 的 tenant session 崩溃而在生产不可达 |
| R073 (HIGH) 降级搜索引用不存在字段 | ✅ 已修复 | ✅ 验证通过 | — |
| R074 (HIGH) 出发日期筛选丢失 | ✅ 已修复 | ✅ 验证通过 | — |
| R075 (HIGH) Meilisearch 同步未触发 | ❌ 声称修复但未修复 | ❌ 验证失败 | 入队侧已加，但**不存在任何消费者**（无 `internal/product/task` 包，`router.go` 的 Asynq 处理器注册列表中没有产品域），Meilisearch 索引持续为空 |
| R076 (HIGH) 护照有效期硬编码 | ⚠️ 部分修复 | ⚠️ 部分通过 | Order 域已读取国家配置；Product 域自身实现已成死代码；Cruise 域仍硬编码 6 个月 |
| R077 (HIGH) 库存服务无测试 | ❌ 未修复 | ❌ 验证失败 | `inventory.go`（两阶段锁）与 `review.go` 仍 0 测试文件，service 包整体覆盖率 13.2% |
| R078 (HIGH) repository 无测试 | ⚠️ 部分修复 | ⚠️ 部分通过 | 3/8 文件覆盖，整体 29.2% |
| R079 (HIGH) handler 无测试 | ⚠️ 部分修复 | ⚠️ 部分通过 | 原文点名 5 个文件中仅 1 个有测试，整体 16.9% |
| R116 (MEDIUM) SyncSuggestions 空实现 | ❌ 声称修复但未修复 | ❌ 验证失败 | 代码与 Round 1 发现时**逐字节相同**，仍是直接 `return nil` 的占位实现 |
| R117 (MEDIUM) 评价维度评分 | ✅ 已修复 | ✅ 验证通过 | 已用真实 schema 核对 |
| R118 (MEDIUM) 签证模板死代码 | ✅ 已修复 | ✅ 验证通过 | — |
| R119 (MEDIUM) 公式定价模式 | ✅ 已修复 | ✅ 验证通过 | — |
| R120 (MEDIUM) 品类业务编码 | ✅ 已修复 | ✅ 验证通过 | 但催生新问题：写入路径未设置 tenant_id（见 R009 备注） |
| R121/R122 (MEDIUM) 索引补充 | ✅ 已修复 | ✅ 验证通过 | 与 052 迁移重复声明，无害但反映修复批次间未互相核对 |
| R123 (MEDIUM) 伪测试重写 | ✅ 已修复 | ✅ 验证通过 | 已逐行确认调用真实仓储方法 |
| R154 (LOW) GIN 索引 | ✅ 已修复 | ✅ 验证通过 | — |
| R155 (LOW) 评价汇总优化 | ✅ 已修复 | ✅ 验证通过 | — |
| R156 (LOW) 护照校验共享化 | ✅ 已修复 | ✅ 验证通过（有保留） | 抽取正确、行为一致；但共享包自身零测试；Cruise 域调用点仍传入硬编码 6 个月 |
| R157 (LOW) parseStringArray 去重 | ✅ 已修复 | ✅ 验证通过（有保留） | 行为保持一致；但 `search_sync_service.go` 实际未采用新共享函数（修复报告描述不准确） |
| R158 (LOW) DDD 边界修复 | ✅ 已修复 | ✅ 验证通过 | 适配器模式正确，无循环依赖 |
| R159 (LOW) 首页兜底告警 | ✅ 已修复 | ✅ 验证通过 | — |
| R160 (LOW) supplier_id 外键 | ✅ 已修复 | ✅ 验证通过 | — |
| R161 (LOW) TIMESTAMPTZ 统一 | ✅ 已修复 | ✅ 验证通过 | — |
| R162 (LOW) 死迁移语句清理 | ✅ 已修复 | ✅ 验证通过 | — |

### 2.4 Order + Payment + Visa 域（30 项）— 完整证据见 `docs/code_review_Round02_order_payment_visa.md`

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R016 (CRITICAL) 无 tenant_id 隔离 | ⚠️ 修复但新增回归 | ❌ 验证失败 | 迁移与应用层过滤代码本身正确，但因 R001 的 `WithTenantSession` SQL 语法错误，`OrderRepository` 15/19 方法、`PaymentRepository` 14/18 方法在真实 Postgres 上 100% 报错 |
| R017 (CRITICAL) outbound_booking_handler 编译错误 | ✅ 编译已修复 | ⚠️ 新增逻辑 Bug | 编译通过，但 `CreateOrder` 调用参数 `tenantID`/`userID` 顺序颠倒（新增 HIGH，二者类型相同编译器无法发现） |
| R018 (CRITICAL) OpenTelemetry 依赖 | ✅ 已修复 | ✅ 验证通过 | — |
| R019 (CRITICAL) 银联签名验证桩代码 | ✅ 代码已修复 | ⚠️ 配置未启用 | 真实 RSA-SHA256 验签已实现，但 `config.yaml` 无 `unionpay` 配置段，当前实际部署仍走"未配置直接放行"分支 |
| R020 (CRITICAL) 微信签名验证 | ✅ 已修复 | ✅ 验证通过 | 真实 `wechatpay-go` 验签 |
| R021 (CRITICAL) 回调不更新状态 | ✅ 已修复 | ✅ 验证通过 | — |
| R022 (CRITICAL) 银联路由未注册 | ✅ 已修复 | ✅ 验证通过 | — |
| R023 (CRITICAL) 银联金额未校验 | ✅ 已修复 | ✅ 验证通过（且已推广到全渠道） | — |
| R024 (CRITICAL) 部分退款桩代码 | ⚠️ 修复但引入新缺陷 | ❌ 验证失败 | 真实服务已接入，但（a）该路由注册语句正是导致服务器崩溃的那一行；（b）`ListRefunds` 零 tenant_id 过滤（跨租户数据泄露）；（c）`ApproveRefund`/`RejectRefund` 硬编码 `tenantID=0` |
| R025 (CRITICAL) 退款竞态+累计退款 | ✅ 代码级已修复 | ⚠️ 生产不可达 | 事务/行锁/累计计算逻辑正确，但入口 `FindByIDBasic` 命中 R016 的 SQL 语法错误，无法在真实环境验证端到端 |
| R026 (CRITICAL) executeRefund 伪造成功 | ✅ 已修复 | ✅ 验证通过 | — |
| R027 (CRITICAL) 护照不落库 | ✅ 已修复 | ✅ 验证通过 | — |
| R028 (CRITICAL) 主流程缺护照校验 | ✅ 已修复 | ✅ 验证通过 | — |
| R029 (CRITICAL) 年龄未交叉校验 | ✅ 已修复 | ✅ 验证通过 | — |
| R030 (CRITICAL) 签证路由未注册 | ✅ 已修复 | ✅ 验证通过 | — |
| R031 (CRITICAL) 定金尾款等 5 服务未接线 | ⚠️ 仅 3/5 修复 | ❌ 验证失败 | Overdue/ProactiveQuery/Reconciliation 已修复；**DepositService、BalanceService 仍零生产调用点，无 HTTP 入口**，定金+尾款（FR-163/164 头号特性）依旧完全不可用 |
| R032 (CRITICAL) 金额类型不一致 | ⚠️ 修复但方式冲突 | ❌ 验证失败 | 两个同版本号（055）迁移文件用不同假设（×100 换算 vs 直接转型）修改同一批列，实际生效结果取决于文件遍历顺序，无版本控制工具支撑 |
| R080 (HIGH) 签证状态机缺中间态 | ✅ 已修复 | ✅ 验证通过 | — |
| R081 (HIGH) 退款拒绝恢复状态硬编码 | ✅ 已修复 | ✅ 验证通过 | — |
| R082 (HIGH) 状态机校验未强制 | ✅ 已修复（主路径） | ✅ 验证通过 | — |
| R083 (HIGH) 对账服务空实现 | ✅ 已修复 | ✅ 验证通过 | — |
| R084 (HIGH) OCR 必然失败 | ✅ 已修复 | ✅ 验证通过 | — |
| R085 (HIGH) 定金等服务不落库 | ⚠️ 部分修复 | ⚠️ 不可达 | 持久化代码本身正确，但因 R031 服务未接线而永不执行 |
| R124 (MEDIUM) 退改默认规则回退 | ✅ 已修复 | ✅ 验证通过 | — |
| R125 (MEDIUM) 测试断言不完整 | ✅ 已修复 | ⚠️ 新缺口 | 指名文件已补全，但新增的银联真实验签逻辑本身零测试覆盖 |
| R126 (MEDIUM) 库存释放错误丢弃 | ✅ 已修复 | ✅ 验证通过 | — |
| R127 (MEDIUM) sub_order 缺索引 | ✅ 确认已存在 | ✅ 验证通过 | 原本已存在，非本轮改动 |
| R128 (MEDIUM) 退款执行裸 goroutine | ✅ 已修复 | ⚠️ 因崩溃不可达 | Asynq 接线本身正确，但服务器崩溃使其从不执行 |
| R129 (MEDIUM) 测试回调无密钥校验 | ✅ 已修复 | ✅ 验证通过 | — |
| R163 (LOW) 重复实现清理 | ✅ 已修复 | ✅ 验证通过 | — |

### 2.5 Cruise 域（24 项，详见附录 B.3）

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R033 (CRITICAL) router.go 参数不匹配 | ✅ 已修复 | ✅ 验证通过 | 死代码文件已删除 |
| R034 (CRITICAL) RLS 迁移重复策略 | ❌ 未修复（原样回归） | ❌ 验证失败（真实 migrate CLI 复现） | 仅修复了 017-020 对应的 4 张表，**021-024 对应的 4 张表（analytics_daily_sales/user_rfm/product/main_order）出现完全相同的重复策略问题**，导致该迁移在真实工具下失败、`schema_migrations` 标记为 dirty、后续全部迁移永久阻塞 |
| R035 (CRITICAL) 库存自动释放任务未启动 | ⚠️ 调度已修复 | ❌ 逻辑仍有缺陷 | 任务调度链路真实可用；但新发现 Redis key 冲突（并发预订互相覆盖释放记录）与因 R016 同源 bug 导致"已支付预留被误释放"两个新问题 |
| R036 (CRITICAL) 舱房分配到订单 | ✅ 已修复 | ✅ 验证通过 | — |
| R037 (CRITICAL) 舱房分配事件未订阅 | ✅ 已修复 | ✅ 验证通过 | 但相同架构缺陷（两套 subject 常量来源）在 `ticket.uploaded` 事件上依然存在，目前因未接线而休眠 |
| R038 (CRITICAL) 值船提醒任务未启动 | ⚠️ 调度已修复 | ❌ 逻辑仍失败 | 调度链路正确，但 `IsCheckInCompleted` 命中与 R016 相同的 SQL 语法错误，导致每次提醒发送都必然报错 |
| R039 (CRITICAL) 邮轮下单不建真实订单 | ⚠️ 代码级已修复 | ❌ 生产仍不可用 | 订单持久化代码本身真实且已验证；但新发现两处阻断：(a) `main_order.product_id`/`departure_id` 的外键仍指向境内游 `product`/`departure_date` 表，插入邮轮订单会违反外键约束；(b) 支付发起阶段命中 R016 同源 bug 报错，订单被自动取消 |
| R086 (HIGH) 船票不落对象存储 | ✅ 已修复（本地磁盘方案） | ✅ 验证通过 | — |
| R087 (HIGH) 值船完成跳过条件缺失 | ⚠️ 部分修复 | ⚠️ 不可达 | 字段与逻辑均已补充，但所在迁移 057 排在被 R034 阻断的迁移之后，从零部署时永远不会被应用 |
| R089 (HIGH) 航次取消未通知/未退款 | ⚠️ 部分修复 | ⚠️ 部分通过 | 批量退款已真实实现；用户通知仍是纯日志桩代码 |
| R088 (HIGH) 测试自我模拟 | ❌ 基本未修复 | ❌ 验证失败 | 对比 git diff，原文点名文件基本只有格式变化，核心自我模拟测试逻辑未变 |
| R090 (HIGH) 并发测试缺失 | ❌ 未修复 | ❌ 验证失败 | 现有测试无一使用 goroutine/WaitGroup；本轮新发现的 Redis key 冲突正是通过新写的并发测试才发现的 |
| R130-R139 (MEDIUM，10 项) | ✅ 已修复（除下述） | ✅ 大多验证通过 | R132（原子认领锁）存在锁释放的 compare-then-delete 非原子小缺口；其余 9 项均验证通过 |
| R164/R165 (LOW) | ✅ 已修复 | ✅ 验证通过 | — |

### 2.6 Supplier + Distribution 域（29 项，详见附录 B.4）

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R040 (CRITICAL) 路由未注册 | ✅ 已修复 | ✅ 验证通过（真实路由树确认） | — |
| R041 (CRITICAL) 核心服务未接线 | ⚠️ 部分修复 | ❌ 验证失败 | 佣金计算/冻结/等级已接线；**RecoveryService（退款佣金追回）仍创建后即丢弃，零调用点** |
| R042 (CRITICAL) 定时任务缺失 | ✅ 已修复 | ✅ 验证通过 | — |
| R043 (CRITICAL) 假测试 | ✅ 已修复 | ✅ 验证通过 | — |
| R044 (CRITICAL) 测试覆盖率 | ⚠️ 部分修复 | ⚠️ 部分通过 | service 层提升明显（50-56%），但 **repository/handler 层仍为 0%**，恰好是本轮新发现越权漏洞所在层 |
| R045 (CRITICAL) 身份证/银行卡明文 | ✅ 已修复 | ✅ 验证通过（含密文长度实测） | — |
| R046 (CRITICAL) 佣金规则引擎桩代码 | ✅ 已修复 | ✅ 验证通过 | — |
| R047/R048/R049 (CRITICAL) 结算审批分级/防跳过/真实聚合 | ✅ 逻辑已修复 | ❌ 生产不可达 | 三项的实现代码均正确且有测试，但 **`SettlementService` 在生产代码中从未被实例化**，无管理端 handler、无定时任务调用——三项修复全部是"正确但无法触达"的死代码 |
| R050 (CRITICAL) 提现竞态 | ✅ 已修复（应用层） | ✅ 验证通过（真实并发压测） | 20 并发×¥10 vs ¥100 余额，精确 10 笔成功无超发；但仍缺 DB 级 CHECK 约束兜底 |
| R051 (CRITICAL) 供应商提现桩代码 | ✅ 已修复 | ✅ 验证通过 | — |
| R052 (CRITICAL) 工作台无所有权校验 | ⚠️ 表面修复 | ❌ 新增更严重越权 | 读接口确实改为服务端取值，但取值来源 `getSupplierIDFromContext` 存在 `X-Supplier-ID` 请求头兜底，且生产 JWT 从不包含 `supplier_id` claim——**实质上任意登录用户可通过自定义请求头冒充任意供应商**，比原始发现更严重 |
| R091-R097 (HIGH，7 项) | ✅ 已修复 | ✅ 验证通过 | 反作弊/处罚阶梯/等级/T+3 加速/SLA 告警等，均实测验证 |
| R098 (HIGH) 多次退款佣金追回 | ✅ 逻辑已修复 | ❌ 不可达 | 与 R041 同一根因，`RecoveryService` 未接线 |
| R099 (HIGH) 待激活状态 | ✅ 已修复 | ✅ 验证通过 | — |
| R100 (HIGH) distribution-service 假桩 | ✅ 已修复 | ✅ 验证通过 | 已解决 Round 1 修复报告之间的矛盾说法 |
| R140 (MEDIUM) 金额类型统一 | ⚠️ 部分修复 | ⚠️ 部分通过 | 供应商域已统一；`Distributor` 结构体余额三字段与 `WithdrawalRecord.Amount` 仍为 float64 |
| R141 (MEDIUM) tenant_id 过滤 | ⚠️ 部分修复 | ❌ 验证失败（可利用） | `distributor_repo.go`/`commission_repo.go` 已修复；**`promotion_link_repo.go` 全部方法零过滤**，且被 `order.go` 用客户端可控推广码直接查询，构成跨租户完整性漏洞 |
| R142/R143 (MEDIUM) | ✅ 已修复 | ✅ 验证通过 | 已解决与 `review_01_remaining_fixes.md` 的矛盾说法 |
| R166/R167 (LOW) | ✅ 已修复 | ✅ 验证通过 | — |

### 2.7 Marketing + Tenant + Analytics 域（32 项）— 完整证据见 `docs/code_review_Round02_marketing_tenant_analytics.md`

| 原始发现 | 修复状态 | 验证结果 | 备注 |
|---|---|---|---|
| R053/R054 (CRITICAL) 路由未注册 | ✅ 已修复 | ✅ 验证通过 | — |
| R055 (CRITICAL) 遗留 Banner 无隔离 | ❌ 未修复 | ❌ 验证失败 | 新版 `internal/marketing` Banner 系统隔离正确，但**真正被路由挂载、支撑公开首页的旧版 `internal/admin` Banner 系统原封未动**，仍是原始漏洞，两套系统并存 |
| R056/R057 (CRITICAL) 优惠券 tenant_id | ✅ 已修复 | ✅ 验证通过 | — |
| R058 (CRITICAL) 优惠券 IDOR | ✅ 已修复 | ✅ 验证通过（逐路径确认） | 四个接口均已加所有权校验；仓储层 `OccupyClaim` 存在次要 TOCTOU 缺口（无 status 前置条件） |
| R059 (CRITICAL) 租户 JWT 密钥 | ⚠️ 仅表面修复 | ❌ 验证失败 | 密钥生成+加密+持久化已修复；但**支撑真正签发/校验的 `internal/common/middleware.JWTManager` 完全不具备按租户选择密钥的能力**，生产环境仍是全平台共用一把密钥，"按租户隔离签名"实质仍是摆设 |
| R060 (CRITICAL) 配额并发 | ⚠️ 部分修复 | ⚠️ 部分通过（实测原子性达标） | Lua 原子递增已验证有效；`SyncFromDB` 仍用非原子 `Set` 且零调用点 |
| R061/R062/R063 (CRITICAL) 事件订阅/Asynq/导出入队 | ✅ 已修复 | ✅ 验证通过 | — |
| R064 (CRITICAL) 报表不生成真实文件 | ✅ 大部分已修复 | ⚠️ 格式缺口 | Excel 真实生成；PDF 格式被接受但从未实现，静默返回 xlsx |
| R065 (CRITICAL) 专题页 XSS | ✅ 已修复 | ✅ 验证通过 | — |
| R101 (HIGH) 优惠券设备限领 | ✅ 已修复 | ✅ 验证通过（20 并发×5 轮实测 100% 精确） | — |
| R102-R104 (HIGH) | ✅ 已修复 | ✅ 验证通过 | — |
| R105 (HIGH) 财务报表真实数据 | ⚠️ 部分修复 | ⚠️ 部分通过 | 仅"供应商维度"使用真实结算数据，其余维度仍是估算公式 |
| R106 (HIGH) 复购率计算 | ❌ 声称修复但未修复 | ❌ 验证失败 | 代码与原始发现逐字节相同：`Scan` 目标仍是匿名丢弃结构体，复购率恒为 0 |
| R107/R108 (HIGH) | ✅ 已修复 | ⚠️ 有限 | R107 已修复；R108 仅一处生产调用，租户服务自身仍手写 key 拼接 |
| R109 (HIGH) 测试覆盖 | ❌ 未充分修复 | ❌ 验证失败 | 声称覆盖 R058 的测试实际测试的是另一个 handler；R060/R102 均无真实并发测试 |
| R144 (MEDIUM) 优惠券唯一索引 | ⚠️ 修复但引入新竞态 | ❌ 验证失败（真实并发复现） | 移除唯一索引后，`per_user_limit` 检查退化为无锁的"先查后建"，20 并发实测 1/5 轮出现同一用户 2 次成功领取（限额为 1） |
| R145/R146 (MEDIUM) | ✅ 已修复 | ✅ 验证通过 | — |
| R147 (MEDIUM) 审计日志同事务 | ❌ 声称修复但未接线 | ❌ 验证失败 | `LogWithTx` 实现正确，但除自身单测外零调用点，全部真实业务路径仍用旧的、事务外的 fire-and-forget 写法 |
| R148 (MEDIUM) 活动库存原子扣减 | ❌ 声称修复但未接线 | ❌ 验证失败 | `DeductActivityStock` 实现正确，但除自身单测外零调用点，下单流程从未调用 |
| R149/R150 (MEDIUM) | ✅ 已修复 | ✅ 验证通过 | — |
| R151/R169 (MEDIUM/LOW) 治理表 RLS | ⚠️ 文档与实际不符 | ⚠️ 部分通过 | 实际已为四张治理表补充 RLS（比文档声称的"设计上不需要"更进一步），但被 R001 的超级用户问题同样架空，且被新发现的租户自服务路由 tenant_id 恒为 1 的 bug 进一步架空 |
| R168 (LOW) | ✅ 已修复 | ✅ 验证通过 | — |

---

## 三、新引入问题（本轮修复过程中新增/回归的问题，与原始发现同等严重对待）

### 3.1 CRITICAL 级新增问题

| ID | 位置 | 引入原因 | 问题描述 | 修复建议 |
|---|---|---|---|---|
| N001 | `internal/common/router/router.go:460`（`/orders/:orderNo/refund-preview`）vs `:427`（`/orders/:id`） | R024 部分退款路由注册 | Gin 路由树对同一路径位置的两个不同通配符名（`:orderNo` vs `:id`）直接 panic。已用独立 `git worktree` + 真实调用 `router.New()` 复现：**服务进程在任何模式下每次启动都会崩溃，系统 100% 不可用**。CI/本地 `go test` 均无法探测（仅 `cmd/server/main.go` 调用 `router.New`）。 | 将 `refund-preview` 路由参数名与既有 `:id` 统一，或移至独立路径前缀；将 `router.New()` 无 panic 作为 CI 冒烟测试项。 |
| N002 | `internal/shared/middleware/rls_hook.go:93-96`（`SetTenantOnGormDB`），被 `order_repo.go`/`payment_repo.go`/`product_repo.go` 广泛调用 | R001/R016/R009 修复引入 | `Exec("SET LOCAL app.current_tenant = ?", tenantID)` 是 PostgreSQL 语法错误（SET 类语句不支持绑定参数）。已用 `psql PREPARE` 和真实项目 GORM/pgx 依赖两种方式复现。**订单列表/详情、产品列表/搜索、支付/退款相关查询等 MVP+一期+二期核心读路径在真实 PostgreSQL 上全部返回 500**。对 `go test ./...` 完全隐形（SQLite 显式旁路）。 | 改用安全的整数字面量拼接（`fmt.Sprintf("SET LOCAL app.current_tenant = %d", tenantID)`，`tenantID` 为 `int64` 无注入风险）或改用 `SELECT set_config('app.current_tenant', $1, true)`（该函数支持绑定参数）。上线前必须对真实 PostgreSQL 跑通所有受影响接口的集成测试。 |
| N003 | `migrations/` 全目录：`050`(×3) / `053`(×2) / `054`(×2) / `055`(×4) / `056`(×2) | 多个并行修复批次各自新增迁移文件时未互相核对版本号 | 真实 `golang-migrate` CLI（与 CI 完全一致）无法加载迁移源：`error: ... duplicate migration file`。**`.github/workflows/ci.yml` 的 "Run database migrations" 步骤必然失败，CI 从未真正跑通过**。 | 重新编号全部冲突文件为唯一、单调递增的版本号；CI 增加 `ls migrations | sed -E 's/_.*//' | sort | uniq -d` 为空的强制检查。 |
| N004 | `migrations/034_rls_policies.up.sql:56-75`（analytics_daily_sales/user_rfm/product/main_order） | R014/R009/R016 的迁移拆分工作与 R034 的修复工作分属不同批次，未互相核对 | 对已由迁移 021/022/023/024 创建过 `tenant_isolation` 策略的表重复 `CREATE POLICY`，与 R034 原始缺陷完全同类。真实 `migrate` CLI 复现：迁移标记为 dirty，**其后 035-059（近一半迁移文件，含 tenant_audit_log、banner、campaign_page、outbound/supplier/distribution/visa 全部表）永久无法应用**。 | 删除 034 中对这四张表的重复 ENABLE/POLICY 语句（分析已证明它们已被 021-024 正确处理），仅保留邮轮域新表部分；增加"从零迁移"CI 冒烟测试。 |
| N005 | `migrations/040_banner.up.sql:23` vs `migrations/006_create_homepage.up.sql:22` | 新营销 Banner 系统（R054）与旧首页 Banner 系统命名未核对 | 索引名 `idx_banner_active` 在两个不同表上重复声明，PostgreSQL 索引名 schema 级唯一，真实 `psql` 复现 `ERROR: relation "idx_banner_active" already exists`；该迁移的 RLS 相关语句（26-29 行）永远执行不到。 | 重命名新索引（如 `idx_banner_active_window`）。 |
| N006 | `internal/user/model/user.go:16,25`（`IDCardHash`/`LastLoginAt`）vs 全部迁移文件；`user_account`/`admin_user`/`distributor`/`frequent_traveller`/`order_traveller` 的 `phone` 列 | R068/R111/R008/R045 等修复只改了 Go 代码，未同步写迁移 | `id_card_hash`、`last_login_at` 两列在任何迁移中都不存在；`phone` 列仍为 `VARCHAR(20)` 而实际存储 AES-GCM 密文（约 52 字符）。真实 INSERT 逐一复现报错。**最基础的手机号注册/登录在真实数据库上 100% 失败**，且该缺陷被大量单测中手写的 SQLite schema（人工补齐了这些列）系统性掩盖。 | 立即补充缺失迁移；建立"GORM 模型字段 ⇔ 迁移列"CI 一致性校验（Round 1 R002 已提出此建议但未被制度化执行）。 |
| N007 | `internal/shared/middleware/supplier_isolation.go:88-109`（`getSupplierIDFromContext`），挂载于 `internal/supplier/handler/router.go` | R052 修复引入 | 优先从 JWT claims 取 `supplier_id`，取不到时**回退读取客户端可任意伪造的 `X-Supplier-ID` 请求头**；而生产 JWT claims 结构（`internal/common/middleware/jwt.go`）从不包含 `supplier_id`。任意已认证用户设置该请求头即可越权访问/操作任意供应商的产品、订单、结算、提现（`/api/v1/supplier/*` 全部端点）。现有安全测试是自包含 mock，不会触达真实中间件，无法探测。 | 供应商身份必须完全由服务端通过 `user_id → supplier.user_id` 查询确定，删除请求头兜底逻辑；补充针对真实 `internal/shared/middleware` 与 `internal/supplier/handler/router.go` 接线的集成测试。 |
| N008 | `internal/distribution/repository/promotion_link_repo.go`（全部方法）+ `internal/order/service/order.go:348-364`（`resolvePromotionLink`） | R141 修复遗漏了该文件 | 推广链接仓储零 `tenant_id` 过滤；下单时客户端提交的推广码被直接解析并赋值 `DistributorIDL1`，从未校验 `link.TenantID == 订单租户`。可跨租户伪造推广关系；后续 `UpdateCommissionTotalsWithTx` 按正确租户过滤会静默匹配 0 行，佣金"算了但发不出去、也追不回"，构成资金/数据完整性问题。 | 为 `PromotionLinkRepository` 全部方法补充 `tenant_id` 参数与过滤；`resolvePromotionLink` 显式校验租户一致性，不一致按"无效推广码"处理。 |

### 3.2 HIGH 级新增问题

| ID | 位置 | 描述 | 修复建议 |
|---|---|---|---|
| N009 | `internal/admin/handler/auth.go:439-448`（`hashPasswordForHandler`） | 与 N006 类似的"部分修复"：仅 `ChangePassword` 使用的哈希函数仍是 hex 编码，与校验侧 base64 不匹配。管理员改密后自身必然被锁死且无法自愈。 | 删除该函数，统一调用已修复的 `HashPassword`。 |
| N010 | `internal/order/handler/outbound_booking_handler.go:142` | `orderService.CreateOrder(ctx, tenantID, userID, ...)` 参数顺序与函数签名 `(ctx, userID, tenantID, ...)` 相反（两参数同为 `int64`，编译器无法识别）。出境游/签证下单会用错误的 tenantID/userID 查用户实名状态和产品团期，导致下单失败或校验错误账号。 | 修正调用参数顺序；引入不同类型（如 `type TenantID int64`）从根源上杜绝同类错误。 |
| N011 | `internal/payment/service/partial_refund.go:248-273`（`ListRefunds`） | 零 tenant_id 过滤，任意租户的具备 `refund:list` 权限的管理员可查看其他租户全部部分退款申请（订单号、金额、理由）。 | 补充 tenant_id 参数与过滤，补充跨租户回归测试。 |
| N012 | `internal/payment/service/partial_refund.go:277,313`（`ApproveRefund`/`RejectRefund`） | `tenantID` 硬编码为 `0`，导致真实租户（ID 均 ≥1）永远查不到自己的退款记录，接口实质不可用。 | 改为从上下文传入真实 tenantID。 |
| N013 | `internal/supplier/service/settlement_service.go`（全文件） | R047/R048/R049 的正确实现代码在生产环境**零调用点**：无管理端 handler、无定时任务，供应商结算全链路（生成→审批→打款）无法触达。 | 补充管理端 handler 与定时生成任务，将三项已实现的正确逻辑接入真实入口。 |
| N014 | `internal/distribution/handler/router.go:37,173`（`recoveryService`） | `RecoveryService.ProcessRefundRecovery`（多次部分退款的增量佣金追回，R098）创建后即被 `_ =` 丢弃，退款不会触发任何佣金追回。 | 在 `internal/order/service/refund.go` 的退款完成路径或 NATS `payment.refund.completed` 订阅中接入调用。 |
| N015 | `internal/tenant/handler/router.go:56-97`（`myTenant` 自服务分组） | 仅应用了 `AuthRequired`，未应用 `sharedmw.TenantContext`；`middleware.GetTenantID` 在未设置时硬编码回退为 `1`。**任意租户管理员访问"我的租户"配额/品牌/支付配置/审计日志自服务接口，实际操作的都是 1 号租户的数据**，各接口内的 `tenantID==0` 兜底校验永远不会触发（形同虚设）。 | 为该路由组补充 `sharedmw.TenantContext(logger)` 中间件；审计所有类似"自服务"路由分组是否遗漏该中间件。 |
| N016 | `internal/tenant/service/tenant_jwt_key_provider.go` + `internal/shared/auth/jwt.go` | 与 R059 相同根因：完整的按租户密钥选择实现零生产调用点，`cmd/server/main.go` 使用的 `internal/common/middleware.JWTManager` 无任何租户密钥概念。 | 二选一并明确写入代码注释：接入 `TenantJWTKeyProvider` 真正启用按租户签名，或去除误导性日志声明"仅作为静态密钥材料存储"。 |
| N017 | `internal/marketing/handler/coupon_distribution_handler.go:90-99`（`ClaimCoupon`） | R144 移除唯一索引后，`per_user_limit` 检查退化为无锁的"先查后建"。20 并发真实压测（Postgres+Redis）：1/5 轮出现同一用户对 `per_user_limit=1` 的优惠券领取 2 次成功。 | 补充 Redis 原子计数（参照已验证有效的设备限领 Lua 脚本）或事务行锁。 |

### 3.3 MEDIUM/LOW 级新增问题（摘要，详见附录 B 各域报告）

- `internal/user/repository/traveller_repo.go`：`.Set("gorm:query_option","FOR UPDATE")` 在 GORM v2 上完全无效，40 并发压测 7/8 轮突破常用出游人 20 人上限（最高达限额 8 倍），是"看似修复实为无效"的典型案例。
- `internal/product/repository/product_repo_test.go` 等多处仍使用 `time.Now().UnixNano()` 构造共享 SQLite DSN，在全量并发测试下有真实观测到的偶发碰撞（`TestCountryRepository_ContinentTree` 一次失败，多次重跑未复现），构成测试基础设施层面的非确定性风险。
- `internal/marketing/service/report_export_service.go`：接受 `format:"pdf"` 但从不生成 PDF，静默返回 Excel 文件。
- `internal/cruise/repository/check_in_reminder_repo.go`：`ListBySailing` 中 JOIN 了不存在的 `orders` 表（应为 `main_order`）且引用不存在的 `sailing_id` 列，该缺陷为既有代码、非本轮引入，但未被本轮修复触及，接口调用必然报错。
- `internal/cruise/service/cabin_inventory_service.go:227`：Redis 释放跟踪 key 仅按 `(tenant, sailing, cabin_category)` 维度，未含预订/订单唯一标识，并发预订会互相覆盖释放记录（真实复现）。
- 无 `.golangci.yml`/`.golangci.yaml` 配置文件版本控制在库中，CI 使用 `golangci-lint-action` 默认规则集，与宪法"linter 配置必须版本控制"的要求存在偏差（非本轮新增，但复核中确认此前从未被专项修复）。

---

## 四、回归测试验证

### 4.1 已有测试

```
$ go build ./...                     → 通过（无输出）
$ go vet ./...                       → 通过（无输出）
$ go test ./... -count=1             → 通过（绝大多数运行下 0 FAIL；一次全量运行观测到 1 例偶发失败，见 3.3）
```

**关键结论：`go build`/`go test` 全绿本身不构成"修复有效"的证据。** 本轮所有 8 项 CRITICAL 新增问题、以及绝大多数被判定为"部分修复/未修复"的原始发现，**全部是 `go build`/`go test` 无法探测的运行时缺陷**——原因高度一致：
1. 涉及真实 PostgreSQL 特有 SQL 语法（`SET LOCAL` 绑定参数问题）而测试普遍使用 SQLite，且部分代码对 SQLite 有显式旁路；
2. 涉及路由树在 `router.New()` 阶段的运行时 panic，而仓库中没有任何测试直接调用生产路由构造函数；
3. 涉及真实迁移文件的版本号/重复语句问题，Go 测试从不加载/执行 `migrations/` 目录；
4. 涉及并发场景（提现竞态、优惠券限领、出游人人数上限），而现有测试普遍不使用 `-race`/goroutine 压测，`-race` 标志本身对无并发代码路径的测试没有意义；
5. 涉及"函数写对了但零生产调用点"，单元测试直接调用该函数本身即可通过，却无法反映它在生产环境从未被触达的事实。

### 4.2 新增测试是否覆盖修复

- 安全修复：R006（供应商退款隔离）、R058（优惠券 IDOR）等已有针对性回归测试；但 R052（供应商工作台）、R141（推广链接）等新发现的越权问题在补丁提交时的测试中**完全未被覆盖**（现有安全测试是自包含 mock，未触达真实中间件/仓储实现）。
- 边界条件：R112（出游人上限并发）、R050（提现并发）、R101/R144（优惠券并发）等均需要本轮专门编写的真实并发压测才能验证，原有测试体系中不存在任何此类测试。
- 覆盖率量化（部分域）：Product 域 `service`13.2%/`handler`16.9%/`repository`29.2%；Supplier `repository`0%/`handler`17%；Distribution `repository`0%/`handler`0%——这些恰好是本轮新发现的多个越权/竞态问题所在层。

---

## 五、宪法合规复查

| 原则 | 复查结论 |
|---|---|
| I. API-First Design | 部分符合。新增/修改的 API（部分退款、租户域名管理等）多数有对应 handler 与路由注册，但契约文档（OpenAPI）与实现的同步程度本轮未逐一核对；发现至少一处新增路由（refund-preview）本身即导致服务不可用，说明"契约先行、路由注册前验证"的流程未被严格执行。 |
| II. DDD Service Boundaries | 基本符合，R158（Product 依赖 Admin 模型）已修复且验证无循环依赖。但发现新的跨域数据完整性问题（N008 推广码跨租户），本质上是"应用层校验缺失"而非分层违反。 |
| III. Security-by-Design（NON-NEGOTIABLE） | **不符合**。这是本轮复查最严重的结论：多租户 RLS 隔离（R001）实质仍未生效且新增代码存在致命语法错误；手机号加密（R008）因列宽不足而无法真正落地；供应商数据隔离出现新的、更严重的越权（N007）；密码修改路径存在自锁死缺陷（N009）。宪法明确将这些列为 NON-NEGOTIABLE，当前状态构成对宪法的直接违反。 |
| IV. Progressive Delivery | **不符合**。N001（路由 panic）导致 MVP 阶段已交付的全部功能与后续阶段功能同时不可用，直接违反"每个阶段必须在不破坏既有阶段功能的前提下独立可部署"的要求。 |
| V. Code Quality Discipline | 部分符合。`go build`/`go vet` 通过；但仓库无版本控制的 `.golangci.yml`（本环境无法实际运行 golangci-lint，未能验证"零错误"要求）；核心业务逻辑测试覆盖率在多个关键文件仍为 0%（`inventory.go`、`distribution/repository`、`supplier/repository` 等），未达到"≥70%"要求；已确认至少一类测试基础设施缺陷（DSN 碰撞导致的偶发性失败）。 |

---

## 六、端到端验证（真实执行结果，非静态推断）

> 验证环境：本地 PostgreSQL 17.7 + Redis（Windows 服务）、编译后的 `cmd/server` 二进制（通过独立 `git worktree` 修补了 N001 路由冲突以便继续测试下游链路，修补内容仅用于测试、未写回仓库）、`migrations/*.up.sql` 按文件名顺序经手工绕过 N003/N004/N005 后应用到 scratch 数据库。

### 6.1 MVP 核心流程：用户注册→登录→搜索产品→预订→支付→查看订单→申请退款

- **用户注册/登录**：❌ 首次尝试 100% 失败（`column "id_card_hash" does not exist`，见 N006）；手工补丁数据库列后可注册登录成功，获得真实 JWT。**在未打补丁的真实迁移结果上，此步骤完全无法通过**。
- **搜索产品**：❌ `GET /api/v1/products` 返回 HTTP 500（`tenant session: ... syntax error at or near "$1"`，见 N002）。核心浏览功能不可用。
- **预订下单**：⚠️ 未能验证成功路径（依赖产品数据与库存，且下游同样会命中 N002 相关代码路径于订单查询阶段）；请求体校验本身工作正常。
- **查看订单**：❌ `GET /api/v1/orders` 返回 HTTP 500，同一根因（N002）。
- **申请退款**：⚠️ 因上游流程无法走通，未能验证完整闭环；相关代码路径（`FindByIDBasic`）同样命中 N002。

**结论：MVP 核心闭环在真实数据库+真实二进制条件下，多个关键节点均无法走通。**

### 6.2 一期核心流程

- **出境游预订（含签证代办）**：❌ 下单入口存在参数顺序颠倒（N010），且同样会命中订单相关的 N002 代码路径。
- **供应商入驻→审核→发布产品→处理订单→结算**：⚠️ 入驻/审核/发布路由确认可达；**结算环节完全不可达**（N013，`SettlementService` 无生产入口）；工作台订单/产品管理存在越权风险（N007）。
- **分销商入驻→生成推广链接→佣金计算→提现**：⚠️ 入驻/推广链接/提现路由确认可达且提现并发安全性已实测验证；**佣金计算存在跨租户完整性问题（N008）**，多次退款场景下佣金追回不可达（N014）。

### 6.3 二期核心流程

- **邮轮搜索→选航次→选舱房→按人计价→预订→值船指南/船票**：❌ 邮轮下单在真实数据库上会因外键约束冲突失败（`main_order_product_id_fkey`），即便绕过该约束，支付发起阶段仍会命中 N002；值船提醒因同一根因必然报错。
- **租户创建→品牌配置→支付配置→RLS 隔离验证**：❌ RLS 隔离验证在真实（超级用户）配置下**明确失败**（跨租户数据可见，已用真实非超级用户角色对照实验证实策略本身正确但被超级用户绕过）；租户自服务接口存在 tenant_id 恒为 1 的新缺陷（N015）。
- **数据分析看板→RFM 分析→报表导出**：⚠️ 看板/导出入队机制可达；复购率计算恒为 0（R106 未修复）；PDF 导出格式静默降级为 Excel；且分析所依赖的 `analytics_daily_sales`/`user_rfm` 表的 RLS 因 N004 在从零部署场景下根本不会被启用。

---

## 七、最终结论

# **不通过**

判定依据（任一即可否决"通过"，本报告同时满足全部三项）：

1. **仍有原始 CRITICAL 发现未被有效修复**：R001（多租户隔离）、R009（产品域隔离）、R014/R034（RLS 迁移回归）、R016（订单/支付隔离，因新增代码语法错误而实际不可用）、R024（部分退款，含跨租户泄露）、R031（定金尾款服务未接线）、R032（金额迁移冲突）、R038/R039（邮轮下单/提醒因同源问题不可用）、R041/R047/R048/R049/R098（分销/供应商核心结算与追回逻辑正确但零生产接线）、R052（供应商工作台，且新增了更严重的越权方式）、R055（遗留 Banner 隔离）、R059（租户 JWT 密钥未实际用于签名）——**均属于原始报告中的 CRITICAL 级别，均验证为未真正解决**。
2. **本轮修复过程新引入了 8 项 CRITICAL 级问题**，其中 N001（服务无法启动）与 N003（CI 迁移流水线必然失败）意味着系统当前**连基本的可运行/可部署状态都不满足**，这是比 Round 1 报告发现时更根本性的倒退。
3. **多项修复报告中明确宣称"已修复"的问题，经独立验证代码与 Round 1 发现时完全一致，未做任何改动**（R075、R106、R116、R147、R148 等），说明"全部 169 项已处理"的说法本身部分失实，需要对整个修复验收流程的可信度进行制度性反思，而不仅是逐条补修。

## 后续建议（按优先级）

### 阶段一（阻断性，必须最先解决，否则无法继续验证任何其他修复）
1. 修复 N001（路由 panic）——系统当前无法启动。
2. 修复 N003（迁移版本号冲突）、N004（034 重复策略回归）、N005（040 索引冲突）——迁移管道当前完全不可用，且必须先于任何"真实数据库回归测试"生效。
3. 修复 N002（`SET LOCAL` 绑定参数语法错误）——这是本轮新发现中波及面最广的单一缺陷，直接导致订单/支付/产品三大核心域的主要读路径失效。
4. 修复 N006（缺失的迁移列）——MVP 最基本的注册/登录能力当前不可用。

### 阶段二（安全与资金完整性，上线前必须）
1. 真正落实 R001：更换非超级用户数据库角色并验证 `NOBYPASSRLS`；在阶段一 N002 修复后，重新对真实 PostgreSQL 运行完整的跨租户隔离测试。
2. 修复 N007（供应商越权，比原始 R052 更严重）、N008（推广码跨租户）、R055（遗留 Banner 隔离）。
3. 补齐 N013（结算服务接线）、N014（佣金追回接线）、R031 剩余的定金/尾款服务接线——这些是"代码正确但完全不可达"的资金相关核心流程。
4. 修复 N009（管理员改密自锁）。

### 阶段三（功能完整性与真实性）
1. 逐条重新核实本报告标记为"❌ 声称修复但未修复"的条目（R075、R106、R116、R147、R148 等），并追查修复报告为何得出与代码事实不符的结论，建立"修复完成"声明前的强制性运行时验证流程。
2. 补齐关键路径的 `-race` 并发测试（提现、优惠券限领、出游人上限、库存预留）。
3. 建立"从零环境"CI 冒烟测试：真实拉起 PostgreSQL + Redis、跑通全部迁移、启动 `cmd/server` 二进制、对核心端点做黑盒探活——这是本轮全部 8 项 CRITICAL 新增问题共同缺失的一道防线。

### 阶段四（持续改进）
1. 将"GORM 模型字段 ⇔ 迁移列一致性校验"制度化为 CI 强制检查（Round 1 R002 已建议，两轮修复过程中同类问题又出现 3 次）。
2. 建立"新增导出函数是否有非测试调用点"的代码评审检查项，遏制"写代码不接线"模式的反复出现。
3. 补充版本控制的 `.golangci.yml`。

---

## 附录 A：统计口径说明

- "✅ 已修复"：代码变更与原始发现描述的缺陷完全对应，且本轮通过静态阅读、单元测试运行、或真实数据库/并发压测验证行为符合预期，未发现遗留缺口。
- "⚠️ 部分修复"：核心缺陷的主要部分已解决，但存在文档明确指出的次要遗留缺口、不完全覆盖的调用点，或因其他新发现问题导致暂时不可达（本身逻辑判定正确）。
- "❌ 未修复/验证失败"：核心缺陷本质未变、被验证为无效、或产生了与原始缺陷同等严重的新等价缺陷。

## 附录 B：分域详细证据

由于篇幅限制，安全基础设施（R001）、User+Admin、Product、Cruise、Supplier+Distribution 五个域的完整代码证据、复现命令输出、并发测试详情已在审查过程中收集，摘要已体现于第二、三节对应表格的"备注"列。Order+Payment+Visa 与 Marketing+Tenant+Analytics 两个域的完整独立报告（含全部原始命令输出、SQL 复现记录、堆栈跟踪）见：

- `docs/code_review_Round02_order_payment_visa.md`
- `docs/code_review_Round02_marketing_tenant_analytics.md`

---

*报告结束。本报告基于对真实 PostgreSQL 17.7 + Redis 环境、真实编译二进制、真实 `golang-migrate` CLI 工具的实际执行验证，而非仅静态代码审查。所有验证用临时数据库、git worktree、临时测试文件均已在审查完成后清理，未对仓库受版本控制的源文件做任何修改。*
