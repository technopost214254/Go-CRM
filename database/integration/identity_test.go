//go:build integration

package integration

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"sync"
	"testing"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"mahi-go-crm/packages/user"
	"mahi-go-crm/bootstrap"
	"mahi-go-crm/database/migrations"
)

var testApp = sync.OnceValue(bootstrap.Boot)

func TestIdentity(t *testing.T) {
	app := testApp()
	pool, err := migrations.Connection(app, migrations.Test)
	if err != nil {
		t.Fatal(err)
	}
	var role user.Role
	if err := app.MakeOrm().Query().Where("id", 1).First(&role); err != nil {
		t.Fatal(err)
	}
	if role.ID != 1 || role.PermissionType != "all" || role.Permissions != nil {
		t.Fatal("seeded administrator role missing or invalid")
	}
	tx, err := pool.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	insert := func(query string, args ...any) int64 {
		t.Helper()
		result, err := tx.Exec(query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	checkError := func(code uint16, q string, args ...any) {
		t.Helper()
		_, err := tx.Exec(q, args...)
		var my *mysql.MySQLError
		if !errors.As(err, &my) || my.Number != code {
			t.Fatalf("expected MySQL %d, got %v", code, err)
		}
	}
	checkCount := func(want int, q string, args ...any) {
		t.Helper()
		var n int
		if err := tx.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Fatalf("got %d, want %d", n, want)
		}
	}
	restricted := insert("INSERT INTO roles(name,permission_type,permissions) VALUES('Sales','custom',JSON_ARRAY('leads'))")
	empty := insert("INSERT INTO roles(name,permission_type,permissions) VALUES('Empty','custom',JSON_ARRAY())")
	checkCount(1, "SELECT COUNT(*) FROM roles WHERE id=? AND JSON_CONTAINS(permissions,JSON_QUOTE('leads'))", restricted)
	checkCount(1, "SELECT COUNT(*) FROM roles WHERE id=? AND JSON_LENGTH(permissions)=0", empty)
	suffix := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	const add = "INSERT INTO users(name,email,password,status,view_permission,role_id) VALUES('Fixture',?,?,?,?,?)"
	email := suffix + "@example.invalid"
	member := insert(add, email, hash, true, "group", restricted)
	disabled := insert(add, "disabled-"+email, nil, false, "individual", empty)
	insert(add, "global-"+email, hash, true, "global", role.ID)
	checkError(1062, add, email, hash, true, "global", role.ID)
	checkError(1452, add, "orphan-"+email, nil, false, "global", 0)
	checkCount(1, "SELECT COUNT(*) FROM users WHERE id=? AND password IS NULL AND status=0", disabled)
	group := insert("INSERT INTO `groups`(name) VALUES(?)", suffix)
	insert("INSERT INTO user_groups(group_id,user_id) VALUES(?,?)", group, member)
	const count = "SELECT COUNT(*) FROM user_groups WHERE group_id=? AND user_id=?"
	checkCount(1, count, group, member)
	if _, err = tx.Exec("DELETE FROM roles WHERE id=?", restricted); err != nil {
		t.Fatal(err)
	}
	checkCount(0, count, group, member)
	checkCount(0, "SELECT COUNT(*) FROM users WHERE id=?", member)
	insert("INSERT INTO core_config(code,value) VALUES('general.general.locale_settings.locale','en')")
	insert("INSERT INTO user_password_resets(email,token) VALUES(?,?)", email, rand.Text())
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var id uint32
	if err = pool.QueryRow("SELECT id FROM users WHERE id=?", disabled).Scan(&id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("fixture rollback failed")
	}
}
