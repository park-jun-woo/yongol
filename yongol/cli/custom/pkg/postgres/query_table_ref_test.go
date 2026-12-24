//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what queryTableRef — 쓴 그대로의 schema·이름·별칭·위치(기본 schema 없음), 데이터베이스 한정 이름은 진단
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestQueryTableRef(t *testing.T) {
	sql := "SELECT * FROM t;\n" +
		"SELECT * FROM s.t AS x;\n" +
		"SELECT * FROM db.s.t y;\n"
	qf, stmts := testQueryFile(t, sql)
	want := []schema.TableRef{
		{Name: "t", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 15}},
		{Schema: "s", Name: "t", Alias: "x", Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 15}},
		{Schema: "s", Name: "t", Alias: "y", Pos: diagnostic.Pos{File: "t.sql", Line: 3, Col: 15}},
	}
	for i, w := range want {
		rv := stmts[i].Stmt.GetSelectStmt().FromClause[0].GetRangeVar()
		if got := queryTableRef(qf.sourceFile, rv); *got != w {
			t.Errorf("stmt %d: got %+v, want %+v", i, *got, w)
		}
	}
	wantDiags := []string{"3:15 MOP-009 database-qualified name db.s.t is not supported"}
	if got := diagLines(qf.diags); !slices.Equal(got, wantDiags) {
		t.Errorf("diags = %q, want %q", got, wantDiags)
	}
}
