package bootstrap

import (
	gh "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"mahi-go-crm/packages"
	"net/http"
)

type routerAdapter struct{ router route.Router }

var _ packages.Router = routerAdapter{}

func wrap(h http.Handler) func(gh.Context) gh.Response {
	return func(c gh.Context) gh.Response {
		h.ServeHTTP(c.Response().Writer(), c.Request().Origin())
		return nil
	}
}
func (r routerAdapter) Get(path string, h http.Handler)    { r.router.Get(path, wrap(h)) }
func (r routerAdapter) Post(path string, h http.Handler)   { r.router.Post(path, wrap(h)) }
func (r routerAdapter) Delete(path string, h http.Handler) { r.router.Delete(path, wrap(h)) }
func (r routerAdapter) StaticFile(path, file string)       { r.router.StaticFile(path, file) }
