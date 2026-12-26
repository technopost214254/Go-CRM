# Phase 3 · Local MySQL

The application uses Goravel ORM and the MySQL driver on 127.0.0.1 port 3306. Phase 3 created six application tables plus the migration ledger. Phase 4 added the Go sessions table. The six versioned SQL files under packages/*/database/migrations preserve the reference definitions for roles, groups, users, user_groups, core_config and user_password_resets. Each file is embedded into a Goravel migration. The current loader accepts one CREATE TABLE statement per file named with a timestamp followed by _create_ and the table name. Extend it for future alteration migrations. Keep applied files immutable.

## Local setup

All machine-specific env files are ignored by Git. Restrict them to the local owner. The development machine already has scoped accounts. The original provisioning settings were retained locally in .env.provision. That file contains privileged credentials and is never needed by the server or migration commands. Do not share it or use it as an application profile.

For a new machine, provision the two empty schemas and three separate local accounts with the following database-specific permissions. Quote hyphenated schema names with backticks in MySQL. Use .env.example as the template for each file, with a 32-character APP_KEY and the corresponding DB_DATABASE, DB_USERNAME and DB_PASSWORD values. Use APP_ENV=testing for .env.test. Do not point any file at the PHP database. Avoid exported DB variables because they can override local files.

| File | Schema | Access |
|---|---|---|
| .env | mahi-go-crm | SELECT, INSERT, UPDATE, DELETE |
| .env.migrate | mahi-go-crm | Same plus CREATE, ALTER, INDEX, REFERENCES |
| .env.test | mahi-go-crm-test | Same as migration plus DROP, limited to the disposable test database |

## Development

Run commands from the project root. Restart Air after local environment changes. With blank database credentials the welcome page remains available and database commands reject the incomplete configuration.

```sh
go run . db:check
go run . migrate --env=.env.migrate
go run . seed
```

The connection guard checks the configured local endpoint, database, server port and selected database. Database changes run explicitly. Back up any populated target before upgrading. MySQL DDL may commit independently of the migration ledger. If interrupted, inspect the ledger and actual schema before retrying. The development CLI does not expose rollback or wipe.

The seeder inserts the English Administrator role at ID 1 with all permissions on a fresh schema. It leaves existing records intact and reports a conflict if this ID has a different role. It creates no login account.

## Verification and test isolation

```sh
go test ./...
go vet -tags=integration ./...
go run . migrate --env=.env.test
go run . seed --env=.env.test
go test -count=1 -tags=integration ./database/integration -args -env=.env.test
```

The integration test reads the role with Goravel ORM. It creates synthetic identities, group membership, settings and a reset record inside a rolled-back transaction. It checks unique email, role foreign keys, empty and custom JSON permissions, nullable passwords and cascade removal. MySQL can advance auto-increment counters even after rollback.

Only on a disposable test database, `go run . rollback --env=.env.test` removes the last migration batch and its data. Reapply the test migration and seed commands afterward. No customer data is required.
