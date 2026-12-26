package packages

import (
	"testing"
	"testing/fstest"
)

func TestMigrationOrderAcrossPackages(t *testing.T) {
	files := fstest.MapFS{
		"alpha/database/migrations/002_create_child.sql": {Data: []byte("child")},
		"zulu/database/migrations/001_create_parent.sql": {Data: []byte("parent")},
		"alpha/resources/views/ignore.sql":               {},
	}
	migrations, err := collect(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(migrations) != 2 || migrations[0].SQL != "parent" || migrations[1].SQL != "child" {
		t.Fatal(migrations)
	}
	files["other/database/migrations/001_create_parent.sql"] = &fstest.MapFile{}
	if _, err := collect(files); err == nil {
		t.Fatal("duplicate migration names must fail before registration")
	}
}
