//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what constTexts — 상수만 든 목록은 값들을 순서대로, 빈 목록이나 상수 아닌 것·불리언이 섞인 목록은 실패로
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestConstTexts(t *testing.T) {
	boolConst := &pg.Node{Node: &pg.Node_AConst{AConst: &pg.A_Const{Val: &pg.A_Const_Boolval{Boolval: &pg.Boolean{Boolval: true}}}}}
	cases := []struct {
		name   string
		items  []*pg.Node
		want   []string
		wantOK bool
	}{
		{"constants", []*pg.Node{pg.MakeAConstStrNode("x", 0), pg.MakeAConstIntNode(3, 0)}, []string{"x", "3"}, true},
		{"empty", nil, nil, false},
		{"column reference", []*pg.Node{pg.MakeAConstStrNode("x", 0), pg.MakeColumnRefNode([]*pg.Node{pg.MakeStrNode("b")}, 0)}, nil, false},
		{"boolean constant", []*pg.Node{boolConst}, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := constTexts(tc.items)
			if ok != tc.wantOK || !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
				t.Errorf("constTexts = %#v, %v", got, ok)
			}
		})
	}
}
