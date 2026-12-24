//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what columnRefName — col·t.col만 열 참조로 보고 t.*·*·schema.t.col·식·nil은 아님
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestColumnRefName(t *testing.T) {
	tree, err := pg.Parse("SELECT a, t.b, t.*, *, s.t.c, a + 1, $1 FROM t")
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		qual, col string
		ok        bool
	}{{"", "a", true}, {"t", "b", true}, {}, {}, {}, {}, {}}
	targets := tree.GetStmts()[0].GetStmt().GetSelectStmt().GetTargetList()
	if len(targets) != len(want) {
		t.Fatalf("targets: %d", len(targets))
	}
	for i, n := range targets {
		qual, col, ok := columnRefName(n.GetResTarget().GetVal())
		if qual != want[i].qual || col != want[i].col || ok != want[i].ok {
			t.Errorf("target %d: %q %q %v", i, qual, col, ok)
		}
	}
	if _, _, ok := columnRefName(nil); ok {
		t.Error("nil: ok")
	}
}
