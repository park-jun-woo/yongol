//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what argText — 문자열은 따옴표, 객체·배열은 종류, null, 나머지는 적은 그대로
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgText(t *testing.T) {
	for _, c := range []struct {
		a    ast.DoArg
		want string
	}{
		{ast.DoArg{Kind: ast.StringArg, Value: "404"}, `"404"`},
		{ast.DoArg{Kind: ast.ObjectArg}, "(object)"},
		{ast.DoArg{Kind: ast.ArrayArg}, "(array)"},
		{ast.DoArg{Kind: ast.NullArg}, "null"},
		{ast.DoArg{Kind: ast.NumberArg, Value: "4.5"}, "4.5"},
		{ast.DoArg{Kind: ast.BoolArg, Value: "true"}, "true"},
	} {
		if got := argText(c.a); got != c.want {
			t.Errorf("argText(%+v) = %q, want %q", c.a, got, c.want)
		}
	}
}
