// Package packages provides the application with embedded feature migrations.
package packages

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
)

//go:embed */database/migrations/*.sql
var files embed.FS

type Migration struct{ Name, SQL string }

func Migrations() ([]Migration, error) { return collect(files) }

func collect(source fs.FS) ([]Migration, error) {
	paths, err := fs.Glob(source, "*/database/migrations/*.sql")
	if err != nil {
		return nil, err
	}
	seen := map[string]string{}
	var result []Migration
	for _, file := range paths {
		name := path.Base(file)
		if first, ok := seen[name]; ok {
			return nil, fmt.Errorf("duplicate migration %s and %s", first, file)
		}
		seen[name] = file
		data, err := fs.ReadFile(source, file)
		if err != nil {
			return nil, err
		}
		result = append(result, Migration{Name: name, SQL: string(data)})
	}
	// Foreign keys cross package boundaries. Preserve the original global order.
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}
