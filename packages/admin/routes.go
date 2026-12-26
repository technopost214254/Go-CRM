package admin

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alexedwards/scs/mysqlstore"
	"github.com/alexedwards/scs/v2"
	"mahi-go-crm/packages"

	"golang.org/x/time/rate"

	"mahi-go-crm/packages/crm"
	"mahi-go-crm/packages/user"
)

const login = "/admin/login"
const logout = "/admin/logout"
const recovery = "/admin/forget-password"

// Only explicitly registered local menu destinations may receive redirects.
var menu = []crm.Resource{
	{Key: "dashboard", Path: "dashboard", Access: "dashboard", Title: "Dashboard"},
}

func init() {
	for _, key := range []string{"leads", "quotes", "emails", "activities", "persons", "organizations", "products", "warehouses", "warehouse_locations", "product_inventories", "tags", "users", "roles", "groups", "lead_pipelines", "lead_pipeline_stages", "lead_sources", "lead_types", "attributes", "marketing_events", "marketing_campaigns", "email_templates", "workflows", "webhooks", "web_forms", "core_config"} {
		r, ok := crm.Find(key)
		if !ok {
			panic(key)
		}
		menu = append(menu, r)
	}
}

const leadPrefix = "/admin/leads/view/"

func leadPath(path string) bool {
	raw, ok := strings.CutPrefix(path, leadPrefix)
	id, err := strconv.ParseInt(raw, 10, 64)
	return ok && err == nil && id > 0 && strconv.FormatInt(id, 10) == raw
}
func destination(u user.Identity, intended string) string {
	first := ""
	for _, m := range menu {
		if !m.Can(u, "view") {
			continue
		}
		if m.Key == "leads" && leadPath(intended) {
			return intended
		}
		if first == "" {
			first = m.PathURL()
		}
		if u.Allows("dashboard") && intended == m.PathURL() {
			return m.PathURL()
		}
	}
	return first
}

type server struct {
	pool     *sql.DB
	sessions *scs.SessionManager
	accounts user.Accounts
	attempts *rate.Limiter
}

func New(db *sql.DB, accounts user.Accounts, secure bool) http.Handler {
	s := scs.New()
	s.Store = mysqlstore.New(db)
	s.HashTokenInStore = true
	s.Lifetime = 2 * time.Hour
	s.Cookie.Name = "mahi_go_crm_session"
	s.Cookie.Path = "/admin"
	s.Cookie.Secure = secure
	s.Cookie.Persist = false
	s.Cookie.HttpOnly = true
	s.Cookie.SameSite = http.SameSiteLaxMode
	a := &server{db, s, accounts, rate.NewLimiter(rate.Every(time.Second), 20)}
	return http.NewCrossOriginProtection().Handler(s.LoadAndSave(a))
}

func RegisterRoutes(r packages.Router, handle http.Handler) {
	r.Get("/admin", handle)
	r.Get(leadPrefix+"{id}", handle)
	r.Post("/admin/crm", handle)
	r.Get("/admin/account", handle)
	r.Get("/admin/settings", handle)
	r.Get("/admin/reports", handle)
	r.Get(login, handle)
	r.Post(login, handle)
	r.Get(recovery, handle)
	r.Delete(logout, handle)
	r.Post(logout, handle)
	for _, m := range menu {
		r.Get(m.PathURL(), handle)
	}
	r.StaticFile("/build/admin.js", "public/build/admin.js")
	r.StaticFile("/build/admin.css", "public/build/admin.css")
}
