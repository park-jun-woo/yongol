//ff:func feature=generate type=test control=sequence
//ff:what checkSQLCConfig 시험 — 바른 sqlc.yaml은 진단 없음, sql_package·schema·queries가 틀리면 PGV-012(check)·PGL-002(lint)·덮이지 않은 feature 폴더마다 PGL-003(lint)
package generate

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckSQLCConfig(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"auth", "account", ".hidden"} {
		if err := os.MkdirAll(filepath.Join(dir, "models", f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "sqlc.yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := checkSQLCConfig(dir); got != nil {
		t.Fatalf("no sqlc.yaml: %v", got)
	}
	write("version: \"2\"\nsql:\n  - engine: postgresql\n    schema: .\n    queries: [models/auth, ./models/account/]\n    gen:\n      go:\n        out: out\n        sql_package: pgx/v5\n")
	if got := checkSQLCConfig(dir); got != nil {
		t.Fatalf("good: %v", got)
	}
	write("version: \"2\"\nsql:\n  - engine: postgresql\n    schema: [./]\n    queries: models\n    gen:\n      go:\n        sql_package: pgx/v5\n")
	if got := checkSQLCConfig(dir); got != nil {
		t.Fatalf("good, models covers all: %v", got)
	}
	write("version: \"2\"\nsql:\n  - engine: postgresql\n    schema: schema.sql\n    queries: [models/auth]\n    gen:\n      go:\n        out: out\n")
	got := checkSQLCConfig(dir)
	file := filepath.Join(dir, "sqlc.yaml")
	want := []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: file}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: schema.CodeSQLCPackage, Message: `sql[0] gen.go.sql_package is "", want "pgx/v5"`},
		{Pos: diagnostic.Pos{File: file}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: schema.CodeSQLCSchema, Message: `sql[0] schema does not include "." (the DDL of the database folder)`},
		{Pos: diagnostic.Pos{File: file}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: schema.CodeSQLCQueries, Message: "sql[0] queries does not cover models/account"},
	}
	if len(got) != len(want) {
		t.Fatalf("bad: %v", got)
	}
	for i := range want {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("bad[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
