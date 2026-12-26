package admin

import (
	"mahi-go-crm/packages/user"
	"testing"
)

func TestMenuRedirects(t *testing.T) {
	for _, tc := range []struct {
		name, kind, intended, want string
		permissions                []string
	}{
		{"lead detail", "custom", "/admin/leads/view/12", "/admin/leads/view/12", []string{"leads"}},
		{"bad lead path", "custom", "/admin/leads/view/12/../../../outside", "/admin/leads", []string{"leads"}},
		{"no lead access", "custom", "/admin/leads/view/12", "/admin/dashboard", []string{"dashboard"}},
		{"local", "all", "/admin/quotes", "/admin/quotes", nil},
		{"external", "all", "https://outside.invalid/admin", "/admin/dashboard", nil},
		{"disallowed", "custom", "/admin/leads", "/admin/dashboard", []string{"dashboard"}},
		{"menu order", "custom", "/admin/quotes", "/admin/leads", []string{"quotes", "leads"}},
		{"no access", "custom", "/admin/dashboard", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := user.Identity{Active: true, Kind: tc.kind, Permissions: tc.permissions}
			if got := destination(u, tc.intended); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
			u.Active = false
			if destination(u, tc.intended) != "" {
				t.Fatal("disabled account has menu access")
			}
		})
	}
}
