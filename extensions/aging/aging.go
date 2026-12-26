package aging

import (
	"fmt"
	leadview "mahi-go-crm/pkg/leadview/v1"
	"time"
)

type Module struct{}

func (Module) Panel(s leadview.Snapshot) (leadview.Panel, bool) {
	if s.Stage == "" || s.Stage == "won" || s.Stage == "lost" || s.CreatedAt.IsZero() {
		return leadview.Panel{}, false
	}
	days := int(s.Now.Sub(s.CreatedAt)/(24*time.Hour)) - s.RottenDays
	unit := "days"
	if days == 1 {
		unit = "day"
	}
	return leadview.Panel{Key: "aging", Title: "Stale lead", Text: fmt.Sprintf("%d %s past the pipeline limit", days, unit)}, days > 0
}
