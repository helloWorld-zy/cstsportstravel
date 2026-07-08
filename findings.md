# Round01 MEDIUM/LOW Fix Findings Log

## Initial State
- `go build ./...` succeeds (no compiler errors at start).
- `internal/order/service/cancellation.go` falls back to 0% refund when `product.RefundRules` is empty.
- Test files have weak assertions / single-branch coverage.
- `migrations/003_create_orders.up.sql` has only `idx_sub_order_main` on sub_order.
- `internal/order/service/refund.go:304` launches `go s.executeRefund(...)` with no persistence tracking.
- `internal/common/router/router.go:420-422` test callback mock endpoint only gated by `Server.Mode == "test"`.
- `internal/order/service/payment_callback.go` is unreferenced duplicate of canonical `internal/payment/service/payment.go` callback logic.

## Decisions
- R124: Use default template only when product has no rules; keep 0% when product has rules but none match.
- R128: Convert raw goroutine to Asynq persistent task; inject `*asynq.Client` into `RefundService` with a nil-safe fallback (logs warning and skips enqueue).
- R129: Add `AuthRequired` + handler-level role/key check using existing `middleware.HasRole("admin")` and `X-Test-Key` against `r.Config.Signing.Secret`.
- R163: Delete duplicate file; no references found.
