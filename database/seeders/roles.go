package seeders

import (
	lead "mahi-go-crm/packages/lead/database/seeders"
	user "mahi-go-crm/packages/user/database/seeders"

	"github.com/goravel/framework/contracts/database/seeder"
	"github.com/goravel/framework/contracts/foundation"

	"mahi-go-crm/database/migrations"
)

func Run(app foundation.Application, target string) error {
	pool, err := migrations.Connection(app, target)
	if err != nil {
		return err
	}
	if err := app.MakeSeeder().Call([]seeder.Seeder{user.Administrator{Pool: pool}}); err != nil {
		return err
	}
	return lead.InitialPipeline(pool)
}
