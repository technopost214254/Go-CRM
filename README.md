# mahi-go-crm development guide

Start with [project context](CONTEXT.md) and [agent instructions](AGENTS.md). The working Laravel reference is [Admin login](http://localhost/laravel-crm/public/admin/login). The Go module is named `mahi-go-crm` and uses Goravel 1.19.0 with the Gin driver.

## 1. Check the local tools

Run in a fresh terminal from `mahiGoCRM`.

```sh
go version
air -v
redis-cli -h 127.0.0.1 ping
curl -sS -o /dev/null -w '%{http_code}\n' http://localhost/laravel-crm/public/admin/login
```

The last two checks should print PONG and 200. Air is installed in ~/go/bin. If a noninteractive shell cannot find it, use `"$(go env GOBIN)/air" -v` on this Mac.

Go 1.27.5 compiled and ran a test program. Air 1.68.0 resolved in a fresh interactive zsh. Redis 8.12.2, MySQL, Apache, Git, Composer, Node and npm are available. Port 8080 was free at inspection.

**Laravel compatibility warning.** The PHP 8.5.5 CLI fails the installed PhpSpreadsheet requirement of PHP below 8.5. Before running Laravel regression tests or rebuilding dependencies, use a project-local PHP 8.4 environment and rerun the check below with Composer using that interpreter. Keep the working Apache setup intact.

```sh
(cd ../laravel-crm && composer check-platform-reqs --no-dev)
```

## 2. Run the server

From this directory with Go 1.27.5 and Air installed, run

```sh
if [ ! -e .env ]; then
  (umask 077 && key=$(openssl rand -hex 16) && sed "s/^APP_KEY=$/APP_KEY=$key/" .env.example > .env)
fi
go mod download
npm ci
npm run build
air -c .air.toml
```

For a single run without automatic reload use `go run .` instead of Air. Stop either server with Ctrl+C before switching. The setup command creates a local 32-character APP_KEY only on first use. Keep it private. If you previously copied the example with a blank key, fill that field with the output of `openssl rand -hex 16`. The .env file also configures APP_NAME, APP_ENV, APP_DEBUG, APP_HOST and APP_PORT. Restart after changing configuration. Keep the default loopback address for local development.

Open [mahi-go-crm](http://127.0.0.1:8080/) for the welcome page. In another terminal run

```sh
curl -i http://127.0.0.1:8080/health
go test ./...
go vet ./...
```

Expect HTTP 200 and JSON `{"status":"ok"}`. This checks HTTP liveness only. Use `go run . db:check` to check MySQL separately. Admin sessions use MySQL. Mail and webhook jobs use separate MySQL queues. Redis is optional. Air watches Go source, HTML, embedded SQL and module files, skips test files and writes its binary under tmp/.

## 3. Architecture

See [feature packages and framework upgrades](docs/packages.md) for migration discovery, views and the dependency check.

- `main.go` starts the application assembled in `bootstrap/app.go`.
- `config/config.go` registers application, logging and HTTP settings.
- `packages/core/routes.go` owns the welcome page and health endpoint. Add future modules under packages and register their routes during bootstrap.
- `main_test.go` exercises the configured router in memory.

See [implementation results](PROGRESS.md).

## 4. MySQL and migrations

The [Phase 3 database guide](docs/phase-3.md) explains local account setup, schema changes and tests. After provisioning the local environment files, run

```sh
go run . db:check
go run . migrate --env=.env.migrate
go run . seed
```

Server startup does not run migrations or seed users.

## 5. Admin login

The admin UI uses React 19 and Tailwind CSS 4. Vite builds `packages/admin/resources/views/main.jsx` and its components into `public/build`. Run `npm run watch` alongside Air while editing JSX or CSS, then refresh the browser.

Open [Sign In](http://127.0.0.1:8080/admin/login). See the [authentication guide](docs/phase-4.md) for first administrator setup, local password changes, frontend development and tests. MySQL migrations and compiled frontend assets are required for sign-in.

## 6. CRM and release builds

Follow the [CRM guide](docs/crm.md) to manage users, contacts, pipelines, stock, quotes and outreach. See [operations](docs/operations.md) for release builds and opt-in workers. See [progress](PROGRESS.md) for test results and remaining parity work.

See [Lead details and extension modules](docs/lead-view.md) for the timeline, stage changes, PDF quotes and upgrade checks.
