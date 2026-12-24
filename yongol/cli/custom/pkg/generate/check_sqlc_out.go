//ff:func feature=generate type=rule control=iteration dimension=1
//ff:what checkSQLCOut — DB 폴더 sqlc.yaml의 Go 출력이 모두 <backend>/internal/db인지(레거시 checkSqlcOutPath)
package generate

import (
	"fmt"
	"path/filepath"
)

// checkSQLCOut requires, as the legacy checkSqlcOutPath did, that every Go
// output of the user's sqlc.yaml in the database folder dbDir
// (specs/dbs/<name>) is <backend>/internal/db: the generated model package
// imports the queries from there.
func checkSQLCOut(dbDir, backend string) error {
	dirs, err := sqlcOutDirs(dbDir)
	if err != nil {
		return fmt.Errorf("sqlc.yaml: %w", err)
	}
	want, _ := filepath.Abs(filepath.Join(backend, "internal", "db"))
	if len(dirs) == 0 {
		return fmt.Errorf("sqlc.yaml: no sql entry")
	}
	for _, d := range dirs {
		if got, _ := filepath.Abs(d); got != want {
			return fmt.Errorf("sqlc.yaml: gen.go.out resolves to %s, want %s (the generated backend's internal/db)", got, want)
		}
	}
	return nil
}
