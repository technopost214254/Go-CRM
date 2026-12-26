# Phase 4 · Admin sign-in

Open [Sign In](http://127.0.0.1:8080/admin/login). The homepage links to this route. Authentication runs in Go against the scoped MySQL application database. No Laravel accounts or sessions are shared.

## Setup

On a new checkout, follow the [database guide](phase-3.md) to prepare the environment files. Build the assets and apply pending migrations before starting Air.

```sh
npm ci
npm run build
go run . migrate --env=.env.migrate
go run . seed
air
```

Use `npm run watch` in a separate terminal while editing the React components and Tailwind styles. The server serves only the two compiled assets from public/build. Start it from the project root.

## Local administrator

Only on a fresh development database, run `go run . admin:create EMAIL` with the intended address. This requires an empty users table and role 1 with full permissions. The command generates a random password and writes it to an owner-only file at `~/.config/mahi-go-crm/initial-password`. It refuses to overwrite a file at that path. This local installation already has an administrator.

To choose a new password, run `go run . admin:password EMAIL` in a terminal. Replace EMAIL with the administrator address. Input is hidden. Use 12 to 72 bytes. This invalidates existing sessions on their next protected request. The initial file is not updated and the original password becomes invalid. The commands require local terminal and application database access. Keep the privileged provisioning profile out of the running server.

## Behavior

- The login form posts email, password, remember and a session-bound CSRF token. React renders the sign-in, recovery and signed-in cards. Go supplies escaped data attributes and fallback forms for browsers with JavaScript disabled. Server-side validation and bcrypt checks are authoritative.
- The application stores hashed opaque session identifiers and session data in its own sessions table. Cookies are HttpOnly, SameSite=Lax and scoped to /admin. Normal sessions last up to two hours and use a browser-session cookie. Remember me uses a persistent 30-day session. Set SESSION_SECURE_COOKIE=true when using HTTPS. The local HTTP setup defaults to false.
- Successful authentication rotates both session and CSRF tokens. The sign-in limiter is process-wide for local development. The server rechecks account status, credential validity and menu access on each protected request. Only registered local destinations are eligible for redirection.
- Sign Out posts a form with a DELETE override. Direct DELETE /admin/logout accepts the X-CSRF-Token header. Both invalidate the stored session.
- See the [CRM guide](crm.md) for the dashboard, granular permissions and row filtering. Forgot password provides recovery guidance. No email is sent.

## Tests

Run the following from the project root. The integration suite uses PHP CLI to generate a synthetic bcrypt hash, a disposable MySQL test schema, and rolled-back user fixtures. The browser smoke test expects local Chrome and the application on port 8080.

```sh
go test ./...
go vet -tags=integration ./...
go run . migrate --env=.env.test
go run . seed --env=.env.test
go test -count=1 -tags=integration ./database/integration -args -env=.env.test
npm run test:browser
```

For a complete React sign-in, refresh and logout check, run the following after building assets and preparing the test database. Chrome uses a loopback test server and a temporary account inside a rolled-back transaction.

```sh
MAHI_BROWSER_TEST=1 go test -count=1 -tags=integration ./database/integration -args -env=.env.test
```
