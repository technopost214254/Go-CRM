package main

import (
	"fmt"
	"log"
	"mahi-go-crm/packages/crm"
	"os"
	"strings"

	"mahi-go-crm/packages/user"
	"mahi-go-crm/bootstrap"
	"mahi-go-crm/database/migrations"
	"mahi-go-crm/database/seeders"
)

func main() {
	args := strings.Join(os.Args[1:], " ")
	if len(os.Args) == 1 {
		bootstrap.Boot().Start()
		return
	}
	if len(os.Args) == 3 && (os.Args[1] == "admin:create" || os.Args[1] == "admin:password") {
		if !user.ValidEmail(os.Args[2]) || strings.HasPrefix(os.Args[2], "-") {
			log.Fatal("invalid administrator email")
		}
		pool, err := migrations.Connection(bootstrap.Boot(), migrations.Development)
		if err != nil {
			log.Fatal(err)
		}
		if err = user.Administrator(pool, os.Args[2], os.Args[1] == "admin:create"); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Administrator credentials updated")
		return
	}
	target := migrations.Development
	switch args {
	case "mail:sync", "hooks:work", "mail:work", "db:check", "seed", "migrate --env=.env.migrate":
	case "migrate --env=.env.test", "rollback --env=.env.test", "seed --env=.env.test":
		target = migrations.Test
	default:
		log.Fatal("use db:check, seed, migrate --env=.env.migrate or migrate/rollback/seed --env=.env.test")
	}
	app := bootstrap.Boot()
	var err error
	switch os.Args[1] {
	case "mail:sync", "hooks:work", "mail:work":
		pool, e := migrations.Connection(app, target)
		if e != nil {
			log.Fatal(e)
		}
		switch os.Args[1] {
		case "mail:sync":
			err = crm.SyncInbox(pool, app.MakeConfig())
		case "hooks:work":
			err = crm.HookWorker(app.Context(), pool, app.MakeConfig())
		default:
			err = crm.Worker(app.Context(), pool, app.MakeConfig())
		}
	case "db:check":
		_, err = migrations.Connection(app, target)
	case "seed":
		err = seeders.Run(app, target)
	case "migrate", "rollback":
		err = migrations.Run(app, target, os.Args[1] == "rollback")
	default:
		log.Fatal("invalid arguments")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(os.Args[1], "OK", target)
}
