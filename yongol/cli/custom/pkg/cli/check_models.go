//ff:func feature=cli type=command control=sequence
//ff:what checkModels — specs 폴더(manifest.yaml이 있으면 모든 DB의 dbs/<이름>/models/, DB 사이 쿼리 이름 유일), models 폴더(dbs/<이름>/models: <featureId>/*.sql), 또는 .sql 하나를 sqlc 쿼리로 파싱한다
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/postgres"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkModels parses sqlc query files. manifest.yaml is the one reserved
// name, as for features: a directory holding it is a specs directory and
// the models/ folder of every database folder dbs/<name>/ is parsed, as
// yongl check does (specsDatabases: query names unique across databases;
// none is MOP-001); any other directory is one models folder itself
// (postgres.ParseQueryDir checks the <featureId>/*.sql layout). A file is
// one query file (postgres.ParseQueryFile, no layout).
func checkModels(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if isDir && isFile(path, manifestFile) {
		return specsDatabases(path, "MO", yongol.KindModels, schema.CodeQueryRead, "no database folder dbs/<name>/ has a models/ folder")
	}
	if isDir {
		_, diags := postgres.ParseQueryDir(path)
		return diags
	}
	return readSQL(path, schema.CodeQueryRead, func(p string, src []byte) []diagnostic.Diagnostic {
		_, diags := postgres.ParseQueryFile(p, src)
		return diags
	})
}
