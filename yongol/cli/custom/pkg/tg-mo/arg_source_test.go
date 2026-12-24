//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what argSource — 맥락 참조는 맥락["k"]·맥락["k"]["s"], 문자열은 따옴표, null·객체·배열은 이름, 숫자·불은 쓴 그대로
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgSource(t *testing.T) {
	for _, tc := range []struct {
		arg  ast.DoArg
		want string
	}{
		{ast.DoArg{Kind: ast.CtxArg, Value: "request"}, `맥락["request"]`},
		{ast.DoArg{Kind: ast.CtxArg, Value: "request", Sub: "id"}, `맥락["request"]["id"]`},
		{ast.DoArg{Kind: ast.StringArg, Value: `a"b`}, `"a\"b"`},
		{ast.DoArg{Kind: ast.NullArg}, "null"},
		{ast.DoArg{Kind: ast.ObjectArg}, "an object literal"},
		{ast.DoArg{Kind: ast.ArrayArg}, "an array literal"},
		{ast.DoArg{Kind: ast.NumberArg, Value: "-1.5e3"}, "-1.5e3"},
		{ast.DoArg{Kind: ast.BoolArg, Value: "false"}, "false"},
	} {
		if got := argSource(tc.arg); got != tc.want {
			t.Errorf("%+v: got %s, want %s", tc.arg, got, tc.want)
		}
	}
}
