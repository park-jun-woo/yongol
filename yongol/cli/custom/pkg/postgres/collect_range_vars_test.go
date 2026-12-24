//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what collectRangeVars — 메시지 트리 전체(FROM·JOIN·하위 질의·WITH)에서 RangeVar를 모으고, RangeVar 자체에서는 더 내려가지 않는다
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestCollectRangeVars(t *testing.T) {
	tree, err := pg.Parse("WITH w AS (SELECT 1 FROM a) SELECT 1 FROM b JOIN c ON true WHERE x IN (SELECT y FROM d)")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var rvs []*pg.RangeVar
	collectRangeVars(tree.Stmts[0].Stmt.ProtoReflect(), &rvs)
	var names []string
	for _, rv := range rvs {
		names = append(names, rv.Relname)
	}
	slices.Sort(names) // protobuf Range order is unspecified
	if want := []string{"a", "b", "c", "d"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}

	// A RangeVar is collected as a whole, appended after what is there.
	rv := &pg.RangeVar{Relname: "t", Alias: &pg.Alias{Aliasname: "x"}}
	got := []*pg.RangeVar{rvs[0]}
	collectRangeVars(rv.ProtoReflect(), &got)
	if len(got) != 2 || got[0] != rvs[0] || got[1] != rv {
		t.Errorf("RangeVar itself: got %v", got)
	}

	// No node, nothing collected.
	var none []*pg.RangeVar
	collectRangeVars((&pg.Node{}).ProtoReflect(), &none)
	if none != nil {
		t.Errorf("empty node: got %v", none)
	}
}
