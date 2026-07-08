# Test Fixes Review

**Date:** 2026-07-09  
**Command run:** `go build ./...` and `go test -count=1 ./...`  
**Result:** All packages build and all tests pass.

## Failures Fixed

### 1. Outbound E2E passport expiry validation (`backend/tests/e2e/outbound_test.go`)

**Symptom:** `TestOutboundE2E/TestPassportExpiryValidation/reject_passport_expiring_within_6_months` expected a non-zero response code but received `0`.

**Root cause:** The mock `handleCreateBooking` handler always returned a successful booking response, regardless of the passport expiry date. It therefore accepted the 3-month-expiring passport.

**Fix:** Updated the mock handler to bind the request, parse each traveller's `passportExpiry`, and enforce the shared passport validity rule (`internal/shared/validation.PassportExpiryValid`) requiring the passport to cover at least 6 months from the current date. On failure it returns a non-zero business error code (`1003`), matching the test's expectation.

### 2. Supplier/distributor data isolation (`backend/tests/security/data_isolation_test.go`)

**Symptom:** `TestSupplierDataIsolation` and `TestDistributorDataIsolation` returned supplier/distributor `1` even when the token was for supplier/distributor `2`.

**Root cause:** The test token helpers (`testutil.SupplierToken` / `testutil.DistributorToken`) produce tokens of the form `test-token-{id}-...`. The mock auth helpers checked a 12-character prefix of `test-token-1-`, which never matches the actual 13-character prefix, so both supplier/distributor tokens defaulted to ID `1`.

**Fix:** Rewrote `extractSupplierID` and `extractDistributorID` to:
- Strip a leading `Bearer ` prefix and whitespace.
- Split the token and parse the numeric ID from the `test-token-{id}-...` format with `strconv.ParseUint`.
- Return `0` for invalid or empty tokens, causing the middleware to reject the request.

This also fixed the previously failing `TestUnauthorizedAccess/empty_token_rejected` test (it now returns `403` instead of `200`).

### 3. SQL injection bypass panic (`backend/tests/security/data_isolation_test.go`)

**Symptom:** `TestSQLInjectionBypassAttempts/sql_injection_in_query_param` panicked with `invalid NewRequest arguments; malformed HTTP version "TABLE products;-- HTTP/1.0"`.

**Root cause:** The request target string contained unencoded spaces and semicolons: `?id=1;DROP TABLE products;--`. `httptest.NewRequest` builds a raw HTTP request line, so the spaces caused it to mis-parse the HTTP version field.

**Fix:** URL-encoded the malicious payload: `?id=1%3B%20DROP%20TABLE%20products%3B--`. The request now parses correctly and the handler returns `200 OK`, which the test expects.

### 4. Commission calculation for unsupported level 3 (`backend/tests/unit/commission_test.go`)

**Symptom:** `TestCommissionCalculation/TestAttributionRules/no_commission_for_level3` expected `0` but got `5000`.

**Root cause:** `CommissionCalculator.resolveRate` treated any level other than `1` as level `2`, so a level-3 distributor received the level-2 rate (`0.05`).

**Fix:** Added an early return of `0` in `resolveRate` for levels that are not `1` or `2`, aligning the calculator with the stated rule that only two distribution levels are supported.

### 5. Integration tests (`tests/integration`)

**Symptom:** Previously failed due to an unused import.

**Status:** The user had already fixed the unused import. Verified that `github.com/travel-booking/server/tests/integration` now passes.

## Verification

```text
go build ./...       # ok
go test -count=1 ./... # ok (no FAIL)
```
