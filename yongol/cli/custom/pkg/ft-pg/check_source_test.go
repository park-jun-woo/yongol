//ff:func feature=ftpg type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 features 카탈로그·DDL로 파싱하고 Check한다(features.yaml은 카탈로그, dbs/<DB>/… 는 DDL)
package ftpg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path:
// features.yaml is the features catalog of one app, a dbs/<DB>/ file a
// DDL file of database DB. It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	var f *features.Document
	tables := map[string][]schema.Table{}
	for _, file := range splitSource(t, src) {
		if file[0] == "features.yaml" {
			f = parseFeatures(t, file[1])
			continue
		}
		db := strings.Split(file[0], "/")[1]
		tables[db] = append(tables[db], parseTables(t, file[0], file[1])...)
	}
	return Check(f, tables)
}
