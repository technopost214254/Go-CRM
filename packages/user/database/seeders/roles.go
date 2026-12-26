package seeders

import (
	"database/sql"
	"errors"
)

type Administrator struct{ Pool *sql.DB }

func (Administrator) Signature() string { return "AdministratorRole" }

// Preserve existing records, including any custom role already occupying ID 1.
func (s Administrator) Run() error {
	var name, kind string
	err := s.Pool.QueryRow("SELECT name, permission_type FROM roles WHERE id=1").Scan(&name, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = s.Pool.Exec("INSERT INTO roles (id,name,description,permission_type) VALUES (1,'Administrator','Administrator Role','all')")
		return err
	}
	if err != nil {
		return err
	}
	if name != "Administrator" || kind != "all" {
		return errors.New("role 1 differs from the initial Administrator role, leaving it untouched")
	}
	return nil
}
