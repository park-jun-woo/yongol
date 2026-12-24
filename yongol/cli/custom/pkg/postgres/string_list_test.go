//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what stringList — String 노드 값을 차례로 모으고, 다른 종류 노드는 "", 빈 입력은 nil 아닌 빈 목록
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestStringList(t *testing.T) {
	cases := []struct {
		name  string
		nodes []*pg.Node
		want  []string
	}{
		{"empty", nil, []string{}},
		{"strings", []*pg.Node{pg.MakeStrNode("pg_catalog"), pg.MakeStrNode("int4")}, []string{"pg_catalog", "int4"}},
		{"non-string", []*pg.Node{pg.MakeStrNode("a"), pg.MakeAConstIntNode(1, 0)}, []string{"a", ""}},
	}
	for _, c := range cases {
		got := stringList(c.nodes)
		if got == nil || !slices.Equal(got, c.want) {
			t.Errorf("%s: stringList = %#v, want %#v", c.name, got, c.want)
		}
	}
}
