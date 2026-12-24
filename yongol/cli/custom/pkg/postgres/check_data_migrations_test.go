//ff:func feature=postgres type=test control=sequence
//ff:what checkDataMigrations — @data_migration 경로가 DB 폴더 기준(또는 절대 경로)의 보통 파일이면 진단이 없고, 없거나 폴더면 PGV-011인지
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestCheckDataMigrations(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "migrations"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "migrations", "accounts.sql")
	if err := os.WriteFile(file, []byte("SELECT 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	good := []schema.Table{{Name: "a", DataMigration: "migrations/accounts.sql"}, {Name: "b", DataMigration: file}, {Name: "c"}}
	if got := checkDataMigrations(dir, good); got != nil {
		t.Errorf("good: %v", got)
	}
	bad := []schema.Table{{Name: "a", DataMigration: "migrations/missing.sql"}, {Name: "b", DataMigration: "migrations"}}
	got := checkDataMigrations(dir, bad)
	if len(got) != 2 || got[0].Code != schema.CodeDataMigrationMissing || got[1].Code != schema.CodeDataMigrationMissing {
		t.Errorf("bad: %v", got)
	}
}
