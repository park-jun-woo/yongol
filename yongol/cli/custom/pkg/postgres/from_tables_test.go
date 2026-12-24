//ff:func feature=postgres type=test control=sequence
//ff:what fromTables — FROM 목록의 테이블을 원문 순으로(JOIN 양쪽 포함, 하위 질의·함수 제외), 빈 목록은 nil
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFromTables(t *testing.T) {
	sql := "SELECT 1 FROM a, b JOIN c ON true, (SELECT 1 FROM z) s, generate_series(1, 2) g, d;"
	qf, stmts := testQueryFile(t, sql)
	got := fromTables(qf.sourceFile, stmts[0].Stmt.GetSelectStmt().FromClause)
	want := []schema.TableRef{
		{Name: "a", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 15}},
		{Name: "b", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 18}},
		{Name: "c", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 25}},
		{Name: "d", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 82}},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("fromTables = %+v, want %+v", got, want)
	}
	if got := fromTables(qf.sourceFile, nil); got != nil {
		t.Errorf("fromTables(nil) = %+v, want nil", got)
	}
}
