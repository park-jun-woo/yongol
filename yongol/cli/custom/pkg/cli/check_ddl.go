//ff:func feature=cli type=command control=sequence
//ff:what checkDDL — specs 폴더(manifest.yaml이 있으면 dbs/ 아래 모든 DB 폴더), DB 폴더(dbs/<이름>: 바로 아래 *.sql), 또는 .sql 하나를 PostgreSQL로 파싱한다(파싱·검증 진단)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkDDL parses DDL. A directory holding manifest.yaml is a specs
// directory: every database folder dbs/<name>/ is parsed as yongl check
// does (specsDatabases; no dbs/ is PGP-001). Any other directory is the
// DDL of one database (postgres.ParseDir: the *.sql directly inside), a
// file one DDL file (postgres.ParseFile). The parser itself reports the
// validation codes (PGV).
func checkDDL(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if isDir && isFile(path, manifestFile) {
		return specsDatabases(path, "PG", yongol.KindDDL, schema.CodeRead, "no dbs/ folder; a database is a folder dbs/<name>/ with its DDL *.sql directly inside")
	}
	if isDir {
		_, diags := postgres.ParseDir(path)
		return diags
	}
	return readSQL(path, schema.CodeRead, func(p string, src []byte) []diagnostic.Diagnostic {
		_, diags := postgres.ParseFile(p, src)
		return diags
	})
}
