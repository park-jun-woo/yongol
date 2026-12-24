//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkDataMigrations — 테이블의 @data_migration file=이 DB 폴더 기준으로 있는 보통 파일을 가리키지 않으면 진단한다(PGV-011)
package postgres

import (
	"os"
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkDataMigrations reports every table whose @data_migration file is
// not a regular file. A relative path is resolved against dir, the
// database folder; an absolute path is used as it is.
func checkDataMigrations(dir string, tables []schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, t := range tables {
		if t.DataMigration == "" {
			continue
		}
		path := t.DataMigration
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		info, err := os.Stat(path)
		ctx := tangine.NewContext()
		ctx.Set("migration", t.DataMigration)
		ctx.Set("regularFile", err == nil && info.Mode().IsRegular())
		if score, _ := policy.CheckingPGV011(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(t.Pos, schema.CodeDataMigrationMissing, "table "+t.Name+": @data_migration file "+t.DataMigration+" is not a file ("+path+")"))
		}
	}
	return diags
}
