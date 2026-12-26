package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mahi-go-crm/bootstrap"
)

func TestCoreRoutes(t *testing.T) {
	router := bootstrap.BootHTTPOnly().MakeRoute()
	t.Run("welcome", func(t *testing.T) {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("unexpected welcome response: %d %s", w.Code, w.Header().Get("Content-Type"))
		}
		if body := w.Body.String(); !strings.Contains(body, "<h1>mahi-go-crm</h1>") || !strings.Contains(body, `href="/health"`) {
			t.Errorf("missing welcome heading or health link")
		}
	})
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodGet, "/missing", http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d", w.Code, tc.want)
			}
			if tc.want == http.StatusOK {
				if ct := w.Header().Get("Content-Type"); strings.Split(ct, ";")[0] != "application/json" {
					t.Errorf("unexpected content type %q", ct)
				}
				if got := strings.TrimSpace(w.Body.String()); got != `{"status":"ok"}` {
					t.Errorf("unexpected response %q", got)
				}
			}
		})
	}
}
