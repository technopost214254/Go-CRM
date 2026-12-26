package packages

import "net/http"

// Router keeps feature handlers independent of Goravel's request context.
type Router interface {
	Get(string, http.Handler)
	Post(string, http.Handler)
	Delete(string, http.Handler)
	StaticFile(string, string)
}

type Environment interface {
	EnvString(string, ...string) string
	EnvBool(string, ...bool) bool
}
