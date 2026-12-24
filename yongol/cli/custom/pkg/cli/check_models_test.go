//ff:func feature=cli type=test control=sequence
//ff:what checkModels — models 폴더(배치 검사 포함), manifest.yaml이 있는 specs 폴더(DB마다 dbs/<이름>/models/, DB 사이 같은 이름은 MOV-001, 다른 SSOT 진단은 빼고), 파일 하나, 진단은 공용 꼴(수준 채움)로
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckModels(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"dbs/main/models/user/users.sql": goodModels,
		"dbs/main/models/user/bad.sql":   "SELECT 1;\n",
		"dbs/main/models/root.sql":       goodModels,
		"dbs/main/users.sql":             goodDDL + "CREATE INDEX ON nope (id);\n",
		"dbs/logs/models/log/users.sql":  goodModels,
		"manifest.yaml":                  goodManifest,
		"other/user/users.sql":           goodModels,
	})
	models := filepath.Join(dir, "dbs", "main", "models")
	if diags := checkModels(models, true, checkOptions{}); len(diags) != 2 || diags[0].Level != diagnostic.LevelCheck ||
		diags[0].Code != schema.CodeQueryRootFile || diags[1].Code != schema.CodeQueryNoName {
		t.Errorf("models folder: %v", diags)
	}
	// A specs folder (it holds manifest.yaml) is read through every
	// database's models/ in folder name order: main repeats a query name
	// of logs (MOV-001); the DDL diagnostic (PGV-001) is not a Models one.
	diags := checkModels(dir, true, checkOptions{})
	if len(diags) != 3 || diags[2].Code != schema.CodeQueryDuplicate || diags[2].File != filepath.Join(models, "user", "users.sql") {
		t.Errorf("specs folder: %v", diags)
	}
	// Any other folder is a models folder itself.
	if diags := checkModels(filepath.Join(dir, "other"), true, checkOptions{}); len(diags) != 0 {
		t.Errorf("other folder: %v", diags)
	}
	// A specs folder whose databases have no models/ is MOP-001 at dbs/.
	specs := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "dbs/main/users.sql": goodDDL})
	if diags := checkModels(specs, true, checkOptions{}); len(diags) != 1 || diags[0].Code != schema.CodeQueryRead || diags[0].File != filepath.Join(specs, "dbs") {
		t.Errorf("no models/: %v", diags)
	}
	if diags := checkModels(filepath.Join(models, "user", "users.sql"), false, checkOptions{}); len(diags) != 0 {
		t.Errorf("file: %v", diags)
	}
}
