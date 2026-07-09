-- Migration 063 down: restore the legacy supplier-isolation policies.
-- NOTE: this reintroduces the R009 cross-tenant visibility bug; it is provided
-- only for rollback compatibility in development environments.

BEGIN;

CREATE POLICY product_supplier_isolation ON product
    FOR ALL
    USING (
        supplier_id IS NULL
        OR supplier_id = current_setting('app.current_supplier_id', true)::bigint
        OR current_setting('app.current_user_type', true) = 'admin'
    );

CREATE POLICY order_supplier_isolation ON main_order
    FOR ALL
    USING (
        product_id IN (
            SELECT id FROM product
            WHERE supplier_id IS NULL
               OR supplier_id = current_setting('app.current_supplier_id', true)::bigint
        )
        OR current_setting('app.current_user_type', true) = 'admin'
    );

COMMIT;
