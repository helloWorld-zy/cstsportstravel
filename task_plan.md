# Task Plan: Fix Supplier/Distribution Critical/High Findings

## Goal
Fix the remaining CRITICAL/HIGH security and business-logic findings in the supplier/distribution modules, then build and add tests.

## Findings to Address
- [ ] R045 (CRITICAL): sensitive-field encryption in application handlers
- [ ] R047 (CRITICAL): settlement tiered approval (1万/5万 thresholds)
- [ ] R048 (CRITICAL): settlement payment step cannot skip approval
- [ ] R049 (CRITICAL): settlement generation aggregates real order/refund/commission data
- [ ] R051 (CRITICAL): supplier withdrawal API is fully implemented
- [ ] R052 (CRITICAL): supplier workspace order/product queries with ownership checks
- [ ] R093 (HIGH): anti-fraud checks wired into CreateOrder
- [ ] R098 (HIGH): incremental commission recovery based on cumulative refund
- [ ] R143 (MEDIUM): consistent rounding strategy in recovery/commission services
- [ ] R167 (LOW): supplier commission rule ScopeID validation

## Constraints
- Amounts must use integer fen in business logic.
- No constitution MUST violations.
- `go build ./...` must pass.
- Add relevant unit tests.

## Phases
1. R045, R167, R093, R143 — quick fixes + validation in existing handlers/services.
2. R047, R048, R049 — settlement service logic and dependency injection.
3. R051 — supplier withdrawal model, repository, handler, DI.
4. R052 — workspace order/product handler queries and DI.
5. Tests and build verification.
6. Summary report.
