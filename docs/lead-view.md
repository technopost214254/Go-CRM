# Lead detail and extensions

Open a lead from the board, list or dashboard. The page at /admin/leads/view/{id} follows the Webkul Admin lead view, stage, person, product, quote and activity templates. In the PHP checkout the local LeadController edits concern the index. The Go detail screen uses the existing authenticated JSON endpoint and React components.

- The pipeline uses the lead's stages in configured order. The detail screen rejects moves to another pipeline. Won saves the entered value. Lost records a reason. Closing time uses UTC. Selecting an open stage clears closing information. A full edit can change the pipeline. The reference stage form sends a won value but its controller omits it from the update fields.
- The timeline includes linked activities and mail plus creation, update and stage events recorded from this migration forward. Select an activity type to filter or open a record for attachments. The history is a summary. It does not reconstruct prior changes or record every field difference.
- Use the sidebar to edit the lead, change tags, link a person or start a note, call, file or draft email. Quick edits submit only the selected field. Products are priced using the existing decimal calculation. Open a quote to edit it. Unlink preserves the quote. Email PDF prepares a draft with the PDF attached when saved. Queue the draft separately. See [operations](operations.md) before enabling mail.

## Adding a panel

The Go package pkg/leadview/v1 defines Snapshot, Panel and Module. A module receives a copy of the authorized lead summary and returns text. It has no dependency on the Goravel router, ORM or React. See extensions/aging for a working example.

```go
package renewal

import leadview "mahi-go-crm/pkg/leadview/v1"

type Module struct{}

func (Module) Panel(s leadview.Snapshot) (leadview.Panel, bool) {
    return leadview.Panel{
        Key: "renewal",
        Title: "Renewal",
        Text: "Schedule a follow-up with the customer.",
    }, s.Stage == "won"
}
```

Import the package in extensions/modules.go and append renewal.Module{} to LeadModules. External Go packages can implement the same interface. Rebuild the binary. Use a unique key and keep the function fast and local because it runs during a database request. Only install trusted code. This is a build-time extension for read-only lead panels. New write actions and standalone modules still need explicit routes and access checks. For outbound integration use the signed webhook worker.

## Upgrade checklist

1. Keep application changes separate from dependency updates. Preserve the v1 contract for existing modules. Introduce a new package for incompatible changes.
2. Change the Go toolchain or the compatible Goravel dependencies one at a time in a test checkout. Review go.mod and go.sum. The framework integration is in bootstrap, config, bootstrap/router.go, database/seeders and database/migrations. The lead components use the JSON API. Avoid edits to downloaded dependencies.
3. Run the checks below from the project root with a prepared disposable .env.test. Check direct links, denied records, stage transitions, attachments, quotes and the responsive view before rollout.

```sh
go test ./extensions/... ./pkg/leadview/...
go test ./...
go vet ./...
go vet -tags=integration ./...
npm run build
npm run test:browser
MAHI_BROWSER_TEST=1 go test -count=1 -tags=integration ./database/integration -args -env=.env.test
```

Use the [release checklist](operations.md) for backups and rebuilds. Future Go and framework releases can still require compatibility changes.
