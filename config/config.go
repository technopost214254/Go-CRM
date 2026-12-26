package config

import (
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/foundation"
	"github.com/goravel/gin/facades"
)

func Boot() {
	c := foundation.App.MakeConfig()
	database(c)
	c.Add("app", map[string]any{
		"name":     c.Env("APP_NAME", "mahi-go-crm"),
		"env":      c.Env("APP_ENV", "local"),
		"debug":    c.Env("APP_DEBUG", false),
		"key":      c.Env("APP_KEY", ""),
		"timezone": "UTC",
		"locale":   "en",
	})
	c.Add("http", map[string]any{
		"default": "gin",
		"host":    c.Env("APP_HOST", "127.0.0.1"),
		"port":    c.Env("APP_PORT", "8080"),
		"drivers": map[string]any{
			"gin": map[string]any{
				"route": func() (route.Route, error) { return facades.Route("gin"), nil },
			},
		},
	})
	c.Add("logging", map[string]any{
		"default": "single",
		"channels": map[string]any{
			"single": map[string]any{"driver": "single", "path": "storage/logs/app.log", "level": "info"},
		},
	})
}
