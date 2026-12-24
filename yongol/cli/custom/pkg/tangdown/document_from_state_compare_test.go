//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.fromStateCompare — 함수 없음·다른 함수·인자 빠짐·리터럴 아님·다른 상태·맥락 아님·행 키 아님·한 단계 경로는 건너뛰고 state IsCurrentState와 expression Equals 꼴의 열을 준다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentFromStateCompare(t *testing.T) {
	d := bindDoc(KindResource, "order_items")
	d.AST.Sees = append(d.AST.Sees, ast.See{Alias: "상태", Package: pathState}, ast.See{Alias: "식", Package: pathExpression})
	state := &ast.Ref{Alias: "상태", Name: "IsCurrentState"}
	lit := func(name, v string) ast.DoArg { return ast.DoArg{Name: name, Kind: ast.StringArg, Value: v} }
	ctx := func(name, root, sub string) ast.DoArg {
		return ast.DoArg{Name: name, Kind: ast.CtxArg, Value: root, Sub: sub}
	}
	skipped := []ast.InlineRule{
		{Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order-items", "a")}},
		{Using: &ast.Ref{Alias: "외부", Name: "IsCurrentState"}, Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order-items", "b")}},
		{Using: &ast.Ref{Alias: "상태", Name: "IsExpired"}, Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order-items", "c")}},
		{Using: state, Args: []ast.DoArg{ctx("current-state", "order-items", "d")}},
		{Using: state, Args: []ast.DoArg{lit("from", "draft")}},
		{Using: state, Args: []ast.DoArg{ctx("from", "request", "from"), ctx("current-state", "order-items", "e")}},
		{Using: state, Args: []ast.DoArg{lit("from", "sent"), ctx("current-state", "order-items", "f")}},
		{Using: state, Args: []ast.DoArg{lit("from", "draft"), lit("current-state", "g")}},
		{Using: state, Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order_items", "h")}},
		{Using: state, Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order-items", "")}},
	}
	for i := range skipped {
		if col, ok := d.fromStateCompare(&skipped[i], "draft"); ok || col != "" {
			t.Errorf("rule %d matched: %q", i, col)
		}
	}
	matched := map[string]ast.InlineRule{
		"status": {Using: state, Args: []ast.DoArg{lit("from", "draft"), ctx("current-state", "order-items", "status")}},
		"state":  {Using: &ast.Ref{Alias: "식", Name: "Equals"}, Args: []ast.DoArg{ctx("value", "order-items", "state"), lit("target", "draft")}},
	}
	for want, r := range matched {
		if col, ok := d.fromStateCompare(&r, "draft"); !ok || col != want {
			t.Errorf("fromStateCompare = %q, %v; want %q", col, ok, want)
		}
	}
}
