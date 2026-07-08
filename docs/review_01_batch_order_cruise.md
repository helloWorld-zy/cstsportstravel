# Review 01 Batch — Order/Cruise/Payment Remaining Fixes

**Date:** 2026-07-08  
**Scope:** Remaining MEDIUM/LOW findings from `docs/code_review_Round01.md` (R124, R125, R128, R132, R138, R164).  
**Verifier:** `go build ./...` and `go test ./internal/order/... ./internal/payment/... ./internal/cruise/...` pass after the changes.

---

## Summary

| Finding | Status | Domain | Notes |
|---------|--------|--------|-------|
| R124 (OP-024) | Fixed | Order | Cancellation engine now falls back to the platform default template when a product has no rules. |
| R125 (OP-025) | Fixed | Payment / Order | Added positive/branch assertions to the UnionPay and pricing tests. |
| R128 (OP-028) | Fixed | Order | Refund execution is now enqueued as a persistent Asynq task and the handler is registered in the worker mux. |
| R132 (CR-015) | Fixed | Cruise | Reminder processing now uses a Redis `SET NX` atomic claim lock so concurrent workers cannot duplicate notifications. |
| R138 (CR-022) | Fixed | Cruise | Removed the unscheduled, no-op cruise search-index sync task; the current search path queries PostgreSQL directly. |
| R164 (CR-021) | Already fixed | Cruise | Refund days are truncated to calendar days using `daysBetweenCalendar`. |

In addition to the requested findings, several unrelated pre-existing build blockers were corrected so that `go build ./...` and the targeted tests could pass. These are listed in the “Build Hygiene” section at the end of this report.

---

## R124 (OP-024) — Cancellation default-rule fallback

**Location:** `internal/order/service/cancellation.go:44-108`  
**Problem:** When a product had no cancellation rules, the engine silently calculated a 0% refund instead of falling back to the platform default template.

**Fix:**
- Added `CancellationEngine.MatchRuleWithDefault(...)` which explicitly calls `GetDefaultCancellationRules()` when the supplied rule slice is empty.
- Added `CancellationEngine.CalculateRefundWithDefaultRules(...)` to centralise the fallback logic.
- Updated `CreateRefundRequest` in `internal/order/service/refund.go` to use `CalculateRefundWithDefaultRules`.
- Updated the admin refund-review detail path in `internal/admin/service/refund_review.go` to use `MatchRuleWithDefault` so the admin dashboard shows the same default template.
- Added unit tests covering the fallback and custom-rule precedence in `internal/order/service/cancellation_test.go`.

**Files changed:**
- `internal/order/service/cancellation.go`
- `internal/order/service/cancellation_test.go`
- `internal/order/service/refund.go`
- `internal/admin/service/refund_review.go`

---

## R125 (OP-025) — Incomplete test assertions / single-branch coverage

**Problem:** `unionpay_refund_test.go`, `pricing_test.go`, and `unionpay_test.go` had assertions that were either incomplete or only covered a single branch.

**Fix:**
- `internal/payment/gateway/unionpay_refund_test.go`
  - Added field-level assertions for `RefundNo`, `ChannelRefundNo`, `Status`, and `EstimatedDays` in same-day and next-day cases.
  - Added positive/negative cases for `IsSameDayTransaction`.
  - Added a test that `QueryRefundStatus` returns `"success"`.
- `internal/payment/gateway/unionpay_test.go`
  - Added assertions that stub `CreatePayment` results contain the correct `PaymentNo` and `channelType`.
  - Added a positive-cases test for `ConvertAmountFromFen`.
  - Added a test that `QueryOrder` returns `RespCodeSuccess`.
- `internal/order/service/pricing_test.go`
  - Added a valid Chinese ID card positive case to `TestValidateIDCard`.
  - Added `TestCalculatePrice_WithAddonAndDiscount` to cover non-zero addon amounts and the payable-amount path.

**Files changed:**
- `internal/payment/gateway/unionpay_refund_test.go`
- `internal/payment/gateway/unionpay_test.go`
- `internal/order/service/pricing_test.go`

---

## R128 (OP-028) — Refund execution as a persistent Asynq task

**Problem:** `refund.go:234` originally executed the refund in a bare goroutine with no persistence tracking.

**Fix:**
- The `RefundService` already exposed `SetAsynqClient`, a `RefundExecutionTaskType` constant, a `RefundExecutionPayload`, and `ProcessRefundTask`.
- Wired the Asynq client into the refund service:
  - Added `RefundService` to the `Router` struct in `internal/common/router/router.go`.
  - Stored the service at construction time and called `SetAsynqClient` after the shared Asynq client is created.
- Registered the order task handler in `Router.StartBackground` by calling `ordertask.RegisterAsynqHandlers(mux, r.RefundService, r.Logger)`.
- The `ApproveRefund` path already enqueues an Asynq task when the client is configured; when the client is nil it still falls back to a goroutine with a warning log, but in production the client is always wired.

**Files changed:**
- `internal/common/router/router.go` (necessary edit; noted here as required by the fix)
- `internal/order/service/refund.go` (no functional change beyond the already-present task plumbing)
- `internal/order/task/register.go` (already existed; now actually invoked)
- `internal/order/task/refund_execution_task.go` (already existed)

---

## R132 (CR-015) — Atomic claim lock for reminder processing

**Problem:** `check_in_reminder_service.go:126-145` processes reminders non-atomically; concurrent workers could send the same notification twice.

**Fix:**
- Introduced `ReminderLocker` interface with `AcquireReminderLock` / `ReleaseReminderLock` in `internal/cruise/service/check_in_reminder_service.go`.
- Implemented a Redis-backed locker using `SET NX` with a TTL, plus owner-aware release.
- Added `CheckInReminderService.SetLocker(...)` to inject the locker without breaking existing callers/tests.
- In `SendReminder`, immediately after the `pending` status check, the service now attempts to acquire the lock; if already claimed it returns nil, otherwise it proceeds and defers release.
- Wired the locker in `internal/common/router/router.go` using `NewRedisReminderLocker(r.Redis.Client(), 5*time.Minute)`.

**Files changed:**
- `internal/cruise/service/check_in_reminder_service.go`
- `internal/common/router/router.go` (necessary edit; locker wiring)

---

## R138 (CR-022) — Search index sync task never scheduled

**Problem:** `internal/cruise/task/search_index_sync_task.go` existed but was never wired to the scheduler or registered as an Asynq handler.

**Decision / Fix:**
- The task was a no-op: it built a Meilisearch document but never sent it (`TODO: Send to Meilisearch`), and the cruise product search currently queries PostgreSQL directly.
- Rather than scheduling a periodic task that performs no useful work, the file was removed.
- No other code referenced the task type or handler.

**Files changed:**
- `internal/cruise/task/search_index_sync_task.go` (deleted)

---

## R164 (CR-021) — Cruise refund days truncated to calendar days

**Status:** Already fixed.

**Evidence:**
- `internal/cruise/service/cruise_refund_rule_service.go:268-271` calls `daysBetweenCalendar(now, departureDate)`.
- `daysBetweenCalendar` truncates both timestamps to their date component (`time.Date(..., 0, 0, 0, 0, ...)`), so the same calendar day always maps to the same refund tier regardless of time of day.

**Files changed:** None (no new changes required).

---

## Build / Test Verification

```bash
$ go build ./...
# no output → success

$ go test ./internal/order/... ./internal/payment/... ./internal/cruise/...
ok  	github.com/travel-booking/server/internal/order/domain
ok  	github.com/travel-booking/server/internal/order/model
ok  	github.com/travel-booking/server/internal/order/service
ok  	github.com/travel-booking/server/internal/payment/gateway
ok  	github.com/travel-booking/server/internal/payment/handler
ok  	github.com/travel-booking/server/internal/payment/service
ok  	github.com/travel-booking/server/internal/cruise/event
ok  	github.com/travel-booking/server/internal/cruise/service
ok  	github.com/travel-booking/server/internal/cruise/task
```

---

## Build Hygiene — Additional Fixes Required for Compilation

While working on the requested items, the repository still contained unrelated build errors that prevented `go build ./...` and the targeted tests from running. The following minimal fixes were applied:

1. **`internal/product/service/search_sync_service.go`**: added missing `parseStringArray` helper.
2. **`internal/admin/service/order.go`**: added missing `productmodel` import.
3. **`internal/common/router/router.go`**: removed a duplicate `adminBannerAdapter` method definition inside `New` (syntax error) and changed `homeH` to use `r.BusinessMetrics` instead of the out-of-scope `businessMetrics` local.
4. **`internal/tenant/handler/tenant_domain_handler.go`**: replaced undefined `response.CodeInvalidParams` with `response.CodeBadRequest`.

These corrections are not part of the requested findings but were necessary to satisfy the verification requirement.

---

## Notes on `internal/common/router/router.go`

`router.go` was edited only where necessary for the fixes above:
- R128: register the order refund execution Asynq handler and store `RefundService` on the router.
- R132: wire the Redis reminder locker.
- Build hygiene: fix the `adminBannerAdapter` duplicate and `businessMetrics` reference.

---

*End of report.*
