package config

import (
	"github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/mysql/facades"
)

func database(c config.Config) {
	// A fresh checkout can still serve the welcome and liveness routes.
	if c.EnvString("DB_CONNECTION") != "mysql" || c.EnvString("DB_HOST") != "127.0.0.1" || c.EnvString("DB_PORT") != "3306" || c.EnvString("DB_USERNAME") == "" || c.EnvString("DB_PASSWORD") == "" {
		return
	}
	switch c.EnvString("DB_DATABASE") {
	case "mahi-go-crm", "mahi-go-crm-test":
	default:
		return
	}
	c.Add("database", map[string]any{
		"default": "mysql",
		"connections": map[string]any{"mysql": map[string]any{
			"host": c.Env("DB_HOST"), "port": c.Env("DB_PORT"),
			"database": c.Env("DB_DATABASE"), "username": c.Env("DB_USERNAME"),
			"password": c.Env("DB_PASSWORD"), "charset": "utf8mb4",
			"via": func() (driver.Driver, error) { return facades.Mysql("mysql") },
		}},
		"pool":       map[string]any{"max_idle_conns": 2, "max_open_conns": 10, "conn_max_lifetime": 600, "conn_max_idletime": 120},
		"migrations": map[string]any{"table": "migrations"},
	})
}
