# mahi-go-crm migration context

## Baseline observed on 2026-12-26

The destination is `mahiGoCRM`. Phase 1 provides the Core health endpoint. See [README.md](README.md) for commands. The reference is ../laravel-crm, branch `ai`, revision `v2.2.0-32-g39515cfc`, with local edits including LeadController.php and .env.example. The working tree matters for behavioral comparisons.

The Laravel 12 application is mounted at [the local PHP site](http://localhost/laravel-crm/public). Its [admin sign-in page](http://localhost/laravel-crm/public/admin/login) returned HTTP 200 with the sign-in form. No credentials were submitted. The /laravel-crm/public prefix belongs to the local Apache setup.

MySQL 9.7.4 on 127.0.0.1:3306 accepted the reference application's configured credentials. Read-only checks succeeded for users, roles and leads. Redis on 127.0.0.1:6379 answered PING. Laravel uses the sync queue. Redis availability does not change Laravel's queue behavior.

## Source map

Start from ../laravel-crm/packages/Webkul. The 20 directories below are grouped for planning, without assuming their dependency order.

| Area | Packages |
| --- | --- |
| Foundation and UI | Core, Admin, User, Attribute, DataGrid, Installer |
| Sales | Contact, Lead, Activity, Tag, Product, Quote, Warehouse |
| Communications | Email, EmailTemplate, Marketing, Automation, WebForm |
| Data and analysis | DataTransfer, Report |

For authentication, use these paths relative to Webkul.

- `Admin/src/Routes/Admin/auth-routes.php` defines GET and POST /admin/login and authenticated DELETE /admin/logout under the admin prefix.
- `Admin/src/Http/Controllers/User/SessionController.php` handles validation, account status, remembered login, menu access and redirects.
- `Admin/src/Resources/views/sessions/login.blade.php` contains the reference form.
- `Admin/tests/e2e-pw/tests/auth.spec.ts` contains existing browser scenarios.
- `Admin/package.json` defines the original Laravel frontend build. Compiled assets exist in public/admin/build in the Laravel project. PHP Blade templates require adaptation for Go.

## First feature acceptance cases

| Scenario | Expected result to verify |
| --- | --- |
| Guest requests login | Sign-in form with email, password and CSRF protection |
| Authenticated user requests login | Dashboard redirect per source controller |
| Missing fields or malformed email | Validation feedback |
| Wrong credentials or disabled user | No authenticated session, relevant error or warning |
| Active user with dashboard access | Permitted intended page or dashboard |
| No dashboard permission | First accessible menu, or logout with error if none |
| Logout | Session access ends and user returns to login |

Phase 4 tests cover the core session cases. Compare module-specific permissions and redirects as each section is migrated.

## Architecture

The local module path is `mahi-go-crm`. Goravel and its Gin driver are pinned to v1.19.0. Start with the existing MySQL schema as a compatibility target in an isolated database. The Go admin UI uses React 19, Vite and Tailwind CSS 4. Go renders the page shell and fallback forms. Mail and webhook workers use the isolated Go MySQL jobs table. Apache proxy changes and Docker are unnecessary for the initial local Go server.

## Phase 2 reference

Use the [audit](docs/phase-2/README.md) and [database plan](docs/phase-2/database-plan.md) before adding Go persistence. The original database remains outside the Go runtime.

## Phase 3 reference

The local Go databases are mahi-go-crm and mahi-go-crm-test. Follow [the MySQL guide](docs/phase-3.md). Use separate scoped credentials and keep .env.provision private. Phase 3 seeded only the role. Phase 4 created the first local administrator. No Laravel records were imported.

## Phase 4 reference

Read the [authentication guide](docs/phase-4.md). Signed-in sections now use the React workspace. Server-side permission and ownership checks apply in packages/crm.


## Phases 5–13

Read [the CRM guide](docs/crm.md) and [operations](docs/operations.md) for implemented behavior, test commands and outstanding parity checks. The database includes the 57 reference business tables, the Goravel ledger, sessions and private attachment storage. Keep live workers disabled during tests. Use the existing scoped application database and separate test schema. Do not consume Laravel queues or migrate customer data without a separate cutover plan.

The [lead view](docs/lead-view.md) uses a dedicated history table and a versioned Go panel interface. Register trusted lead panels in extensions/modules.go.

See [feature packages](docs/packages.md). The package folders own SQL and views. The root database directories connect the package migrations and seeders to Goravel.
