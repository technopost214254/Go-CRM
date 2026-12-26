//go:build integration

package integration

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"mahi-go-crm/packages/admin"
	"mahi-go-crm/packages/user"
	"mahi-go-crm/database/migrations"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestAuthentication(t *testing.T) {
	pool, err := migrations.Connection(testApp(), migrations.Test)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	fixture := func(q string, args ...any) int64 {
		t.Helper()
		res, err := tx.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	password := rand.Text()
	php := exec.Command("php", "-r", "echo password_hash(stream_get_contents(STDIN), PASSWORD_BCRYPT, ['cost'=>4]);")
	php.Stdin = strings.NewReader(password)
	hash, err := php.Output()
	if err != nil || !strings.HasPrefix(string(hash), "$2y$") {
		t.Fatal("PHP bcrypt fixture failed")
	}
	email := rand.Text() + "@example.invalid"
	id := fixture("INSERT INTO users(name,email,password,status,role_id) VALUES ('Test',?,?,1,1)", email, hash)
	limited := fixture("INSERT INTO roles(name,permission_type,permissions) VALUES('Limited','custom',JSON_ARRAY('leads'))")
	empty := fixture("INSERT INTO roles(name,permission_type,permissions) VALUES('Empty','custom',JSON_ARRAY())")
	h := admin.New(pool, user.Accounts{DB: tx}, false)
	if os.Getenv("MAHI_BROWSER_TEST") == "1" {
		mux := http.NewServeMux()
		mux.Handle("/admin/", h)
		mux.Handle("/build/", http.StripPrefix("/build/", http.FileServer(http.Dir("../../public/build"))))
		server := httptest.NewServer(mux)
		defer server.Close()
		cmd := exec.Command("node", "../../tests/session.mjs", server.URL)
		cmd.Stdin = strings.NewReader(email + "\n" + password)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("browser session: %v %s", err, output)
		}
		t.Log("React sign-in, refresh, logout and guest redirect passed")
	}
	var cookie *http.Cookie
	const login = "/admin/login"
	const dashboard = "/admin/dashboard"
	const leads = "/admin/leads"
	const logout = "/admin/logout"
	send := func(method, path string, form url.Values, code int, location string) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if method == "DELETE" {
			r.Header.Set("X-CSRF-Token", form.Get("_token"))
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code || w.Header().Get("Location") != location {
			t.Fatalf("%s %s got %d %s", method, path, w.Code, w.Header().Get("Location"))
		}
		for _, c := range w.Result().Cookies() {
			if c.Name != "mahi_go_crm_session" {
				continue
			}
			if c.Value == "" {
				cookie = nil
				continue
			}
			cookie = c
			digest := sha256.Sum256([]byte(c.Value))
			key := base64.RawURLEncoding.EncodeToString(digest[:])
			t.Cleanup(func() {
				if _, err := pool.Exec("DELETE FROM sessions WHERE token=?", key); err != nil {
					t.Error(err)
				}
			})
		}
		return w.Body.String()
	}
	token := func(body string) string {
		match := regexp.MustCompile(`data-token="([^"]+)"`).FindStringSubmatch(body)
		if len(match) != 2 {
			t.Fatal("missing anti-forgery token")
		}
		return match[1]
	}
	send("GET", leads, nil, 303, login)
	csrf := token(send("GET", login, nil, 200, ""))
	guest := cookie
	form := url.Values{"email": {email}, "password": {password}}
	send("POST", login, form, 403, "")
	form.Set("_token", csrf)
	for _, bad := range []struct{ field, value, message string }{
		{"email", "invalid", "valid email"},
		{"password", "", "Enter your password"},
		{"password", "wrong-password", "credentials do not match"},
	} {
		original := form.Get(bad.field)
		form.Set(bad.field, bad.value)
		send("POST", login, form, 303, login)
		if !strings.Contains(send("GET", login, nil, 200, ""), bad.message) {
			t.Fatal("missing validation feedback")
		}
		form.Set(bad.field, original)
	}
	fixture("UPDATE users SET status=0 WHERE id=?", id)
	send("POST", login, form, 303, login)
	if !strings.Contains(send("GET", login, nil, 200, ""), "not activated") {
		t.Fatal("disabled account")
	}
	fixture("UPDATE users SET status=1,role_id=? WHERE id=?", empty, id)
	send("POST", login, form, 303, login)
	if !strings.Contains(send("GET", login, nil, 200, ""), "do not have permission") {
		t.Fatal("empty permissions")
	}
	fixture("UPDATE users SET role_id=1 WHERE id=?", id)
	form.Set("remember", "1")
	send("POST", login, form, 303, leads)
	if cookie == nil || cookie.Value == guest.Value || !cookie.HttpOnly || cookie.MaxAge < 1 || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("invalid remembered session cookie")
	}
	loggedIn := cookie
	send("GET", login, nil, 303, dashboard)
	fresh := token(send("GET", leads, nil, 200, ""))
	if fresh == csrf {
		t.Fatal("csrf did not rotate")
	}
	send("DELETE", logout, form, 403, "")
	form.Set("_token", fresh)
	send("DELETE", logout, form, 303, login)
	cookie = loggedIn
	send("GET", dashboard, nil, 303, login)
	fixture("UPDATE users SET role_id=? WHERE id=?", limited, id)
	form.Set("_token", token(send("GET", login, nil, 200, "")))
	form.Del("remember")
	send("POST", login, form, 303, leads)
	if cookie == nil || !cookie.Expires.IsZero() {
		t.Fatal("expected browser session")
	}
	send("GET", dashboard, nil, 403, "")
	send("GET", leads, nil, 200, "")
	fixture("UPDATE users SET status=0 WHERE id=?", id)
	send("GET", leads, nil, 303, login)
	if cookie != nil {
		t.Fatal("disabled session still present")
	}
	fixture("UPDATE users SET status=1 WHERE id=?", id)
	form.Set("_token", token(send("GET", login, nil, 200, "")))
	send("POST", login, form, 303, leads)
	fixture("UPDATE users SET password=NULL WHERE id=?", id)
	send("GET", leads, nil, 303, login)
	if cookie != nil {
		t.Fatal("credential change did not revoke session")
	}
}
