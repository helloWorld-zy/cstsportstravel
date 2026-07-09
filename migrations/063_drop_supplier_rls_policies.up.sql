-- Migration 063: Remove legacy supplier-isolation RLS policies (R009)
--
-- Migration 007 originally added product_supplier_isolation / order_supplier_isolation
-- policies that do not account for tenant_id. When migration 023/024 later added
-- tenant_isolation policies, the OR-combination of the two meant that any product
-- with supplier_id IS NULL (the majority of domestic group tours) was visible to
-- every tenant, and any order linked to such a product was similarly exposed.
--
-- Supplier-scoped access is already enforced at the application layer by
-- internal/shared/middleware/supplier_isolation.go and the explicit
-- .Where("tenant_id = ? AND supplier_id = ?", ...) clauses in repository code.
-- Keeping these legacy policies at the DB layer only creates a cross-tenant data
-- leak and runtime errors when app.current_supplier_id / app.current_user_type
-- are not set (N002 follow-up).

BEGIN;

DROP POLICY IF EXISTS product_supplier_isolation ON product;
DROP POLICY IF EXISTS order_supplier_isolation ON main_order;

COMMIT;
