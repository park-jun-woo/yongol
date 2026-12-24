//ff:func feature=generate type=generator control=sequence
//ff:what SQLC — 레거시처럼 DB 폴더(specs/dbs/<이름>)에서 PATH의 sqlc CLI로 사용자 sqlc.yaml을 생성한다
package generate

import (
	"fmt"
	"os/exec"
)

// SQLC runs `sqlc generate -f sqlc.yaml` in the database folder dbDir
// (specs/dbs/<name>) with the sqlc CLI found on PATH, as the legacy yongol
// generate did in specs/db (pkg/generate/gogin/generate_sqlc_gogin.go).
// sqlc.yaml is the user's (not an SSOT, not generated): it names the
// schema (the DDL directly in the folder, schema: .), the queries (the
// feature folders models/<featureId>) and the Go output directory. That
// the output is <arts>/backend/internal/db is checked by the caller
// (checkSQLCOut in generateDB), not here.
func SQLC(dbDir string) error {
	cmd := exec.Command("sqlc", "generate", "-f", "sqlc.yaml")
	cmd.Dir = dbDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sqlc generate: %w — %s", err, out)
	}
	return nil
}
