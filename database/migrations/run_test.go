package migrations

import (
	"errors"
	"testing"

	db "github.com/goravel/framework/contracts/database"
)

func TestTargetValidation(t *testing.T) {
	good := db.Config{Host: "127.0.0.1", Port: 3306, Database: Test}
	if err := validate(good, Test, Test, 3306); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []db.Config{
		{Host: "elsewhere", Port: 3306, Database: Test},
		{Host: good.Host, Port: 3307, Database: Test},
		{Host: good.Host, Port: 3306, Database: Development},
		{Host: good.Host, Port: 3306, Database: Test, Dsn: "override"},
	} {
		if validate(bad, Test, Test, 3306) == nil {
			t.Error("accepted mismatched configuration")
		}
	}
	if validate(good, Test, Development, 3306) == nil || validate(good, Test, Test, 3307) == nil {
		t.Error("accepted wrong server response")
	}
	good.Database = "unrelated"
	if validate(good, good.Database, good.Database, 3306) == nil {
		t.Error("accepted unapproved schema")
	}
	if !errors.Is(Run(nil, Development, true), errTestOnly) {
		t.Error("development rollback must be rejected before connecting")
	}
}
