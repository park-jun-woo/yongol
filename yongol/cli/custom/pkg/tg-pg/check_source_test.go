//ff:func feature=tgpg type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 TANGDOWN 문서·DDL로 파싱하고 Check한다(services/… 는 TANGDOWN, dbs/<DB>/… 는 DDL)
package tgpg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path: a
// file under services/ is a TANGDOWN profile document, a dbs/<DB>/ file a
// DDL file of database DB. It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	set := &tangdown.Set{}
	tables := map[string][]schema.Table{}
	for _, f := range splitSource(t, src) {
		if strings.HasPrefix(f[0], "services/") {
			set.Docs = append(set.Docs, parseDoc(t, f[0], f[1]))
			continue
		}
		db := strings.Split(f[0], "/")[1]
		tables[db] = append(tables[db], parseTables(t, f[0], f[1])...)
	}
	return Check(set, tables)
}
