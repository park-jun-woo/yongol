//ff:func feature=cli type=test control=sequence
//ff:what checkDDL — DB 폴더와 파일 하나, specs 폴더(dbs/ 아래 DB마다, 다른 SSOT 진단은 빼고; dbs/가 없으면 PGP-001), 진단은 공용 꼴(수준 채움)로
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckDDL(t *testing.T) {
	dir := writeTree(t, map[string]string{"users.sql": goodDDL, "bad.sql": "CREATE TYPE mood AS ENUM ('a');\n"})
	if diags := checkDDL(dir, true, checkOptions{}); len(diags) != 1 || diags[0].Level != diagnostic.LevelCheck || diags[0].Code != schema.CodeUnsupportedStatement {
		t.Errorf("dir: %v", diags)
	}
	if diags := checkDDL(filepath.Join(dir, "users.sql"), false, checkOptions{}); len(diags) != 0 {
		t.Errorf("file: %v", diags)
	}
	specs := writeTree(t, map[string]string{
		"manifest.yaml":                  goodManifest,
		"dbs/main/users.sql":             goodDDL,
		"dbs/main/models/user/users.sql": "SELECT 1;\n",
		"dbs/logs/logs.sql":              "CREATE INDEX ON nope (id);\n",
		"dbs/x.sql":                      goodDDL,
	})
	diags := checkDDL(specs, true, checkOptions{})
	if len(diags) != 2 || diags[0].Code != schema.CodeRead || diags[0].File != filepath.Join(specs, "dbs", "x.sql") || diags[1].Code != schema.CodeUnknownTable {
		t.Errorf("specs folder: %v", diags)
	}
	empty := writeTree(t, map[string]string{"manifest.yaml": goodManifest})
	if diags := checkDDL(empty, true, checkOptions{}); len(diags) != 1 || diags[0].Code != schema.CodeRead || diags[0].File != filepath.Join(empty, "dbs") {
		t.Errorf("no dbs/: %v", diags)
	}
}
