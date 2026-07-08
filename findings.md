# Findings

## Files already reviewed
- `internal/product/repository/product_repo.go` — uses RLS session helper + explicit tenant_id WHERE; R072 sort uses correlated subquery already, but may not be efficient/portable; R074 departure_date filter present; needs tests.
- `internal/product/service/search_sync_service.go` — hardcoded index `products`; no tenant_id; no async triggers; sync methods need per-tenant index.
- `internal/product/handler/search_handler.go` — `buildMeiliFilter` uses fmt.Sprintf with user input strings; no tenant filter.
- `internal/product/repository/search_fallback_repo.go` — sorts by `adult_price` but SELECT list does not include it; missing JOIN on departure_date.
- `internal/product/service/product.go` — departure_date filter wired to repository; parseStringArray is local duplicate.
- `internal/product/service/inventory.go` — two-phase lock logic present; needs concurrency tests.
- `internal/shared/search/tenant_search.go` — has index naming helpers but no client integration.

## Open questions / needs more info
- Exact migration file conventions and numbering scheme.
- Whether an Asynq client/enqueue helper exists in the codebase.
- Whether user domain currently has any tests or test DB setup.
- Whether wechat/realname/user services currently compile (need to inspect).
