package migrations

import (
	"fmt"
	"mahi-go-crm/packages"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/database/schema"
)

type createTable struct {
	query            orm.Orm
	name, ddl, table string
}

func (m createTable) Signature() string { return m.name }
func (m createTable) Up() error {
	_, err := m.query.Query().Exec(m.ddl)
	return err
}
func (m createTable) Down() error {
	if m.query.DatabaseName() != Test {
		return errTestOnly
	}
	_, err := m.query.Query().Exec("DROP TABLE `" + m.table + "`")
	return err
}

func register(s schema.Schema) error {
	files, err := packages.Migrations()
	if err != nil {
		return err
	}
	var list []schema.Migration
	for _, file := range files {
		name := strings.TrimSuffix(file.Name, ".sql")
		_, table, ok := strings.Cut(name, "_create_")
		if !ok || !strings.HasPrefix(file.SQL, "CREATE TABLE `"+table+"` (") {
			return fmt.Errorf("unexpected migration %s", name)
		}
		list = append(list, createTable{query: s.Orm(), name: name, ddl: file.SQL, table: table})
	}
	s.Register(list)
	return nil
}
