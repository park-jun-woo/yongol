//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what argParam — 매개변수 하나면 이름과 상관없이 그것, 여럿이면 squash 이름이 같은 것, 없으면 ok 거짓
package tgmo

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestArgParam(t *testing.T) {
	one := []queryParam{{Name: "id"}}
	many := []queryParam{{Name: "post_id"}, {Name: "title"}}
	for _, tc := range []struct {
		ps   []queryParam
		arg  string
		want string
		ok   bool
	}{
		{one, "post", "id", true},
		{many, "post-id", "post_id", true},
		{many, "PostID", "post_id", true},
		{many, "title", "title", true},
		{many, "body", "", false},
		{nil, "id", "", false},
	} {
		got, ok := argParam(tc.ps, ast.DoArg{Name: tc.arg})
		if got != tc.want || ok != tc.ok {
			t.Errorf("%v %s: got %q %v, want %q %v", tc.ps, tc.arg, got, ok, tc.want, tc.ok)
		}
	}
}
