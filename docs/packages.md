# Feature packages and framework upgrades

Each feature owns its migrations, seed data and dedicated screens. Shared record editors, authentication views and navigation live in Admin. A feature that uses only the shared editor may have just a migrations directory. The shared CRM package still handles record permissions, transactions and cross-feature relationships.

| Location | Responsibility |
| --- | --- |
| packages/lead/database/migrations | Lead tables and stage history |
| packages/lead/database/seeders | Default pipeline |
| packages/lead/resources/views | Lead page, stage controls, timeline and sales tabs |
| packages/admin/resources/views | React entry, shared editor, login, shell, CSS and API helper |
| packages/core/resources/views | Welcome page |
| packages/webform/resources/views | Public form template |
| packages/contracts.go | HTTP routing and environment interfaces |
| bootstrap/router.go | Goravel request and response adapter |
| database/migrations and database/seeders | Goravel migration and seeder adapters |

## Adding a feature

1. Create packages/ticket for a ticket feature. Put new SQL files in packages/ticket/database/migrations. Use a unique, increasing name such as 20261228000001_create_tickets.sql. The current adapter accepts a single CREATE TABLE statement beginning with the matching backtick-quoted table name. Alterations need a separate migration implementation. Keep applied files immutable.
2. The Go build embeds SQL under packages/*/database/migrations. The loader rejects duplicate filenames and sorts all migrations by filename so foreign keys can reference earlier packages. Goravel uses the filename without its extension as the signature. Review changes and back up existing data before running the normal [database commands](phase-3.md).
3. Add optional seeding functions under database/seeders inside the feature and call them from the root seeder. Use the default pipeline as an example.
4. Use the shared Admin editor for simple records. For a custom React page, put JSX in the feature's resources/views and import it in the workspace via @packages/ticket/resources/views/TicketView. Use @admin/api for the shared request helper. Tailwind scans package HTML and JSX. Run npm run build after changes. Server-rendered HTML uses go:embed inside the owning package.
5. Implement HTTP handlers with net/http. Register routes through packages.Router during bootstrap and enforce permissions on the server. The Go build discovers SQL automatically. New routes and dedicated screens require explicit registration. For a read-only extension see [lead panels](lead-view.md).

## Upgrading

Run `sh scripts/check-packages.sh` before and after changing dependencies. It checks that feature packages have no direct or transitive Goravel dependency, then runs package tests. Change Go and Goravel separately in a test checkout. Keep framework-specific changes in bootstrap, config and the database adapters. Check the CLI in main.go as well. Review go.mod and go.sum.

Run the [full CRM tests](crm.md) with the isolated MySQL schema, confirm that an unchanged migration set reports nothing to migrate and rebuild release artifacts. The package boundary reduces the number of files affected by upgrades. Changes to Go, database drivers or framework behavior can still require application changes.
