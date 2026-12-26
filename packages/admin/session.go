package admin

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	_ "embed"
	"errors"
	"html/template"
	"net/http"
	"strings"
	"time"

	"mahi-go-crm/packages/crm"
	"mahi-go-crm/packages/user"
)

//go:embed resources/views/page.html
var markup string
var page = template.Must(template.New("admin").Parse(markup))

type view struct {
	Title, Name, Token, Email, Error string
	Login                            bool
}

func render(w http.ResponseWriter, v view) {
	var body bytes.Buffer
	if err := page.Execute(&body, v); err != nil {
		unavailable(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = body.WriteTo(w)
}

func unavailable(w http.ResponseWriter) { http.Error(w, "Sign-in is temporarily unavailable.", 503) }

func (a *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	s, ctx, path := a.sessions, r.Context(), r.URL.Path
	token := s.GetString(ctx, "csrf")
	if r.Method != "GET" {
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if r.ParseForm() != nil {
			http.Error(w, "Invalid form", 400)
			return
		}
		submitted := r.PostForm.Get("_token")
		if submitted == "" {
			submitted = r.Header.Get("X-CSRF-Token")
		}
		if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(submitted)) != 1 {
			http.Error(w, "Session expired. Reload the sign-in page and try again.", 403)
			return
		}
	}
	if path == logout {
		if r.Method != "DELETE" && !(r.Method == "POST" && r.PostForm.Get("_method") == "DELETE") {
			http.Error(w, "Invalid logout request", 405)
			return
		}
		if err := s.Destroy(ctx); err != nil {
			unavailable(w)
			return
		}
		http.Redirect(w, r, login, 303)
		return
	}
	if id := s.GetInt64(ctx, "uid"); id != 0 {
		u, err := a.accounts.ByID(ctx, id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			unavailable(w)
			return
		}
		home := destination(u, "")
		tag := u.CredentialTag()
		if err != nil || home == "" || tag == "" || s.GetString(ctx, "credential") != tag {
			if err := s.Destroy(ctx); err != nil {
				unavailable(w)
				return
			}
			http.Redirect(w, r, login, 303)
			return
		}
		if path == login || path == "/admin" || path == recovery {
			http.Redirect(w, r, home, 303)
			return
		}
		if leadPath(path) && u.Allows("leads") {
			render(w, view{Title: "Lead details", Name: u.Name, Token: token})
			return
		}
		if path == "/admin/crm" {
			crm.Serve(w, r, a.pool, a.accounts, u)
			return
		}
		if path == "/admin/settings" && u.Kind == "all" {
			http.Redirect(w, r, "/admin/settings/users", 303)
			return
		}
		if path == "/admin/account" || path == "/admin/reports" && u.Allows("dashboard") {
			title := "Reports"
			if path == "/admin/account" {
				title = "My profile"
			}
			render(w, view{Title: title, Name: u.Name, Token: token})
			return
		}
		for _, m := range menu {
			if path == m.PathURL() && m.Can(u, "view") {
				render(w, view{Title: m.Title, Name: u.Name, Token: token})
				return
			}
		}
		http.Error(w, "You do not have access to this section.", 403)
		return
	}
	if path == recovery {
		render(w, view{Title: "Forgot password?"})
		return
	}
	if path != login {
		if path != "/admin" {
			s.Put(ctx, "intended", path)
		}
		http.Redirect(w, r, login, 303)
		return
	}
	if r.Method == "POST" {
		a.signIn(w, r)
		return
	}
	if token == "" {
		token = rand.Text()
		s.Put(ctx, "csrf", token)
	}
	render(w, view{Login: true, Title: "Sign In", Token: token, Email: s.PopString(ctx, "email"), Error: s.PopString(ctx, "error")})
}

func (a *server) signIn(w http.ResponseWriter, r *http.Request) {
	s, ctx := a.sessions, r.Context()
	email := strings.TrimSpace(r.PostForm.Get("email"))
	password := r.PostForm.Get("password")
	fail := func(message string) {
		s.Put(ctx, "error", message)
		if len(email) <= 255 {
			s.Put(ctx, "email", email)
		}
		http.Redirect(w, r, login, 303)
	}
	if !user.ValidEmail(email) {
		fail("Enter a valid email address.")
		return
	}
	if password == "" {
		fail("Enter your password.")
		return
	}
	if !a.attempts.Allow() {
		w.Header().Set("Retry-After", "2")
		http.Error(w, "Please wait before trying again.", 429)
		return
	}
	u, err := a.accounts.Authenticate(ctx, email, password)
	if errors.Is(err, user.ErrInvalid) {
		fail("The credentials do not match our records.")
		return
	}
	if err != nil {
		unavailable(w)
		return
	}
	if !u.Active {
		fail("Your account is not activated yet. Please contact the administrator.")
		return
	}
	to := destination(u, s.GetString(ctx, "intended"))
	if to == "" {
		fail("You do not have permission to access the admin panel.")
		return
	}
	if err := s.RenewToken(ctx); err != nil {
		unavailable(w)
		return
	}
	s.Remove(ctx, "intended")
	s.Put(ctx, "csrf", rand.Text())
	s.Put(ctx, "uid", u.ID)
	s.Put(ctx, "credential", u.CredentialTag())
	remember := r.PostForm.Get("remember") == "1"
	s.RememberMe(ctx, remember)
	if remember {
		s.SetDeadline(ctx, time.Now().Add(30*24*time.Hour))
	}
	http.Redirect(w, r, to, 303)
}
