package bootstrap

import (
	"database/sql"
	"mahi-go-crm/packages/webform"
	"net/http"

	contracts "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database"
	"github.com/goravel/framework/foundation"
	frameworkhttp "github.com/goravel/framework/http"
	"github.com/goravel/framework/log"
	"github.com/goravel/framework/route"
	"github.com/goravel/framework/validation"
	"github.com/goravel/framework/view"
	"github.com/goravel/gin"
	"github.com/goravel/mysql"

	"mahi-go-crm/config"
	"mahi-go-crm/database/migrations"
	"mahi-go-crm/packages/admin"
	"mahi-go-crm/packages/core"
	"mahi-go-crm/packages/user"
)

func Boot() contracts.Application {
	return boot(true)
}

// BootHTTPOnly keeps router tests independent of the local database.
func BootHTTPOnly() contracts.Application {
	return boot(false)
}

func boot(useDB bool) contracts.Application {
	return foundation.Setup().
		WithConfig(config.Boot).
		WithProviders(func() []contracts.ServiceProvider {
			providers := []contracts.ServiceProvider{
				&log.ServiceProvider{}, &frameworkhttp.ServiceProvider{}, &validation.ServiceProvider{},
				&view.ServiceProvider{}, &route.ServiceProvider{}, &gin.ServiceProvider{},
			}
			if useDB && foundation.App.MakeConfig().GetString("database.default") == "mysql" {
				providers = append(providers, &database.ServiceProvider{}, &mysql.ServiceProvider{})
			}
			return providers
		}).
		WithRouting(func() {
			app := foundation.App
			router := routerAdapter{app.MakeRoute()}
			core.RegisterRoutes(router)
			var publicDB *sql.DB
			var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "Sign-in is temporarily unavailable.", 503)
			})
			if useDB && app.MakeConfig().GetString("app.env") != "testing" {
				if pool, err := migrations.Connection(app, migrations.Development); err == nil {
					publicDB = pool
					handler = admin.New(pool, user.Accounts{DB: pool}, app.MakeConfig().EnvBool("SESSION_SECURE_COOKIE", false))
				}
			}
			admin.RegisterRoutes(router, handler)
			webform.RegisterForms(router, publicDB)
		}).
		Create()
}
