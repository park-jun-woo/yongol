//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what ctxShape — request·query 입력은 스키마 꼴, client ip·user-agent는 문자열, 루트 통째·다른 루트·없는 입력은 모름
package oatg

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCtxShape(t *testing.T) {
	replace := testOps(t)[3]
	cases := []struct {
		a    ast.DoArg
		want shape
	}{
		{ast.DoArg{Kind: ast.CtxArg, Value: "request", Sub: "id"}, shape{Type: "integer"}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "query", Sub: "x-request-id"}, shape{Type: "string"}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "query", Sub: "id"}, shape{}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "request"}, shape{}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "client", Sub: "user-agent"}, shape{Type: "string"}},
		{ast.DoArg{Kind: ast.CtxArg, Value: "current-claim", Sub: "user-id"}, shape{}},
	}
	for _, c := range cases {
		if got := ctxShape(replace, c.a); got != c.want {
			t.Errorf("%+v: %+v, want %+v", c.a, got, c.want)
		}
	}
}
