package aging_test

import (
	"mahi-go-crm/extensions/aging"
	leadview "mahi-go-crm/pkg/leadview/v1"
	"testing"
	"time"
)

func TestStaleLead(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	lead := leadview.Snapshot{CreatedAt: now.AddDate(0, 0, -31), Now: now, RottenDays: 30, Stage: "new"}
	module := aging.Module{}
	panels := leadview.Render(lead, module, module)
	if len(panels) != 1 || panels[0].Text != "1 day past the pipeline limit" {
		t.Fatal(panels)
	}
	for _, stage := range []string{"won", "lost", ""} {
		lead.Stage = stage
		if len(leadview.Render(lead, module)) != 0 {
			t.Fatal("unexpected warning", stage)
		}
	}
}
