# Proposed MySQL development and test isolation

No database, user, schema, migration or seed was created in Phase 2.

## Provisioning order

1. Prefer a dedicated local MySQL instance for Go. If sharing the MySQL server, use the designated development database `mahi-go-crm` and a separate test database such as `mahi-go-crm-test` and separate credentials limited to each database. Keep migration privileges separate from application access. Do not copy Laravel credentials or reuse a Laravel connection as a fallback.
2. Configure Go via ignored local environment files. Reject missing configuration. Before any schema change, compare the selected host, port and SELECT DATABASE() to the intended target. Require the exact test database for destructive test setup. Prove the guard rejects mismatches using simulated inputs.
3. Use versioned migrations. Disable automatic schema synchronization. Rebuild only the required tables using the [metadata](schema.md) and original Laravel migrations. Verify defaults, collation, unsigned widths, indexes, nullability and referential actions against the live metadata before declaring parity. All 86 recorded migration names matched the 86 source filenames. Matching names alone cannot establish identical DDL.
4. Use generated fixtures only. Keep email, AI, imports, workers and webhooks disabled. Use separate Go development and test Redis namespaces if caching is introduced. Never consume serialized PHP jobs.
5. Run migrations on an empty test database, verify the second run is a no-op, compare metadata, run integration tests, roll back on the disposable test database and reapply. For local development, take a snapshot before upgrades. Keep the Laravel site unchanged throughout.

## First schema slice

| Order | Tables | Contract to test |
|---|---|---|
| 1 | roles, groups | All and custom permissions, null and empty JSON, valid role references |
| 2 | users | Required role, email uniqueness, nullable password, status, view_permission and remember token |
| 3 | user_groups | Membership visibility and cascade removal. Test duplicate members across groups |
| 4 | core_config | Locale lookup and fallback once Admin rendering depends on it |
| Later | user_password_resets, personal_access_tokens | Explicit reset and API flows with their own expiry tests |

Use Laravel-generated synthetic bcrypt hashes for compatibility tests. The settings controller uses bcrypt. Include disabled, null-password, no-menu, restricted dashboard, global, group and personal accounts. Distinguish login errors without logging secrets. Use a dedicated cookie such as mahi_go_crm_session. Ports alone do not isolate cookies.

## Compatibility cases beyond identity

- AdminServiceProvider maps leads, organizations, persons, products, quotes and warehouses to polymorphic entities. Attribute values are unique per entity type, entity ID and attribute ID. Preserve the separate unique_id constraint. Match text and CSV selections, integer lookups, date and datetime fields, boolean defaults, JSON contact details and price storage. Test empty and absent values separately.
- Lead Stage maps to lead_pipeline_stages. The older lead_stages table also exists. Deleting a referenced pipeline cascades to leads, while deleting an individual pipeline stage sets the lead stage reference to null. Verify both using synthetic fixtures only.
- Keep lead_value as decimal(12,4) and preserve each quote and product column's actual scale. Avoid binary floating point for currency calculations. Distinguish lead_products from the product catalog and lead_quotes from quote_items.
- The reports table uses bigint identifiers and JSON entity references. Verify logical links separately from declared foreign keys. Preserve data types even where an ORM would infer different defaults.
