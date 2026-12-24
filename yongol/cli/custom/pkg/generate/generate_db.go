//ff:func feature=generate type=generator control=sequence
//ff:what generateDB — DB 폴더(specs/dbs/<이름>)에 sqlc.yaml이 있으면 sqlc로 internal/db를 만들고 쿼리마다 yongol/model do를 internal/model에 쓴다
package generate

import (
	"os"
	"path/filepath"
)

// generateDB runs sqlc when <dbDir>/sqlc.yaml exists (dbDir is the
// database folder specs/dbs/<name>; its output must be
// <backend>/internal/db) and writes internal/model: one TANGDOWN do per
// query (the reference yongol/model). It reports whether a database
// exists; without a database folder ("") or sqlc.yaml there is none and
// nothing is written. ws says that the backend has a WebSocket server,
// whose messages a transaction holds back until its commit.
func generateDB(dbDir, backend, module string, ws bool) (bool, error) {
	if _, err := os.Stat(filepath.Join(dbDir, "sqlc.yaml")); dbDir == "" || err != nil {
		return false, nil
	}
	if err := checkSQLCOut(dbDir, backend); err != nil {
		return false, err
	}
	if err := SQLC(dbDir); err != nil {
		return false, err
	}
	queries, err := sqlcQueries(filepath.Join(backend, "internal", "db"))
	if err != nil {
		return false, err
	}
	data := struct {
		Module  string
		Queries []string
		WS      bool
	}{module, queries, ws}
	return true, renderTemplate("model.go.tmpl", filepath.Join(backend, "internal", "model", "model.go"), data)
}
