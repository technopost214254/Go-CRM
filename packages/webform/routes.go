package webform

import (
	"database/sql"
	_ "embed"
	"golang.org/x/time/rate"
	"html/template"
	"mahi-go-crm/packages"
	"mahi-go-crm/packages/crm"
	"net/http"
	"strings"
	"time"
)

//go:embed resources/views/form.html
var markup string
var publicPage = template.Must(template.New("public").Parse(markup))

func RegisterForms(r packages.Router, pool *sql.DB) {
	limiter := rate.NewLimiter(rate.Every(time.Second), 10)
	handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if pool == nil {
			http.Error(w, "Forms unavailable", 503)
			return
		}
		if req.Method == "POST" && !limiter.Allow() {
			http.Error(w, "Try again later", 429)
			return
		}
		id := strings.TrimSuffix(strings.TrimPrefix(req.URL.Path, "/web-forms/forms/"), "/form.html")
		tx, err := pool.BeginTx(req.Context(), nil)
		if err != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
		defer tx.Rollback()
		page, err := crm.SubmitForm(tx, req, id)
		if err == nil && req.Method == "POST" {
			err = tx.Commit()
		}
		if err != nil {
			http.Error(w, "Check the form address and required fields.", 400)
			return
		}
		if req.Method == "POST" {
			http.Redirect(w, req, "/web-forms/forms/"+id+"/form.html?submitted=1", 303)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; form-action 'self'; base-uri 'none'")
		fields, e := crm.PublicFields(tx, page)
		if e != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
		view := map[string]any{"fields": fields}
		for k, v := range page {
			view[k] = v
		}
		publicPage.Execute(w, view)
		return
	})
	r.Get("/web-forms/forms/{id}/form.html", handler)
	r.Post("/web-forms/forms/{id}/form.html", handler)
	r.Post("/web-forms/forms/{id}", handler)
}
