//ff:func feature=tgmo type=test control=sequence
//ff:what sqlScan.scanTargets — SET col = 매개변수를 대상 테이블(스키마 포함) 열에 묶고, 상수·식·필드·첨자 대입은 안 묶음
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestSqlScanScanTargets(t *testing.T) {
	tree, err := pg.Parse("UPDATE s.t SET a = $1, b = 2, c.f = $2, d[1] = $3, e = $4 + 1, g = $5")
	if err != nil {
		t.Fatal(err)
	}
	up := tree.GetStmts()[0].GetStmt().GetUpdateStmt()
	s := &sqlScan{}
	s.scanTargets(up.GetRelation(), up.GetTargetList())
	want := []paramUse{{Number: 1, Schema: "s", Table: "t", Column: "a"}, {Number: 5, Schema: "s", Table: "t", Column: "g"}}
	if !slices.Equal(s.Uses, want) {
		t.Fatalf("uses: %+v", s.Uses)
	}
	s = &sqlScan{}
	s.scanTargets(up.GetRelation(), nil)
	if s.Uses != nil {
		t.Fatalf("empty list: %+v", s.Uses)
	}
}
