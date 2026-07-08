# Review 01 Batch — Distribution + Marketing + Tenant Fixes

**Scope**: R100/R105/R107/R108/R109/R141/R142/R143/R145/R146/R148/R149/R150/R153/R167 from `docs/code_review_Round01.md`.
**Date**: 2026-07-08

---

## R100 (SD-023) — `cmd/distribution-service/main.go` wired to real distribution routes

**Status**: already-fixed

`cmd/distribution-service/main.go` already imports `internal/distribution/handler` and calls `distributionhandler.RegisterDistributionRoutes(v2, db, jwtAdapter{jwtManager}, enc, log, payRepo)`.

**Files changed**: none

---

## R105 (MTA-021) — finance report hardcoded zeros replaced with real queries

**Status**: fixed

Added a real supplier-cost query on `settlement_statement` and wired it into `GetGrossProfit`. The service now uses actual settlement cost when available and falls back to the previous estimate only when no real cost data exists.

**Files changed**:
- `internal/marketing/repository/finance_report_repo.go` — added `GetGrossProfitCostByDimension`
- `internal/marketing/service/finance_report_service.go` — `GetGrossProfit` now queries real cost
- `internal/marketing/service/finance_report_service_test.go` — updated mock + added `TestFinanceReportService_GetGrossProfit_RealCost`

---

## R107 (MTA-024) — public marketing endpoints anonymous tenant resolution middleware

**Status**: already-fixed

`internal/marketing/handler/tenant_middleware.go` already implements `TenantResolutionMiddleware` that reads `X-Tenant-ID`, `X-Tenant-Domain`, and `Host` (with port stripping) and writes the resolved `tenant_id` to the Gin context. It is already applied to `/api/v1/marketing/public/*` in `internal/marketing/handler/router.go`.

**Files changed**: none

---

## R108 (MTA-025) — `internal/shared/cache/tenant_cache.go` test coverage

**Status**: fixed

The marketing coupon handler already uses `TenantCache` for the per-device claim key. Added a dedicated unit test for `TenantCache` covering key generation, Set/Get/Delete, DeleteByTenant, and brand-config helpers.

**Files changed**:
- `internal/shared/cache/tenant_cache_test.go` (new)

---

## R109 (MTA-031) — tenant and marketing handler/service tests

**Status**: fixed

The required three paths are now covered:

1. **Tenant init/retry** — already covered by `internal/tenant/service/tenant_init_service_test.go` (`TestTenantInitService_Initialize_Success`, `TestTenantInitService_Initialize_Timeout`, `TestTenantInitService_Retry`).
2. **Coupon claim** — new handler test `TestCouponDistributionHandler_ClaimCoupon` and device-cache test `TestCouponDistributionHandler_ClaimCoupon_UsesTenantCache`.
3. **Banner update** — already covered by `internal/marketing/service/banner_service_test.go` (`TestBannerService_Update_TenantIsolation`).

**Files changed**:
- `internal/marketing/handler/coupon_distribution_handler_test.go` (new)

---

## R141 (SD-025) — tenant_id filtering in distributor/commission repositories

**Status**: fixed

Added tenant isolation to repository methods that previously queried globally:

- `DistributorRepository.FindByDistributorNo`, `FindByInviteCode`, `GenerateDistributorNo`, `GenerateInviteCode`
- `WithdrawalRepository.FindByID`, `FindByDistributorID`, `UpdateStatus`, `GenerateWithdrawalNo`

All callers in handlers and services were updated to pass the tenant ID. `tenantID == 0` is treated as "all tenants" for the few public/legacy call sites that lack a tenant context.

**Files changed**:
- `internal/distribution/repository/distributor_repo.go`
- `internal/distribution/repository/commission_repo.go`
- `internal/distribution/service/tracking_service.go`
- `internal/distribution/handler/application_handler.go`
- `internal/distribution/handler/audit_handler.go`
- `internal/distribution/handler/withdrawal_handler.go`
- `internal/distribution/handler/admin_withdrawal_handler.go`

---

## R142 (SD-026) — unique-constraint conflict handling on promotion link creation

**Status**: already-fixed

`internal/distribution/handler/promotion_handler.go:105-112` already catches the insert error, re-queries the existing link, and returns it gracefully instead of a 500.

**Files changed**: none

---

## R143 (SD-027) — unify rounding strategy to `math.Round`

**Status**: already-fixed

`commission_service.go` uses `domain.RoundFen` (which calls `math.Round`), and `recovery_service.go` line 138 already uses `int64(math.Round(...))`. Both paths therefore round to the nearest fen.

**Files changed**: none

---

## R145 (MTA-009) — tenant_id filter in coupon analytics queries

**Status**: already-fixed

`internal/marketing/handler/coupon_analytics_handler.go:55-62` already includes `tenant_id = ? AND coupon_id = ?` in all claim-count and GMV queries.

**Files changed**: none

---

## R146 (MTA-015) — multiple custom domains per tenant

**Status**: fixed

Added a `tenant_domain` table to support multiple domains per tenant. Added model, repository, handler, and route registration under `/api/v1/platform/tenants/:id/domains`. Added tests covering create/list, primary-domain uniqueness, and delete.

**Files changed**:
- `migrations/055_tenant_domains.up.sql` (new)
- `migrations/055_tenant_domains.down.sql` (new)
- `internal/tenant/model/tenant_domain.go` (new)
- `internal/tenant/repository/tenant_domain_repo.go` (new)
- `internal/tenant/handler/tenant_domain_handler.go` (new)
- `internal/tenant/handler/router.go` — registered domain routes
- `internal/tenant/handler/tenant_domain_handler_test.go` (new)

---

## R148 (MTA-026) — atomic inventory deduction for promotions

**Status**: already-fixed

`internal/marketing/service/activity_engine.go` already exports `DeductActivityStock`, which performs a conditional `UPDATE` on `promotion_activity` with `used_stock + ?` and `activity_stock - used_stock >= ?`, returning `ErrNoActivityStock` when no rows are affected.

**Files changed**: none

---

## R149 (MTA-028) — conditional UPDATE with tenant_id in banner/recommendation services

**Status**: already-fixed

`internal/marketing/service/banner_service.go:57-65` and `internal/marketing/service/recommendation_service.go:59-67` already use `Model(...).Where("tenant_id = ? AND id = ?", ...).Updates(...)` and check `RowsAffected` to enforce tenant isolation.

**Files changed**: none

---

## R150 (MTA-029) — `RecommendationIDList` jsonb Scan/Value

**Status**: already-fixed

`internal/marketing/domain/recommendation.go` already defines `RecommendationIDList` with `Value()` and `Scan()` methods, so the JSONB column is serialized correctly.

**Files changed**: none

---

## R153 (UA-021) — `internal/admin/service/order.go` ListOrders subquery → JOIN

**Status**: fixed

Replaced the post-query batch product lookup with a `LEFT JOIN product` in the main query, selecting `product.product_name` into a local `orderWithProduct` struct. This removes the separate `IN (...)` product batch query and the `productmodel` import.

**Files changed**:
- `internal/admin/service/order.go`

---

## R167 (SD-029) — supplier commission rule `ScopeID` validation

**Status**: already-fixed

`internal/supplier/handler/commission_handler.go:49-52` already validates that `ScopeID` is required for non-`global` scope types.

**Files changed**: none

---

## Verification

```bash
go build ./...
go test ./internal/distribution/... ./internal/marketing/... ./internal/tenant/... ./internal/supplier/...
```

Both commands pass.

**Constitution compliance notes**:
- AES-256-GCM encryption path unchanged; no secrets added.
- No superuser/RLS bypass changes; tenant filtering remains at the application layer as required.
- New migration follows the existing `golang-migrate` naming convention used in the repo (`055_*`).
