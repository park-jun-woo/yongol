//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertCheck — CHECK 제약의 이름·괄호 안 식 원문·위치를 옮기고, IN 목록이면 열과 값까지 채운다
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertCheck(t *testing.T) {
	cases := []struct {
		name, sql string
		want      schema.Check
	}{
		{"enum form", "CREATE TABLE t (s text,\n  CONSTRAINT ck CHECK (s IN ('a', 'b')))",
			schema.Check{Name: "ck", Expr: "s IN ('a', 'b')", Column: "s", Values: []string{"a", "b"}, Pos: diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}}},
		{"other expression", "CREATE TABLE t (n int, CHECK ((n > 0) AND /* c */ n < 10))",
			schema.Check{Expr: "(n > 0) AND /* c */ n < 10", Pos: diagnostic.Pos{File: "t.sql", Line: 1, Col: 24}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, raw := testStmt(t, tc.sql)
			elts := raw.Stmt.GetCreateStmt().TableElts
			got := convertCheck(f, elts[len(elts)-1].GetConstraint())
			if got.Name != tc.want.Name || got.Expr != tc.want.Expr || got.Column != tc.want.Column || !slices.Equal(got.Values, tc.want.Values) || got.Pos != tc.want.Pos {
				t.Errorf("check = %+v, want %+v", got, tc.want)
			}
		})
	}
}
