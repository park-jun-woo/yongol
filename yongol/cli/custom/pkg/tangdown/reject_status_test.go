//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what rejectStatus — code 인자가 숫자면 그 값, 인자 없음·다른 이름·문자열·맥락 값이면 ""
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestRejectStatus(t *testing.T) {
	cases := []struct {
		args []ast.DoArg
		want string
	}{
		{nil, ""},
		{[]ast.DoArg{{Name: "message", Kind: ast.NumberArg, Value: "1"}}, ""},
		{[]ast.DoArg{{Name: "code", Kind: ast.StringArg, Value: "403"}}, ""},
		{[]ast.DoArg{{Name: "code", Kind: ast.CtxArg, Value: "request"}}, ""},
		{[]ast.DoArg{{Name: "message", Kind: ast.StringArg, Value: "x"}, {Name: "code", Kind: ast.NumberArg, Value: "409"}}, "409"},
	}
	for _, c := range cases {
		if got := rejectStatus(ast.Exec{Args: c.args}); got != c.want {
			t.Errorf("rejectStatus(%+v) = %q, want %q", c.args, got, c.want)
		}
	}
}
