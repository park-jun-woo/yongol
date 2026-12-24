//ff:func feature=generate type=rule control=iteration dimension=1
//ff:what Check — 생성기가 아직 못 만들거나 잘못 만들 specs를 진단한다(yongl gen 전용): dbs/ 아래 DB가 둘 이상이면 PGV-006, DB 폴더마다 sqlc.yaml 검사(쿼리가 있는데 없으면 PGV-013, 있으면 PGV-012·PGL-002·PGL-003)
package generate

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Check reports what Generate cannot generate yet or would generate
// wrong, as diagnostics that `yongl gen` prints with the yongl check ones
// (and so refuses): two or more databases under specs/dbs (PGV-006,
// check), and per database folder in name order the user's sqlc.yaml
// (checkSQLCMissing: PGV-013 check when the database has queries but no
// sqlc.yaml; checkSQLCConfig: PGV-012 check, PGL-002 and PGL-003 lint). yongl check
// reads and checks several databases and does not run this.
func Check(fs *yongol.Fullstack) []diagnostic.Diagnostic {
	var names []string
	for name := range fs.Databases {
		names = append(names, name)
	}
	slices.Sort(names)
	var diags []diagnostic.Diagnostic
	if multipleDatabases(fs) {
		diags = append(diags, diagnostic.Diagnostic{
			Pos:     diagnostic.Pos{File: filepath.Join(fs.SpecsDir, dbsDir)},
			Phase:   diagnostic.PhaseValidate,
			Level:   diagnostic.LevelCheck,
			Code:    schema.CodeSeveralDatabases,
			Message: fmt.Sprintf("%d databases (%s); yongl gen generates one database for now", len(names), strings.Join(names, ", ")),
		})
	}
	for _, name := range names {
		dir := filepath.Join(fs.SpecsDir, dbsDir, name)
		queries := 0
		if db := fs.Databases[name]; db != nil {
			queries = len(db.Queries)
		}
		diags = append(diags, checkSQLCMissing(dir, queries)...)
		diags = append(diags, checkSQLCConfig(dir)...)
	}
	return diags
}
