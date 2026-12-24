//ff:func feature=tangdown type=test control=sequence
//ff:what argCtxRoots — 맨 위·객체·배열 안의 맥락 읽기 루트를 모두 모으고 글자값은 건너뛴다
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgCtxRoots(t *testing.T) {
	args := []ast.DoArg{
		{Name: "id", Kind: ast.CtxArg, Value: "posts", Sub: "id"},
		{Name: "n", Kind: ast.NumberArg, Value: "1"},
		{Name: "payload", Kind: ast.ObjectArg, Items: []ast.DoArg{
			{Name: "a", Kind: ast.CtxArg, Value: "users"},
			{Name: "b", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "orgs", Sub: "id"}, {Kind: ast.StringArg, Value: "x"}}},
		}},
	}
	if got := argCtxRoots(args); !slices.Equal(got, []string{"posts", "users", "orgs"}) {
		t.Errorf("roots = %v", got)
	}
	if got := argCtxRoots(nil); got != nil {
		t.Errorf("empty = %v", got)
	}
}
