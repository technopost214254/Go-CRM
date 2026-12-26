package migrations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	db "github.com/goravel/framework/contracts/database"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/database/migration"
)

const Development = "mahi-go-crm"
const Test = "mahi-go-crm-test"

var errTestOnly = errors.New("rollback is restricted to the test database")

func validate(c db.Config, expected, actual string, port int) error {
	if (expected != Development && expected != Test) || c.Host != "127.0.0.1" || c.Port != 3306 || port != 3306 || c.Database != expected || actual != expected || c.Dsn != "" {
		return errors.New("database target mismatch")
	}
	return nil
}

func Connection(app foundation.Application, expected string) (*sql.DB, error) {
	if app.MakeConfig().GetString("database.connections.mysql.database") != expected {
		return nil, errors.New("missing or invalid local MySQL configuration for " + expected)
	}
	orm := app.MakeOrm()
	if orm == nil || orm.Query() == nil {
		return nil, errors.New("MySQL unavailable")
	}
	pool, err := orm.DB()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var actual string
	var port int
	if err = pool.QueryRowContext(ctx, "SELECT DATABASE(), @@port").Scan(&actual, &port); err != nil {
		return nil, err
	}
	return pool, validate(orm.Config(), expected, actual, port)
}

func Run(app foundation.Application, expected string, rollback bool) error {
	if rollback && expected != Test {
		return errTestOnly
	}
	if _, err := Connection(app, expected); err != nil {
		return err
	}
	s := app.MakeSchema()
	if err := register(s); err != nil {
		return err
	}
	m := migration.NewMigrator(app.MakeArtisan(), s, "migrations")
	if rollback {
		return m.Rollback(0, 0)
	}
	return m.Run()
}
