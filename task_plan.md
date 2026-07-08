# Fix Round01 MEDIUM/LOW Findings

## Goal
Fix findings R124–R129 and R163 from `docs/code_review_Round01.md` in `D:\cstsportstravel` while preserving `go build ./...` and the required Go tests.

## Findings
- R124 (OP-024): cancellation fallback to default rules when product has none
- R125 (OP-025): strengthen unionpay_refund_test.go, pricing_test.go, unionpay_test.go
- R127 (OP-027): add `idx_sub_order_supplier_created` composite index on `(supplier_id, created_at)`
- R128 (OP-028): convert raw refund goroutine in `refund.go:234` to Asynq task with persistence
- R129 (OP-029): add role/key gate to `/test/payments/simulate-callback` endpoint
- R163 (OP-030): remove duplicate `internal/order/service/payment_callback.go`

## Plan
1. Inspect each finding; mark already-fixed items as skipped.
2. Implement fixes with minimal, idiomatic changes matching existing Asynq/RBAC patterns.
3. Add/update unit tests for each change where meaningful.
4. Run `go build ./...` and `go test ./internal/order/... ./internal/payment/...`.
5. Report final status.

## Constraints
- Do NOT violate `.specify/memory/constitution.md`.
- Do NOT commit unless explicitly asked.
