//ff:func feature=generate type=test control=sequence
//ff:what Check 시험 — DB가 없거나 하나면 진단 없음, 둘 이상이면 dbs/ 자리에 PGV-006 하나(이름 순), DB 폴더 sqlc.yaml이 틀리면 그 진단(PGV-012)이 뒤따르는지
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheck(t *testing.T) {
	if d := Check(&yongol.Fullstack{}); d != nil {
		t.Fatalf("no database: %v", d)
	}
	if d := Check(&yongol.Fullstack{Databases: map[string]*yongol.Database{"main": {}}}); d != nil {
		t.Fatalf("one database: %v", d)
	}
	d := Check(&yongol.Fullstack{SpecsDir: "specs", Databases: map[string]*yongol.Database{"main": {}, "logs": {}}})
	if len(d) != 1 || d[0].Code != schema.CodeSeveralDatabases || d[0].Level != diagnostic.LevelCheck || d[0].Phase != diagnostic.PhaseValidate || d[0].Pos.File != filepath.Join("specs", "dbs") {
		t.Fatalf("two databases: %v", d)
	}
	if want := "2 databases (logs, main); yongl gen generates one database for now"; d[0].Message != want {
		t.Fatalf("message %q", d[0].Message)
	}
	specs := t.TempDir()
	if err := os.MkdirAll(filepath.Join(specs, "dbs", "main"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(specs, "dbs", "main", "sqlc.yaml"), []byte("version: \"2\"\nsql:\n  - schema: .\n    gen:\n      go:\n        sql_package: database/sql\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d = Check(&yongol.Fullstack{SpecsDir: specs, Databases: map[string]*yongol.Database{"main": {}, "logs": {}}})
	if len(d) != 2 || d[0].Code != schema.CodeSeveralDatabases || d[1].Code != schema.CodeSQLCPackage || d[1].Pos.File != filepath.Join(specs, "dbs", "main", "sqlc.yaml") {
		t.Fatalf("two databases, bad sqlc.yaml: %v", d)
	}
}
