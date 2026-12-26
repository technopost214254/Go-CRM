# Working on mahi-go-crm

Read [CONTEXT.md](CONTEXT.md) and [README.md](README.md) before editing. The `mahiGoCRM` workspace is the Go destination for Krayin CRM.

## Scope and data

- Work in this directory. Treat ../laravel-crm as the behavioral reference. Preserve its local edits and inspect relevant differences from HEAD before porting a feature.
- Keep the PHP site usable for side-by-side comparisons. Run Go on 127.0.0.1:8080 by default. Use a distinct cookie name because cookies can span ports.
- Use separate Go development and test databases with credentials limited to those databases. Verify the selected database before migrations, seeds or destructive tests. Use synthetic fixtures. Keep workers off Laravel queues and use distinct Redis keys.
- Keep credentials, cookies, customer records and application keys out of source, fixtures, logs and documentation. Supply placeholders in .env.example. Ignore local env files and Air build output.

## Admin frontend

Use React components in `packages/<feature>/resources/views` and shared components in `packages/admin/resources/views` with Tailwind CSS and Vite. Keep authentication, CSRF checks and permissions on the Go server. Run `npm run build` and `npm run test:browser` for UI changes.

## Port one behavior at a time

1. Trace the source route, middleware, controller, validation, permissions, views, translations, persistence and event listeners. Check existing tests and local changes.
2. Write down the observable behavior and test cases. Preserve routes relative to the application base URL, form field names, validation, redirects, permission checks and UI unless an intentional difference is documented.
3. Implement a small end-to-end change with tests. Use established libraries for authentication and verify compatibility with generated test hashes. Restrict post-login redirects to permitted local destinations. Check access on the server.
4. Where jobs become asynchronous, document changes to timing, retry handling and duplicate delivery. Do not send real mail or run jobs against live accounts during tests.
5. Keep framework proposals separate from confirmed choices. Update the startup commands and context when implementation changes them.

## Verification

After a Go module exists, format changed Go files with gofmt, then run go test ./... and go vet ./... from the module root. Exercise changed HTTP routes and compare the relevant Laravel behavior. For UI changes check browser rendering and form behavior. Report checks run, failures and untested paths. Never claim a feature works solely because a page returned 200.

## Package boundaries

Follow [the package guide](docs/packages.md). Keep SQL under packages/<feature>/database/migrations and framework imports outside packages. Use sh scripts/check-packages.sh to verify isolation.
