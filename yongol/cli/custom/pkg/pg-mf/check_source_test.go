//ff:func feature=pgmf type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 manifest·DDL로 파싱하고 Check한다(manifest.yaml은 manifest, dbs/<DB>/… 는 DDL)
package pgmf

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path:
// manifest.yaml is the manifest, a dbs/<DB>/ file a DDL file of database
// DB, and dbs/<DB>/sqlc.yaml says that DB has one. It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	var doc *manifest.Document
	var sqlc []string
	tables := map[string][]schema.Table{}
	for _, f := range splitSource(t, src) {
		if f[0] == "manifest.yaml" {
			doc = parseManifest(t, f[1])
			continue
		}
		db := strings.Split(f[0], "/")[1]
		if strings.HasSuffix(f[0], "/sqlc.yaml") {
			sqlc = append(sqlc, db)
			continue
		}
		tables[db] = append(tables[db], parseTables(t, f[0], f[1])...)
	}
	return Check(doc, tables, sqlc)
}
