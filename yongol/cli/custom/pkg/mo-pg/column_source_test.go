//ff:func feature=mopg type=test control=iteration dimension=1
//ff:what columnSource — t.col은 한정자로, INSERT RETURNING col은 대상, 식·*·SELECT의 한정 없는 열은 모름
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestColumnSource(t *testing.T) {
	sel := schema.QueryStmt{Kind: schema.StmtSelect, From: []schema.TableRef{{Name: "users", Alias: "u"}}}
	if r, ok := columnSource(sel, schema.ResultColumn{Table: "u", Column: "id"}); !ok || r.Name != "users" {
		t.Errorf("qualified: %+v %v", r, ok)
	}
	for _, c := range []schema.ResultColumn{{Column: "id"}, {Expr: "count(*)"}, {Star: true, Table: "u"}} {
		if _, ok := columnSource(sel, c); ok {
			t.Errorf("unknown: %+v", c)
		}
	}
	ins := schema.QueryStmt{Kind: schema.StmtInsert, Target: &schema.TableRef{Name: "posts"}}
	if r, ok := columnSource(ins, schema.ResultColumn{Column: "id"}); !ok || r.Name != "posts" {
		t.Errorf("insert: %+v %v", r, ok)
	}
	upd := schema.QueryStmt{Kind: schema.StmtUpdate, Target: &schema.TableRef{Name: "posts"}}
	if _, ok := columnSource(upd, schema.ResultColumn{Column: "id"}); ok {
		t.Error("update unqualified")
	}
}
