//ff:func feature=oapg type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 OpenAPI 문서·DDL로 파싱하고 Check한다(api/openapi.yaml은 app "shop"의 OpenAPI, dbs/<DB>/… 는 DDL)
package oapg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path:
// api/openapi.yaml is the OpenAPI document of app "shop", a dbs/<DB>/
// file a DDL file of database DB. It runs Check on the result.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	apis := map[string]*openapi.Document{}
	tables := map[string][]schema.Table{}
	for _, f := range splitSource(t, src) {
		if f[0] == "api/openapi.yaml" {
			apis["shop"] = parseAPI(t, f[1])
			continue
		}
		db := strings.Split(f[0], "/")[1]
		tables[db] = append(tables[db], parseTables(t, f[0], f[1])...)
	}
	return Check(apis, tables)
}
