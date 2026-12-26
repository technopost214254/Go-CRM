// Package leadview is the framework-independent contract for lead view modules.
package leadview

import "time"

// Snapshot contains only data from an authorized lead. Dates are UTC.
type Snapshot struct {
	ID                  int64
	Title, Stage, Value string
	CreatedAt, Now      time.Time
	RottenDays          int
}
type Panel struct{ Key, Title, Text string }
type Module interface{ Panel(Snapshot) (Panel, bool) }

func Render(lead Snapshot, modules ...Module) []Panel {
	panels := []Panel{}
	seen := map[string]bool{}
	for _, m := range modules {
		p, ok := m.Panel(lead)
		if !ok || p.Key == "" || seen[p.Key] {
			continue
		}
		seen[p.Key] = true
		panels = append(panels, p)
	}
	return panels
}
