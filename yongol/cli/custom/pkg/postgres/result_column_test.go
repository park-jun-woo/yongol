//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what resultColumn — 식 원문(별칭·AS 제외)·별칭·열 참조 부분·위치, * 자리의 sqlc.embed는 embed로 표시하고 가져간 것으로 적는다
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestResultColumn(t *testing.T) {
	sql := "SELECT a, t.b AS x, lower(c) /* k */ y, *, sqlc.embed(u), d FROM t, u;"
	qf, stmts := testQueryFile(t, sql)
	// The sqlc.embed call is registered (at offset 43) and not yet taken;
	// pretend the plain column d (offset 58) were at an embed offset too.
	qf.embeds[58] = false
	list := stmts[0].Stmt.GetSelectStmt().TargetList
	p := func(col int) diagnostic.Pos { return diagnostic.Pos{File: "t.sql", Line: 1, Col: col} }
	want := []schema.ResultColumn{
		{Expr: "a", Column: "a", Pos: p(8)},
		{Expr: "t.b", Alias: "x", Table: "t", Column: "b", Pos: p(11)},
		{Expr: "lower(c)", Alias: "y", Pos: p(21)},
		{Expr: "*", Star: true, Pos: p(41)},
		{Expr: "sqlc.embed(u)", Star: true, Embed: true, Table: "u", Pos: p(44)},
		{Expr: "d", Column: "d", Pos: p(59)},
	}
	for i, w := range want {
		if got := resultColumn(qf, list[i].GetResTarget()); got != w {
			t.Errorf("item %d: got %+v, want %+v", i, got, w)
		}
	}
	if !qf.embeds[43] || qf.embeds[58] {
		t.Errorf("embeds = %v, want 43 taken and 58 not", qf.embeds)
	}

	// An alias whose expression would start before the first token: the
	// expression text is empty.
	bare := &queryFile{sourceFile: testFile(t, "z"), embeds: map[int]bool{}}
	if got := resultColumn(bare, &pg.ResTarget{Name: "z"}); got != (schema.ResultColumn{Alias: "z", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 1}}) {
		t.Errorf("bare alias: got %+v", got)
	}
}
