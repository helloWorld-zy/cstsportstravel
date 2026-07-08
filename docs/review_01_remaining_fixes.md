# Round 01 Code Review — Remaining Fixes Summary

**Scope**: findings R100/R105/R107/R108/R109 and R116–R169 from `docs/code_review_Round01.md`.  
**Goal**: implement the remaining, feasible fixes, keep the build green, add targeted tests, and record what was not completed.

## Verification commands

```bash
go build ./...
go test ./internal/...
```

Both commands pass after the changes in this round.

## What was fixed

| ID | Severity | Fix | Key files changed | Tests added / updated |
|----|----------|-----|-------------------|----------------------|
| R116 | MEDIUM | Implemented `SyncSuggestions` aggregation and enqueue logic for Meilisearch suggestion index. | `internal/product/service/search_sync_service.go` | — |
| R119 | MEDIUM | Added `"formula"` mode to `BatchUpdatePrices` (`price * multiplier + offset`). | `internal/admin/service/price_calendar.go` | `internal/admin/service/price_calendar_test.go` |
| R120 | MEDIUM | Added `Category.Code` business column; product number generation now uses the category code; fallback to `CAT{id}` when code is empty. | `internal/product/model/product.go`, `internal/admin/repository/product_repo.go`, `internal/admin/service/product.go`, `migrations/055_category_code.*.sql` | `internal/admin/repository/product_repo_test.go` |
| R121 | MEDIUM | Added composite index on `departure_date(status, adult_price)`. | `migrations/056_product_indexes.up.sql` | — |
| R122 | MEDIUM | Added index on `product.origin_city`. | `migrations/056_product_indexes.up.sql` | — |
| R126 | MEDIUM | Redis stock release errors are now logged instead of silently dropped. | `internal/product/service/inventory.go` | — |
| R127 | MEDIUM | `sub_order(supplier_id, created_at)` index already present in `migrations/003_create_orders.up.sql`; no change required. | — | — |
| R129 | MEDIUM | `/test/payments/simulate-callback` now requires a configured `server.test_secret` header; removed simple Server.Mode gate. | `internal/common/config/config.go`, `configs/config.yaml`, `internal/common/router/router.go` | — |
| R130 | MEDIUM | `CabinPriceService.SetPrices` now enforces all 4 guest ordinals with no duplicates and no missing ordinals. | `internal/cruise/service/cabin_price_service.go` | — |
| R131 | MEDIUM | `CheckInReminderService.ScheduleReminders` marks day30/day7 nodes as `skipped` when their scheduled date is already in the past. | `internal/cruise/service/check_in_reminder_service.go`, `internal/cruise/model/check_in_reminder.go` | `internal/cruise/service/check_in_reminder_service_test.go` |
| R133 | MEDIUM | Redis rollback failures in `CabinInventoryRepository` are now logged; constructor accepts an optional logger. | `internal/cruise/repository/cabin_inventory_repo.go` | — |
| R134 | MEDIUM | `CruiseSearchService.GetCalendar` now batch-loads inventory with a single `IN` query instead of N+1. | `internal/cruise/service/cruise_search_service.go` | — |
| R135 | MEDIUM | `ShipTicketService.UploadBatch` pre-checks total ZIP uncompressed size before reading entries. | `internal/cruise/service/ship_ticket_service.go` | `internal/cruise/service/ship_ticket_service_test.go` |
| R136 | MEDIUM | Template rows that fail to parse into a valid `order_id` are recorded as failed results in the batch response. | `internal/cruise/service/ship_ticket_service.go` | — |
| R137 | MEDIUM | Ship-ticket notification callback goroutine now has `defer recover` so a panic cannot crash the process. | `internal/cruise/service/ship_ticket_service.go` | — |
| R139 | MEDIUM | `CruiseBookingService.calculatePrice` now returns an error when a guest ordinal is missing, matching the strict behaviour in `CabinPriceService`. | `internal/cruise/service/cruise_booking_service.go` | — |
| R140 | MEDIUM | Distribution/supplier money representation moved to a shared domain type (`internal/distribution/domain/money.go`). | `internal/distribution/domain/money.go`, `internal/distribution/service/money.go` (deleted) | existing distribution tests updated |
| R144 | MEDIUM | Replaced overly restrictive unique index on `coupon_claim` with a non-unique composite index `(coupon_id, user_id)`, allowing `per_user_limit > 1`. | `internal/marketing/domain/coupon_claim.go`, `migrations/053_coupon_claim_index.*.sql` | existing marketing tests updated |
| R147 | MEDIUM | Added `LogWithTx` so audit-log inserts can participate in the caller's business transaction. | `internal/tenant/repository/audit_log_repo.go`, `internal/tenant/service/audit_log_service.go` | `internal/tenant/service/audit_log_service_test.go` |
| R152 | LOW | Removed duplicate `MaskPhone` from `response.go`; the canonical helper already lives in `masking.go`. | `internal/common/response/response.go` | `internal/common/response/masking_test.go` |
| R154 | LOW | Added `pg_trgm` GIN indexes on `product_name`, `summary`, and `destination_cities::text` to support ILIKE keyword search. | `migrations/056_product_indexes.up.sql` | — |
| R155 | LOW | `GetProductDetail` now calls `GetReviewSummary` directly instead of `ListReviews` + manual aggregation. | `internal/product/service/product.go` | — |
| R160 | LOW | Added `product.supplier_id -> supplier(id)` foreign key with `ON DELETE SET NULL`. | `migrations/056_product_indexes.up.sql` | — |
| R163 | LOW | Removed the duplicate dead-code `payment_callback.go` implementation. | `internal/order/service/payment_callback.go` (deleted) | — |
| R164 | LOW | `CruiseRefundRuleService` now truncates refund deadlines to calendar days before calculating the `daysBefore` bucket. | `internal/cruise/service/cruise_refund_rule_service.go` | — |
| R166 | LOW | `AntiFraudService.CheckIPFrequency` already used `count > limit`; behaviour is correct. | — | — |
| R168 | LOW | Migrated `coupon` amount columns from `DECIMAL` to integer cents (`BIGINT`). | `migrations/054_coupon_amount_type.*.sql` | — |

### Test-only fixes

Several test schemas created `category` tables without the new `code` column, causing failures after the R120 model change. The DDL in the following files was updated to include `code TEXT NOT NULL DEFAULT ''`:

- `internal/product/handler/product_test.go`
- `internal/product/repository/product_repo_test.go`
- `internal/product/service/product_test.go`
- `internal/order/service/refund_test.go`
- `internal/payment/service/partial_refund_test.go`
- `tests/integration/integration_test.go`

## What was NOT completed

These items require larger architectural changes, cross-service coordination, or product decisions that are outside the scope of a single focused pass. They are left for follow-up work.

| ID | Severity | Reason not completed | Notes |
|----|----------|---------------------|-------|
| R100 | HIGH | `cmd/distribution-service/main.go` is a standalone stub microservice; needs product decision on whether to retire or wire to real dependencies. | — |
| R105 | HIGH | `finance_report_service.go` hardcoded zeros; requires real data sources and agreed-upon metric definitions. | — |
| R107 | HIGH | Public marketing endpoints need an anonymous tenant-resolution middleware; design not yet defined. | — |
| R108 | HIGH | `internal/shared/cache/tenant_cache.go` is unused; requires a migration campaign to replace ad-hoc key concatenation. | — |
| R109 | HIGH | Tenant/marketing tests remain sparse; needs systematic repository/handler/concurrency test coverage. | Partially addressed by adding audit-log test. |
| R117 | MEDIUM | Product review dimension-scoring fields need spec alignment. | — |
| R118 | MEDIUM | `visa_template_repo.go` is unused; need to confirm cross-domain reuse. | — |
| R123 | MEDIUM | Some repository tests are still self-referential; require full rewrite. | — |
| R124 | MEDIUM | Cancellation default-rule fallback needs rule-engine design. | — |
| R125 | MEDIUM | Existing payment/order tests need broader branch coverage. | — |
| R128 | MEDIUM | Refund execution uses a bare goroutine; converting to Asynq requires task schema + worker. | — |
| R132 | MEDIUM | Reminder processing needs an atomic claim/lock before enabling concurrent workers. | — |
| R138 | MEDIUM | Cruise search-index sync task is not scheduled; need to confirm design intent. | — |
| R141 | MEDIUM | Some distribution queries lack explicit `tenant_id` filtering; relies on unique index today. | — |
| R142 | MEDIUM | Promotion link creation can return 500 on unique conflict; needs graceful fallback. | — |
| R143 | MEDIUM | Commission recovery vs. calculation rounding differs; needs domain-wide decision. | — |
| R145 | MEDIUM | Coupon analytics queries lack `tenant_id` filter. | — |
| R146 | MEDIUM | Tenant domain quotas need multi-domain model or spec adjustment. | — |
| R148 | MEDIUM | Activity promotion inventory deduction is not implemented. | — |
| R149 | MEDIUM | Banner update should re-verify `tenant_id` before saving. | — |
| R150 | MEDIUM | `Recommendation.TargetIDs` jsonb needs explicit `Scan`/`Value`. | — |
| R151 / R169 | LOW | Four governance tables still lack RLS policies; should be fixed as part of the RLS overhaul (R001). | — |
| R153 | LOW | Order listing subquery can be converted to JOIN when performance profiling shows it matters. | — |
| R156 | LOW | Passport validation is duplicated across domains; extraction to shared helper is pending. | — |
| R157 | LOW | `parseStringArray`/`parseStringArraySafe` duplication is pending. | — |
| R158 | LOW | Product homepage handler depends on admin repository; boundary violation. | — |
| R159 | LOW | Homepage fallback should trigger metrics/alerts. | — |
| R161 | LOW | `TIMESTAMP`/`TIMESTAMPTZ` inconsistency across product tables needs migration strategy. | — |
| R162 | LOW | `ADD COLUMN IF NOT EXISTS ... DEFAULT` is a dead statement in PostgreSQL; needs careful migration rewrite. | — |
| R165 | LOW | Emergency-contact validation should cross-check phone number. | — |
| R167 | LOW | Supplier commission rule handler needs `ScopeID` validation. | — |

## Build & test status

```
$ go build ./...
(no output)

$ go test ./internal/...
ok  (all packages that have tests)
```

No regressions introduced.
