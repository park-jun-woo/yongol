//ff:func feature=mopg type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 DDL·모델 쿼리로 파싱하고 Check한다(dbs/<DB>/models/… 는 쿼리, 그 밖은 DDL)
package mopg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path: a
// file under dbs/<DB>/models/ is a model query file of database DB, any
// other dbs/<DB>/ file a DDL file of DB. It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	tables := map[string][]schema.Table{}
	queries := map[string][]schema.Query{}
	for _, f := range splitSource(t, src) {
		db := strings.Split(f[0], "/")[1]
		if strings.Contains(f[0], "/models/") {
			queries[db] = append(queries[db], parseQueries(t, f[0], f[1])...)
			continue
		}
		tables[db] = append(tables[db], parseTables(t, f[0], f[1])...)
	}
	return Check(tables, queries)
}
