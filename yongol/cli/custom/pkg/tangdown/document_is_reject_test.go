//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.isReject — 함수 없음·다른 함수 이름·errors 아닌 별칭·없는 별칭은 거절이 아니고 `error`.`Response` 만 거절이다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentIsReject(t *testing.T) {
	d := bindDoc(KindFlow, "Run")
	cases := []struct {
		fn   *ast.Ref
		want bool
	}{
		{nil, false},
		{&ast.Ref{Alias: "error", Name: "Other"}, false},
		{&ast.Ref{Alias: "외부", Name: "Response"}, false},
		{&ast.Ref{Alias: "없는", Name: "Response"}, false},
		{&ast.Ref{Alias: "error", Name: "Response"}, true},
	}
	for _, c := range cases {
		if got := d.isReject(ast.Exec{Func: c.fn}); got != c.want {
			t.Errorf("isReject(%+v) = %v, want %v", c.fn, got, c.want)
		}
	}
}
