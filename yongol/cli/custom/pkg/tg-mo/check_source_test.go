//ff:func feature=tgmo type=test-helper control=iteration dimension=1
//ff:what checkSource — codes.yaml 예시를 파일로 나눠 TANGDOWN 문서·모델 쿼리·DDL·OpenAPI로 파싱하고 Check한다(services/… 는 TANGDOWN, dbs/<DB>/models/… 는 쿼리, 다른 dbs/<DB>/*.sql 은 DDL, api/… 는 OpenAPI)
package tgmo

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSource parses the files of an example (splitSource) by path: a
// file under services/ is a TANGDOWN profile document, a dbs/<DB>/models/
// file a model query file of database DB, another dbs/<DB>/ file a DDL
// file of DB and a file under api/ the OpenAPI document of one app.
// It runs Check on the result, with no manifest claims.
func checkSource(t *testing.T, src string) []diagnostic.Diagnostic {
	t.Helper()
	set := &tangdown.Set{}
	queries := map[string][]schema.Query{}
	tables := map[string][]schema.Table{}
	apis := map[string]*openapi.Document{}
	for _, f := range splitSource(t, src) {
		parts := strings.Split(f[0], "/")
		switch {
		case parts[0] == "services":
			set.Docs = append(set.Docs, parseDoc(t, f[0], f[1]))
		case parts[0] == "api":
			apis["shop"] = parseAPI(t, f[0], f[1])
		case len(parts) > 2 && parts[2] == "models":
			queries[parts[1]] = append(queries[parts[1]], parseQueries(t, f[0], f[1])...)
		default:
			tables[parts[1]] = append(tables[parts[1]], parseTables(t, f[0], f[1])...)
		}
	}
	return Check(set, queries, tables, apis, nil)
}
