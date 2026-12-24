//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what paramNumber — $k 그 자체면 k, 열·상수·형 변환한 매개변수·nil이면 0
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestParamNumber(t *testing.T) {
	tree, err := pg.Parse("SELECT $3, a, 1, $2::int")
	if err != nil {
		t.Fatal(err)
	}
	targets := tree.GetStmts()[0].GetStmt().GetSelectStmt().GetTargetList()
	var got []int
	for _, n := range targets {
		got = append(got, paramNumber(n.GetResTarget().GetVal()))
	}
	if len(got) != 4 || got[0] != 3 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("numbers: %v", got)
	}
	if paramNumber(nil) != 0 {
		t.Error("nil: not 0")
	}
}
