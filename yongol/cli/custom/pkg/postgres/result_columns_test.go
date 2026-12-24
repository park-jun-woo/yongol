//ff:func feature=postgres type=test control=sequence
//ff:what resultColumns — 목록의 ResTarget마다 결과 열을 원문 순으로, ResTarget이 아닌 항목은 건너뛰고 빈 목록은 nil
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestResultColumns(t *testing.T) {
	qf, stmts := testQueryFile(t, "SELECT a, b AS c FROM t;")
	list := stmts[0].Stmt.GetSelectStmt().TargetList
	items := []*pg.Node{list[0], pg.MakeStrNode("not a target"), list[1]}
	got := resultColumns(qf, items)
	if len(got) != 2 || got[0].Expr != "a" || got[0].Column != "a" || got[1].Expr != "b" || got[1].Alias != "c" || got[1].Column != "b" {
		t.Errorf("resultColumns = %+v", got)
	}
	if got := resultColumns(qf, nil); got != nil {
		t.Errorf("resultColumns(nil) = %+v, want nil", got)
	}
}
