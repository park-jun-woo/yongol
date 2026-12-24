//ff:func feature=tgmo type=test control=sequence
//ff:what sqlScan.bindRow — 값 줄의 매개변수를 같은 자리 열(스키마·테이블 포함)에 묶고, 열 수와 값 수가 다르면 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanBindRow(t *testing.T) {
	tree, err := pg.Parse("INSERT INTO s.t (a, b, c) VALUES (1, $2, $1)")
	if err != nil {
		t.Fatal(err)
	}
	ins := tree.GetStmts()[0].GetStmt().GetInsertStmt()
	row := ins.GetSelectStmt().GetSelectStmt().GetValuesLists()[0].GetList().GetItems()
	s := &sqlScan{}
	s.bindRow(ins.GetRelation(), []string{"a", "b", "c"}, row)
	want := []paramUse{{Number: 2, Schema: "s", Table: "t", Column: "b"}, {Number: 1, Schema: "s", Table: "t", Column: "c"}}
	if !slices.Equal(s.Uses, want) {
		t.Fatalf("uses: %+v", s.Uses)
	}
	s = &sqlScan{}
	s.bindRow(ins.GetRelation(), []string{"a", "b"}, row)
	s.bindRow(ins.GetRelation(), nil, row)
	if s.Uses != nil {
		t.Fatalf("length differs: %+v", s.Uses)
	}
}
