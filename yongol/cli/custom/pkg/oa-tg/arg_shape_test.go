//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what argShape — 리터럴 형(정수·실수 가름, 문자열 값), 맥락 참조는 ctxShape
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgShape(t *testing.T) {
	create := testOps(t)[1]
	cases := []struct {
		a    ast.DoArg
		want shape
	}{
		{ast.DoArg{Kind: ast.StringArg, Value: "x"}, shape{Type: "string", Literal: true, Value: "x"}},
		{ast.DoArg{Kind: ast.NumberArg, Value: "3"}, shape{Type: "integer"}},
		{ast.DoArg{Kind: ast.NumberArg, Value: "1e3"}, shape{Type: "number"}},
		{ast.DoArg{Kind: ast.BoolArg, Value: "true"}, shape{Type: "boolean"}},
		{ast.DoArg{Kind: ast.NullArg}, shape{Type: "null"}},
		{ast.DoArg{Kind: ast.ObjectArg}, shape{Type: "object"}},
		{ast.DoArg{Kind: ast.ArrayArg}, shape{Type: "array"}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "request", Sub: "title"}, shape{Type: "string"}},
	}
	for _, c := range cases {
		if got := argShape(create, c.a); got != c.want {
			t.Errorf("%+v: %+v, want %+v", c.a, got, c.want)
		}
	}
}
