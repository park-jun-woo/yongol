//ff:func feature=cli type=test control=sequence
//ff:what specsDatabases — 그 SSOT 자리가 없으면 code 진단 하나(dbs/ 자리), 있으면 ParseAll 파싱 진단 중 접두사가 맞는 것만
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSpecsDatabases(t *testing.T) {
	none := writeTree(t, map[string]string{"manifest.yaml": goodManifest})
	d := specsDatabases(none, "PG", yongol.KindDDL, schema.CodeRead, "missing")
	if len(d) != 1 || d[0].Code != schema.CodeRead || d[0].Level != diagnostic.LevelCheck || d[0].Phase != diagnostic.PhaseParse || d[0].File != filepath.Join(none, "dbs") || d[0].Message != "missing" {
		t.Fatalf("absent: %v", d)
	}
	specs := writeTree(t, map[string]string{
		"manifest.yaml":                  goodManifest,
		"dbs/main/users.sql":             "CREATE INDEX ON nope (id);\n",
		"dbs/main/models/user/users.sql": "SELECT 1;\n",
	})
	if d := specsDatabases(specs, "MO", yongol.KindModels, schema.CodeQueryRead, "missing"); len(d) != 1 || d[0].Code != schema.CodeQueryNoName {
		t.Fatalf("models: %v", d)
	}
	if d := specsDatabases(specs, "PG", yongol.KindDDL, schema.CodeRead, "missing"); len(d) != 1 || d[0].Code != schema.CodeUnknownTable {
		t.Fatalf("ddl: %v", d)
	}
}
