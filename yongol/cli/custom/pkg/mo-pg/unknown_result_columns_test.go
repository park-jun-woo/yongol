//ff:func feature=mopg type=test control=sequence
//ff:what unknownResultColumns — 출처 DDL 테이블에 없는 평범한 열만, 결과 열 위치로. WITH 멤버·DDL에 없는 테이블·모르는 출처는 아님
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUnknownResultColumns(t *testing.T) {
	at := diagnostic.Pos{File: "q.sql", Line: 2, Col: 14}
	db := database{Tables: []schema.Table{{Name: "users", Columns: []schema.Column{{Name: "id"}}}}}
	q := schema.Query{Name: "Q", With: []schema.CTE{{Name: "r"}}}
	st := schema.QueryStmt{Kind: schema.StmtSelect, From: []schema.TableRef{{Name: "users", Alias: "u"}, {Name: "r"}, {Name: "gone"}}}
	st.Columns = []schema.ResultColumn{{Table: "u", Column: "id"}, {Table: "u", Column: "mail", Pos: at}, {Table: "r", Column: "x"}, {Table: "gone", Column: "x"}, {Column: "y"}, {Table: "d", Column: "z"}}
	got := unknownResultColumns(db, q, st)
	if len(got) != 1 || got[0].Pos != at || got[0].Message != "query Q returns column mail of table public.users, which has no such column" {
		t.Fatalf("fire: %+v", got)
	}
	st.Columns = st.Columns[:1]
	if got := unknownResultColumns(db, q, st); got != nil {
		t.Fatalf("no fire: %+v", got)
	}
}
