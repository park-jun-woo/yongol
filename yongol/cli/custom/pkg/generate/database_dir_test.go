//ff:func feature=generate type=test control=sequence
//ff:what databaseDir 시험 — DB 없음은 "", 하나면 specs/dbs/<이름>, 둘 이상은 PGV-006을 담은 오류
package generate

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestDatabaseDir(t *testing.T) {
	if dir, err := databaseDir(&yongol.Fullstack{SpecsDir: "specs"}); dir != "" || err != nil {
		t.Fatalf("no database: %q, %v", dir, err)
	}
	if dir, err := databaseDir(&yongol.Fullstack{SpecsDir: "specs", Databases: map[string]*yongol.Database{"main": {}}}); dir != filepath.Join("specs", "dbs", "main") || err != nil {
		t.Fatalf("one database: %q, %v", dir, err)
	}
	_, err := databaseDir(&yongol.Fullstack{SpecsDir: "specs", Databases: map[string]*yongol.Database{"main": {}, "logs": {}}})
	if err == nil || !strings.Contains(err.Error(), schema.CodeSeveralDatabases) {
		t.Fatalf("two databases: %v", err)
	}
}
