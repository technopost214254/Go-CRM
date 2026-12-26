# Phase 2 · mahi-go-crm migration audit

The recommended first implementation is an isolated MySQL schema for identity and a small set of synthetic roles and users. Prove login, session isolation and access checks before enabling any CRM writes. Keep the current Go server independent of PHP.

## Evidence and scope

The reference is the working copy of ../laravel-crm on branch `ai` at `39515cfc`. The inventories describe this snapshot. MySQL was queried in a read-only transaction for metadata and migration names. No CRM rows were exported. The Laravel router was loaded separately without starting the application, invoking controllers or running jobs. These are design inputs. They do not demonstrate runtime parity.

| Inventory | What to use it for |
|---|---|
| [Package dependencies](packages.md) | 20 packages, source references and table ownership |
| [Schema](schema.md) | 58 tables, 420 columns, 127 indexes and 60 foreign key column mappings |
| [Models and repositories](models.md) | 40 models and 40 repositories, including relationships and write methods |
| [Routes and permissions](routes.md) | 246 route registrations with middleware, actions and ACL keys |
| [Events](events.md) | 190 literal names across 235 dispatch sites |
| [Database isolation](database-plan.md) | Provisioning, compatibility tests and rollback plan for the next phase |

## Application structure

`bootstrap/providers.php` registers all 20 package providers. `config/concord.php` separately lists 16 distinct module providers and repeats DataTransfer. Register each Go module once. Contracts, Concord proxies and direct model classes coexist. Core's Eloquent Repository applies criteria and scopes before lookup. Reproduce those filters in query tests.

Admin owns most HTTP routes, Blade views, data grids and controllers. Core also references Admin and feature packages. Copying the PHP dependency graph would produce Go import cycles, including Lead ↔ Contact and Lead ↔ Quote. Keep handler registration in bootstrap, define small interfaces in the consuming module and pass implementations at startup. Keep shared configuration independent of feature packages.

The local LeadController index removes a hard-coded report call and debug halt and fixes the Blade view name. Preserve the working copy behavior. The separate create-by-ai route remains registered. ReportServiceProvider registers the report service and repository, but Composer could not locate the parent Webkul Support AbstractRepository used by ReportRepository. Check which report features are actually used before translating that code. Do not invoke external AI during parity tests.

## Request and permission checks

1. Laravel bootstrap adds CanInstall globally, exempts dark_mode from cookie encryption and prepends Sanctum stateful handling to the API group. The installer checks installation state. Keep installer actions out of the normal Go server until deliberately implemented.
2. AdminServiceProvider groups admin routes under the configured admin prefix with web, admin_locale and user. Locale reads core configuration. The front root redirects to login. Keep the Go welcome page until an actual Go login route exists.
3. Auth routes remove user. The logout declaration also nests user inside that exclusion. Test the resolved middleware and session behavior explicitly. Implement session invalidation and CSRF protection in Go. Login, status, remember and redirect scenarios are listed in [context](../../CONTEXT.md).
4. Admin's Bouncer middleware redirects guests, logs out disabled accounts and users with empty custom permissions, and returns 401 for missing roles or denied mapped permissions. An all role bypasses individual key checks. For custom roles Core/Acl maps named routes to keys. Multiple keys can name one route. Laravel's keyed collection retains the last value, and mail also checks the specific folder in its controller.
5. Of 227 registrations with the user alias after declared exclusions, 147 match Admin or WebForm ACL entries. The other 80 need a per-action decision using controller checks, record ownership and menu rules. Missing ACL metadata does not imply public access. The route inventory lists 15 ACL names without a matching registration. Verify stale names and aliases before carrying them forward.
6. Row visibility is separate. Admin/Bouncer returns null for global, group member IDs via user_groups for group, or the signed-in user's ID. Test a group with no members separately from unrestricted access. Apply the same scope to lists, details, exports and bulk edits.
7. Check the public WebForm submission path against the configured CSRF exemption. The declaration starts with web-forms while the exception includes admin. Mail inbound parsing excludes user and has its own CSRF exception. Mail folder sanitization skips AJAX and otherwise validates a folder allowlist. Verify real requests in isolation before deciding Go middleware. The api/user declaration references auth:api while the local guard config declares user. Verify the intended API guard before exposing it.

## Writes, events and queues

- PersonRepository sanitizes inputs and can find or create an organization. LeadRepository may create a person, save custom attributes and reconcile product lines. Use a transaction around a logical write. Test rollback when a later write fails. Preserve validation and event payload distinctions between IDs and models.
- Admin EventServiceProvider handles person and lead creation by linking an email when supplied. Activity create and update attach the first matching parent in lead, person, warehouse, product order while avoiding duplicate links. Pass IDs explicitly instead of relying on ambient request state.
- Automation's WorkflowServiceProvider listens to all events and filters to 12 configured triggers across leads, activities, people and quotes. Create and update run after the change, delete before it. Entity loads matching workflows, validates conditions and logs action exceptions. LeadController massUpdate emits lead.update.before twice and omits the after event. Record a deliberate parity decision before changing bulk behavior.
- The event inventory excludes six dynamic dispatch sites in Core view rendering, DataGrid and mail. Test generated event names separately for each operation.
- The reference environment uses the sync queue. ImportController distinguishes individual batches from queued processing. DataTransfer's AbstractImporter chains ImportBatch groups, optional Linking then LinkBatch groups, optional Indexing then IndexBatch groups, and Completed. Preserve stage barriers, progress and error counts. Test retries with a unique import, stage and batch identity. A failed stage must not mark the import complete.
- Laravel schedules inbound-emails:process every five minutes in routes/console.php and campaign:process daily in MarketingServiceProvider. Registration does not prove a scheduler is running. Use fake mail and webhook targets. Keep one scheduler owner during cutover and test duplicate delivery before enabling workers. Asynq remains a candidate. No workers were started.

## Proposed implementation sequence

| Step | Packages | Acceptance test before proceeding |
|---|---|---|
| 1 | Core, User, Admin | Isolated identity schema, generated bcrypt fixtures, login and logout, restricted redirects, account disablement and distinct session cookies |
| 2 | Attribute, DataGrid, Tag | Typed custom fields, lookup validation, saved filters and scoped results |
| 3 | Contact, Activity | Organization and person writes, participant visibility and duplicate-free associations |
| 4 | Lead | Pipeline and Kanban changes, stage rules, contact links, scoped bulk actions and event order |
| 5 | Warehouse, Product, Quote | Inventory by location, product lines, decimal totals and lead links |
| 6 | EmailTemplate, Email, Automation | Stubbed inbound mail, attachments, workflow conditions and idempotent delivery |
| 7 | WebForm, Marketing, DataTransfer | Public form validation, campaign timing, failed import and retry |
| 8 | Report, Installer | Confirm report requirements and verify clean installation using disposable infrastructure |

Implement cross-module relationships when both sides exist. Track deferred cases such as activity links to warehouses and lead product lines until their tests pass.
