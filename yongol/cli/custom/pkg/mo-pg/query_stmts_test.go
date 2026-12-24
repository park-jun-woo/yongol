//ff:func feature=mopg type=test control=sequence
//ff:what queryStmts — 주 문장 다음 WITH 멤버 문장 순
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestQueryStmts(t *testing.T) {
	q := schema.Query{Stmt: schema.QueryStmt{Kind: schema.StmtSelect}, With: []schema.CTE{{Name: "a", Stmt: schema.QueryStmt{Kind: schema.StmtInsert}}}}
	got := queryStmts(q)
	if len(got) != 2 || got[0].Kind != schema.StmtSelect || got[1].Kind != schema.StmtInsert {
		t.Fatalf("stmts: %+v", got)
	}
}
