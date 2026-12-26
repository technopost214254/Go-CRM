// Package extensions wires trusted Go modules at build time.
package extensions

import (
	"mahi-go-crm/extensions/aging"
	leadview "mahi-go-crm/pkg/leadview/v1"
)

func LeadModules() []leadview.Module { return []leadview.Module{aging.Module{}} }
