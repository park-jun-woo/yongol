//ff:func feature=mopg type=test control=sequence
//ff:what MOPGV-002 — 주 문장과 WITH 멤버 문장을 모두 본다
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestMopgv002UnknownResultColumn(t *testing.T) {
	ins := schema.QueryStmt{Kind: schema.StmtInsert, Target: &schema.TableRef{Name: "users"}, Columns: []schema.ResultColumn{{Column: "mail"}}}
	q := schema.Query{Name: "Q", Stmt: schema.QueryStmt{Kind: schema.StmtSelect}, With: []schema.CTE{{Name: "n", Stmt: ins}}}
	db := database{Tables: []schema.Table{{Name: "users", Columns: []schema.Column{{Name: "id"}}}}, Queries: []schema.Query{q}}
	got := mopgv002UnknownResultColumn(&input{DBs: []database{db}})
	if len(got) != 1 || got[0].Message != "query Q returns column mail of table public.users, which has no such column" {
		t.Fatalf("fire: %+v", got)
	}
	db.Queries[0].With = nil
	if got := mopgv002UnknownResultColumn(&input{DBs: []database{db}}); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
