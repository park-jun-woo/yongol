//ff:func feature=orchestrator type=test control=sequence
//ff:what databaseNames 시험 — 폴더 이름 순, 숨김·.md 무시, 다른 파일은 PGP-001, dbs/가 파일이면 PGP-001, 없으면 DB 없음
package yongol

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestDatabaseNames(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"dbs/main/users.sql": accountDDL,
		"dbs/logs/logs.sql":  "",
		"dbs/README.md":      "notes\n",
		"dbs/.keep":          "x",
		"dbs/x.sql":          accountDDL,
		"file":               "x",
	})
	names, diags := databaseNames(filepath.Join(dir, "dbs"))
	if !slices.Equal(names, []string{"logs", "main"}) || len(diags) != 1 || diags[0].Code != schema.CodeRead || diags[0].Pos.File != filepath.Join(dir, "dbs", "x.sql") {
		t.Fatalf("names %v, diagnostics %v", names, diags)
	}
	if names, diags := databaseNames(filepath.Join(dir, "none")); names != nil || diags != nil {
		t.Fatalf("no dbs/: %v, %v", names, diags)
	}
	if _, diags := databaseNames(filepath.Join(dir, "file")); len(diags) != 1 || diags[0].Code != schema.CodeRead {
		t.Fatalf("dbs/ is a file: %v", diags)
	}
}
