//ff:func feature=generate type=test control=sequence
//ff:what callsWrite 시험 — yongol/model 별칭의 쓰기 쿼리만, 다른 별칭·읽기·조건 없는 do는 아님
package generate

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestCallsWrite(t *testing.T) {
	doc := &ast.Document{Sees: []ast.See{{Alias: "모델", Package: "yongol/model"}, {Alias: "x", Package: "internal/x"}}}
	writes := map[string]bool{"Create": true}
	ep := ast.Endpoint{Execs: []ast.Exec{{Kind: ast.DoExec}, {Kind: ast.DoExec, Func: &ast.Ref{Alias: "x", Name: "Create"}}, {Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Find"}}}}
	if callsWrite(doc, ep, writes) {
		t.Error("no model write: want false")
	}
	ep.Execs = append(ep.Execs, ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Create"}})
	if !callsWrite(doc, ep, writes) {
		t.Error("model write: want true")
	}
}
