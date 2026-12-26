# Local CRM guide

Open [Sign In](http://127.0.0.1:8080/admin/login). Use the existing Go administrator account. See [authentication](phase-4.md) for recovery and [operations](operations.md) for setup, communication workers and release packaging.

## First sale

1. Create an organization under Organizations, then create a person under People and select the organization. Enter a primary email. Create tags through Sales setup as needed.
2. Add a product with a unique SKU and price. Create a warehouse and location before recording inventory. Allocated quantity cannot exceed stock. Product quantity and location inventory are maintained separately.
3. Open Leads. Use Add lead in a stage or Add new. Select the person and expected close date. Product lines override the manually entered lead value. Drag a card to a new stage, or select leads in List and change their stage together. Won and lost close the lead. Moving back into an open stage clears the close time. The board shows one page of filtered results at a time.
4. Add a follow-up in Activities and link the lead, person, product or warehouse. Participants are independent of these links. Authorized staff can mark the activity complete. Dates and times use UTC. Activities and email drafts accept one file per save, up to five files per record and 1 MiB per file. Download only files from trusted sources.
5. In Quotes choose a customer and add products. Tax is applied per line. The quote discount uses the pre-tax subtotal. The adjustment is added last. Reopen a saved quote to print or save as PDF from the browser.
6. Check the dashboard for open and won values, tasks and recent leads. Reports gives monthly lead totals for up to twelve populated months and a CSV download.

## Access and customization

- Create a role, select base modules and permitted actions, create a group, then assign both on the user. Base module access is required for action permissions. Group visibility includes the user and people sharing a group. Individual visibility uses the assigned owner. Full-access users manage settings, roles, mail, outreach and record assignment. A restricted user needs access to related modules for lookups, including Products for sales lines. Use My profile to change your own password.
- Core, Admin and User handle boot, HTTP, sessions and identities. The CRM module registers 26 resources through catalog.go. The React workspace uses a session-bound POST to /admin/crm for reads and writes. Routes, action names, field definitions, SQL identifiers, record access and transactions are controlled in Go. Keep the [reference audit](phase-2/README.md) for differences from PHP.
- Custom fields support text, long text, boolean, date and price. Settings under Configuration are key/value records. New keys require application code to affect behavior. Saved filters are private to the current user.
- Use Web forms to create a shareable public form. The link in the list opens the form. A submission creates a new person owned by the first active full-access user and optionally a lead in the default pipeline. Required custom fields on these entities are public on the form. Review those labels before sharing. Without a lead, a message becomes a note. Avoid duplicate submissions.
- Workflows and webhooks support the twelve create, update and delete events across leads, activities, people and quotes. A workflow matches a case-insensitive substring in the record title, name or subject and creates a next-day task. A blank condition matches all. Tasks run inside the original transaction. Bulk lead moves trigger one update per distinct lead. Hooks queue an event and identifiers. See [operations](operations.md) before starting any workers.

## Transferring data

Export up to 10,000 filtered rows. Import UTF-8 comma-separated files with headers for people, organizations, products or leads. Each request is limited to 2 MiB, including JSON overhead, and up to 500 rows. Use IDs from the Go instance for references. Custom field headers use attr_ followed by the field ID. The original id column is ignored. New records are created on each successful submission. A validation failure rolls back the request. Repeating a successful file can duplicate records. CSV exports omit line items, attachments and many-to-many relationships. Use database backups for restoration.

```csv
name,emails,job_title
Example Buyer,buyer@example.invalid,Manager
```

## Verification and remaining differences

Run the following after preparing .env.test as described in [the MySQL guide](phase-3.md). Keep the development listener running for the guest test.

```sh
npm run build
go test -count=1 ./...
go vet ./...
go vet -tags=integration ./...
npm run test:browser
MAHI_BROWSER_TEST=1 go test -count=1 -tags=integration ./database/integration -args -env=.env.test
```

The integration suite exercises synthetic transactions, fake deliveries, queue failures and browser interaction. The local build covers core business flows. Remaining differences from the PHP reference include its individual controller routes and ACL keys, rich contact fields, advanced workflow actions, full mailbox and campaign distribution features, background import batches, AI and custom reports, localization and emailed password recovery. The reference database has not been imported. Full route parity, real provider delivery, Linux execution, load testing, backup restoration and production cutover remain unverified.
