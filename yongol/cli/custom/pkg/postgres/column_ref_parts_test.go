//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what columnRefParts — col·*·t.*·t.col·s.t.col의 테이블·열·* 여부를 적고, 열 참조가 아니면 그대로 둔다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestColumnRefParts(t *testing.T) {
	tree, err := pg.Parse("SELECT a, *, t.*, t.b, s.t.c, f(x), 1 FROM t")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	list := tree.Stmts[0].Stmt.GetSelectStmt().TargetList
	want := []schema.ResultColumn{
		{Column: "a"},
		{Star: true},
		{Star: true, Table: "t"},
		{Table: "t", Column: "b"},
		{Table: "t", Column: "c"},
		{Alias: "keep"},
		{Alias: "keep"},
	}
	for i, w := range want {
		col := schema.ResultColumn{Alias: "keep"}
		columnRefParts(list[i].GetResTarget().Val.GetColumnRef(), &col)
		w.Alias = "keep"
		if col != w {
			t.Errorf("item %d: got %+v, want %+v", i, col, w)
		}
	}
}
