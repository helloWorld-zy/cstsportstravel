# Round 01 剩余产品域问题整改报告

## 执行摘要

本次修复针对 `docs/code_review_Round01.md` 中标记为 MEDIUM/LOW 且尚未完成的 8 项产品域相关发现（R117、R118、R123、R156、R157、R158、R159、R161、R162）。所有修改已使 `go build ./...` 通过，且 `go test ./internal/product/...` 全部通过。其中 `internal/common/router/router.go` 因 R158/R159 需要注入 banner 适配器与首页兜底指标，按要求进行了编辑并在此说明。

## 发现项修复详情

### R117 (PR-014) — 评价维度评分字段与汇总

- **状态**：已修复
- **说明**：模型 `internal/product/model/product.go` 已包含 `service_rating/itinerary_rating/accommodation_rating/transport_rating/guide_rating` 字段；迁移 `migrations/052_review_dimensions_and_indexes.up.sql` 已经存在这些列。本次完成代码层暴露：
  - 在 `ReviewSummary` 与 `ReviewSummaryResponse` 中增加各维度平均分字段。
  - 在 `GetReviewSummary` 中通过 `AVG(...)` 一次性计算各维度平均分。
  - 在 `SubmitReviewInput` 与 `SubmitReview` 中支持接收并持久化各维度评分，同时校验 1-5 分。
- **涉及文件**：
  - `internal/product/repository/review_repo.go`
  - `internal/product/service/review.go`
  - `internal/product/service/product.go`

### R118 (PR-015) — 签证材料模板死代码

- **状态**：已修复
- **说明**：`VisaMaterialTemplateRepository` 中的 `FindByCountryAndOccupation` 与 `FindRequiredByCountryAndOccupation` 在产品域与 order 域均无调用，属于死代码，已删除。保留仍被出境游详情使用的 `FindByCountry` 以及写操作。
- **涉及文件**：
  - `internal/product/repository/visa_template_repo.go`

### R123 (PR-024) — 伪测试重写为真实仓库调用

- **状态**：已修复
- **说明**：
  - `country_repo_test.go` 重写为使用真实 `CountryRepository` 的测试，覆盖 `FindAll`、`FindByVisaType`、`FindByID`、`ContinentTree`、`FindByIDsWithPreload` 与状态过滤。
  - `search_fallback_repo_test.go` 删除仅校验 struct 字段的伪测试，新增/保留真实 `SearchFallbackRepo.Search` 调用，包括默认分页、价格排序、默认排序、热度排序与 `origin_city` 过滤。
  - 补充 `product_repo_test.go` 的测试库 schema，新增 `country` 表；`seedProduct` 使用原子计数器避免 `product_no` 唯一冲突。
- **涉及文件**：
  - `internal/product/repository/country_repo_test.go`
  - `internal/product/repository/search_fallback_repo_test.go`
  - `internal/product/repository/product_repo_test.go`

### R156 (PR-026) — 护照有效期校验共享化

- **状态**：已修复
- **说明**：原先 `product`、`order`、`cruise` 三个域各自实现护照到期日校验。新增 `internal/shared/validation/passport.go`，统一为 `PassportExpiryValid(passportExpiry, returnDate, requiredMonths)`，并替换以下位置：
  - `internal/product/service/outbound.go` 的 `ValidatePassportExpiry`（改为返回 bool 的包装）。
  - `internal/order/model/passport.go` 的 `ValidateExpiry`。
  - `internal/order/service/order.go` 的 `validateOutboundPassports`。
  - `internal/order/handler/passport_handler.go` 的 `ValidatePassportExpiry`。
  - `internal/cruise/service/guest_validation_service.go` 的 `ValidatePassportExpiry`。
- **涉及文件**：
  - `internal/shared/validation/passport.go`（新增）
  - `internal/product/service/outbound.go`
  - `internal/order/model/passport.go`
  - `internal/order/service/order.go`
  - `internal/order/handler/passport_handler.go`
  - `internal/cruise/service/guest_validation_service.go`

### R157 (PR-027) — parseStringArray 重复提取

- **状态**：已修复
- **说明**：将 `product.go` 中的 `parseStringArray`、`homepage.go` 中的 `parseStringArraySafe`，以及 `search_sync_service.go` 中重复的定义统一提取为 `internal/shared/utils.ParseStringArray`。并在上述文件内替换调用，删除本地重复函数。
- **涉及文件**：
  - `internal/shared/utils/json.go`（新增）
  - `internal/product/service/product.go`
  - `internal/product/handler/homepage.go`
  - `internal/product/service/search_sync_service.go`

### R158 (PR-028) — 产品 handler 解耦 admin model

- **状态**：已修复
- **说明**：`internal/product/handler/homepage.go` 原直接 import `internal/admin/model` 并使用 `adminmodel.HomepageBanner`。已重构为：
  - 在产品 handler 内定义产品域 `BannerFinder` 接口与 `HomepageBanner` 结构体。
  - 在 `internal/common/router/router.go` 中新增 `adminBannerAdapter` 实现该接口，将 admin 仓库返回的 banner 转换为产品域类型后注入 handler。
- **涉及文件**：
  - `internal/product/handler/homepage.go`
  - `internal/common/router/router.go`（按要求说明编辑）

### R159 (PR-029) — 首页兜底内容增加指标与日志

- **状态**：已修复
- **说明**：`HomepageHandler` 在 banners 与 destinations 取 DB 失败或结果为空时返回硬编码兜底。本次：
  - 在 `BusinessMetrics` 新增 `homepage_fallbacks_total` 计数器（按 `component` 标签区分 `banner`/`destination`）。
  - `HomepageHandler` 新增 `metrics` 依赖，兜底触发时调用 `IncHomepageFallback` 并保留 `Warn` 日志。
  - `router.go` 将 `r.BusinessMetrics` 注入 `NewHomepageHandler`。
- **涉及文件**：
  - `internal/common/middleware/metrics.go`
  - `internal/product/handler/homepage.go`
  - `internal/common/router/router.go`（按要求说明编辑）

### R161 (PR-031) — 产品域表 TIMESTAMP 统一为 TIMESTAMPTZ

- **状态**：已修复
- **说明**：原 `migrations/002_create_products.up.sql` 中 `category`、`product`、`itinerary`、`departure_date`、`price_rule`、`refund_rule`、`product_review`、`destination` 等表使用 `TIMESTAMP`。新增迁移 `migrations/059_product_timestamptz.up.sql`，使用 `ALTER COLUMN ... TYPE TIMESTAMPTZ USING ... AT TIME ZONE 'UTC'` 进行无损转换，避免破坏现有数据；同时提供 down 迁移回退。
- **涉及文件**：
  - `migrations/059_product_timestamptz.up.sql`（新增）
  - `migrations/059_product_timestamptz.down.sql`（新增）

### R162 (PR-032) — 移除 dead 的 ADD COLUMN DEFAULT 语句

- **状态**：已修复
- **说明**：`migrations/043_outbound_tables.up.sql` 第 38 行对已存在的 `product_type` 列执行 `ADD COLUMN IF NOT EXISTS ... DEFAULT 'domestic_group'`，为 dead 语句。已删除该语句。同步更新 down 迁移，不再 `DROP COLUMN product_type`（该列属于 `002_create_products.up.sql`）。
- **涉及文件**：
  - `migrations/043_outbound_tables.up.sql`
  - `migrations/043_outbound_tables.down.sql`

## 验证结果

```
$ go build ./...
(no output)

$ go test ./internal/product/...
ok  github.com/travel-booking/server/internal/product/handler
ok  github.com/travel-booking/server/internal/product/model
ok  github.com/travel-booking/server/internal/product/repository
ok  github.com/travel-booking/server/internal/product/service
```

受影响的其他包（`internal/order/model`、`internal/cruise/service`）单测也重新以 `-count=1` 运行并通过。

## 备注

- 本次修复范围严格按用户指定的 Round 01 剩余 MEDIUM/LOW 产品域发现执行，未处理其他 CRITICAL/HIGH 项。
- `internal/common/router/router.go` 的编辑仅用于 R158（banner 适配器）和 R159（指标注入），未改动路由注册逻辑。
