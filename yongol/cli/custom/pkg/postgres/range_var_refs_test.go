//ff:func feature=postgres type=test control=sequence
//ff:what rangeVarRefs — RangeVar 목록을 주어진 순서 그대로 테이블 참조로, 빈 목록은 nil
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRangeVarRefs(t *testing.T) {
	qf, stmts := testQueryFile(t, "SELECT 1 FROM a x, s.b;")
	from := stmts[0].Stmt.GetSelectStmt().FromClause
	got := rangeVarRefs(qf.sourceFile, []*pg.RangeVar{from[1].GetRangeVar(), from[0].GetRangeVar()})
	want := []schema.TableRef{
		{Schema: "s", Name: "b", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 20}},
		{Name: "a", Alias: "x", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 15}},
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("rangeVarRefs = %+v, want %+v", got, want)
	}
	if got := rangeVarRefs(qf.sourceFile, nil); got != nil {
		t.Errorf("rangeVarRefs(nil) = %+v, want nil", got)
	}
}
