//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what collectList — 메시지 목록의 원소마다 내려가 RangeVar를 순서대로 모으고, 빈 목록은 아무것도 모으지 않는다
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestCollectList(t *testing.T) {
	tree, err := pg.Parse("SELECT 1 FROM a, b JOIN c ON true, (SELECT 1) s;\nSELECT 2")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	m := tree.Stmts[0].Stmt.GetSelectStmt().ProtoReflect()
	fd := m.Descriptor().Fields().ByName("from_clause")
	var rvs []*pg.RangeVar
	collectList(m.Get(fd).List(), &rvs)
	var names []string
	for _, rv := range rvs {
		names = append(names, rv.Relname)
	}
	slices.Sort(names[1:]) // order inside the JOIN follows protobuf Range
	if want := []string{"a", "b", "c"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}

	empty := tree.Stmts[1].Stmt.GetSelectStmt().ProtoReflect()
	var none []*pg.RangeVar
	collectList(empty.Get(fd).List(), &none)
	if none != nil {
		t.Errorf("empty list: got %v", none)
	}
}
