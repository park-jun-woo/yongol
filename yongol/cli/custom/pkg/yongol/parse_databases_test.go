//ff:func feature=orchestrator type=test control=sequence
//ff:what parseDatabases 시험 — dbs/가 없으면 DB 없음, 폴더마다 DB(DDL·models/), models/ 없으면 쿼리 없음, 앞선 DB와 같은 쿼리 이름은 MOV-001로 빠진다
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestParseDatabases(t *testing.T) {
	none := &Fullstack{SpecsDir: t.TempDir()}
	if out := parseDatabases(none); len(out) != 0 || len(none.ParseDiagnostics) != 0 {
		t.Fatalf("no dbs/: %+v, %v", out, none.ParseDiagnostics)
	}
	one := &Fullstack{SpecsDir: writeTree(t, accountFiles)}
	if out := parseDatabases(one); len(out) != 1 || out["main"].Dialect != schema.DialectPostgres || len(out["main"].Tables) != 1 || len(out["main"].Queries) != 1 || len(one.ParseDiagnostics) != 0 {
		t.Fatalf("one database: %+v, %v", out["main"], one.ParseDiagnostics)
	}
	many := &Fullstack{SpecsDir: writeTree(t, map[string]string{
		"dbs/a/users.sql":            accountDDL,
		"dbs/a/models/account/q.sql": accountModels,
		"dbs/b/logs.sql":             "CREATE TABLE logs (\n  id bigint PRIMARY KEY\n);\n",
		"dbs/b/models/log/q.sql":     accountModels + "\n-- name: LogFindByID :one\nSELECT id FROM logs WHERE id = @id;\n",
		"dbs/c/tags.sql":             "CREATE TABLE tags (\n  id bigint PRIMARY KEY\n);\n",
	})}
	out := parseDatabases(many)
	if len(out) != 3 || len(out["a"].Queries) != 1 || len(out["b"].Queries) != 1 || out["b"].Queries[0].Name != "LogFindByID" || out["c"].Queries != nil || len(out["c"].Tables) != 1 {
		t.Fatalf("several databases: %+v", out)
	}
	if d := many.ParseDiagnostics; len(d) != 1 || d[0].Code != schema.CodeQueryDuplicate {
		t.Fatalf("diagnostics: %v", d)
	}
}
