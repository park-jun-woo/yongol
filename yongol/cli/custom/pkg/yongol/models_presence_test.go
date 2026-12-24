//ff:func feature=orchestrator type=test control=sequence
//ff:what modelsPresence 시험 — dbs/가 없거나 models/가 없으면 없음, 빈 models/는 선언만, 쿼리가 있으면 채워짐(가장 채워진 DB)
package yongol

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModelsPresence(t *testing.T) {
	dir := writeTree(t, map[string]string{"dbs/a/users.sql": accountDDL, "dbs/README.md": "x"})
	dbs := filepath.Join(dir, "dbs")
	if p := modelsPresence(filepath.Join(dir, "none")); p != SSOTAbsent {
		t.Fatalf("no dbs/: %v", p)
	}
	if p := modelsPresence(dbs); p != SSOTAbsent {
		t.Fatalf("no models/: %v", p)
	}
	os.MkdirAll(filepath.Join(dbs, "a", "models"), 0o755)
	if p := modelsPresence(dbs); p != SSOTDeclared {
		t.Fatalf("empty models/: %v", p)
	}
	os.MkdirAll(filepath.Join(dbs, "b", "models", "account"), 0o755)
	if p := modelsPresence(dbs); p != SSOTPopulated {
		t.Fatalf("models/ with a feature folder: %v", p)
	}
}
