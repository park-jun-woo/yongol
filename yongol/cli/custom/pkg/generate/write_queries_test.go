//ff:func feature=generate type=test control=sequence
//ff:what writeQueries 시험 — 본문이나 WITH 멤버가 SELECT가 아니면 쓰기
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestWriteQueries(t *testing.T) {
	sel := schema.QueryStmt{Kind: schema.StmtSelect}
	dbs := map[string]*yongol.Database{
		"default": {Queries: []schema.Query{
			{Name: "Find", Stmt: sel},
			{Name: "Create", Stmt: schema.QueryStmt{Kind: schema.StmtInsert}},
			{Name: "Moved", Stmt: sel, With: []schema.CTE{{Stmt: sel}, {Stmt: schema.QueryStmt{Kind: schema.StmtDelete}}}},
			{Name: "Read", Stmt: sel, With: []schema.CTE{{Stmt: sel}}},
		}},
		"logs": {Queries: []schema.Query{{Name: "Touch", Stmt: schema.QueryStmt{Kind: schema.StmtUpdate}}}},
	}
	want := map[string]bool{"Create": true, "Moved": true, "Touch": true}
	if got := writeQueries(dbs); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
