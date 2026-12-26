package core

import (
	_ "embed"
	"mahi-go-crm/packages"
	"net/http"
)

//go:embed resources/views/home.html
var homePage []byte

func RegisterRoutes(r packages.Router) {
	r.Get("/", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(homePage)
	}))
	r.Get("/health", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	}))
}
