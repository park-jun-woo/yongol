//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what enumCheck — `열 IN (상수, …)`만 열과 값 목록으로 알아보고, 다른 식(NOT IN, 한정 이름, 식 왼편, 상수 아닌 값 등)은 거른다
package postgres

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
)

func TestEnumCheck(t *testing.T) {
	star := pg.MakeAExprNode(pg.A_Expr_Kind_AEXPR_IN, []*pg.Node{pg.MakeStrNode("=")},
		pg.MakeColumnRefNode([]*pg.Node{pg.MakeAStarNode()}, 0), pg.MakeListNode([]*pg.Node{pg.MakeAConstIntNode(1, 0)}), 0)
	cases := []struct {
		name, expr string
		node       *pg.Node // used instead of parsing expr when set
		wantCol    string
		wantValues []string
	}{
		{"strings and numbers", "status IN ('draft', 7, 1.5, -2)", nil, "status", []string{"draft", "7", "1.5", "-2"}},
		{"not an A_Expr", "a IS NOT NULL", nil, "", nil},
		{"nil expression", "", &pg.Node{}, "", nil},
		{"comparison", "a = 1", nil, "", nil},
		{"NOT IN", "a NOT IN (1, 2)", nil, "", nil},
		{"qualified column", "t.a IN (1)", nil, "", nil},
		{"expression on the left", "lower(a) IN ('x')", nil, "", nil},
		{"star field", "", star, "", nil},
		{"non-constant value", "a IN (1, b)", nil, "", nil},
		{"boolean value", "a IN (true)", nil, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := tc.node
			if node == nil {
				node = testWhereExpr(t, tc.expr)
			}
			col, values := enumCheck(node)
			if col != tc.wantCol || !slices.Equal(values, tc.wantValues) || (tc.wantValues == nil) != (values == nil) {
				t.Errorf("enumCheck(%s) = %q, %#v", tc.name, col, values)
			}
		})
	}
}
