//ff:func feature=generate type=test control=sequence
//ff:what checkSQLCMissing 시험 — 쿼리가 있는 DB 폴더에 sqlc.yaml이 없으면 PGV-013(check) 하나, 쿼리가 없거나 sqlc.yaml이 있으면 진단 없음, Check가 DB마다 부른다
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckSQLCMissing(t *testing.T) {
	dir := t.TempDir()
	if got := checkSQLCMissing(dir, 0); got != nil {
		t.Fatalf("no queries: %v", got)
	}
	got := checkSQLCMissing(dir, 2)
	if len(got) != 1 || got[0].Code != schema.CodeSQLCMissing || got[0].Level != diagnostic.LevelCheck || got[0].Phase != diagnostic.PhaseValidate || got[0].Pos.File != filepath.Join(dir, "sqlc.yaml") {
		t.Fatalf("queries, no sqlc.yaml: %v", got)
	}
	specs := t.TempDir()
	if err := os.MkdirAll(filepath.Join(specs, "dbs", "main"), 0o755); err != nil {
		t.Fatal(err)
	}
	fs := &yongol.Fullstack{SpecsDir: specs, Databases: map[string]*yongol.Database{"main": {Queries: []schema.Query{{Name: "GetUser"}}}}}
	if d := Check(fs); len(d) != 1 || d[0].Code != schema.CodeSQLCMissing {
		t.Fatalf("Check, no sqlc.yaml: %v", d)
	}
	if err := os.WriteFile(filepath.Join(specs, "dbs", "main", "sqlc.yaml"), []byte("version: \"2\"\nsql:\n  - schema: .\n    queries: models\n    gen:\n      go:\n        sql_package: pgx/v5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := checkSQLCMissing(filepath.Join(specs, "dbs", "main"), 1); got != nil {
		t.Fatalf("sqlc.yaml present: %v", got)
	}
	if d := Check(fs); d != nil {
		t.Fatalf("Check, good sqlc.yaml: %v", d)
	}
}
