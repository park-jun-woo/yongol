//ff:func feature=tangdown type=test control=sequence
//ff:what Document.casesOnly — 업무·내부 없는 흐름 문서만 사안 전용이고 자원 문서·업무 있는 문서·내부 줄 있는 문서는 아니다
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCasesOnly(t *testing.T) {
	only := &Document{Kind: KindFlow, AST: &ast.Document{}}
	res := &Document{Kind: KindResource, AST: &ast.Document{}}
	op := &Document{Kind: KindFlow, AST: &ast.Document{Provides: []ast.Endpoint{{Name: "Op"}}}}
	ev := &Document{Kind: KindFlow, AST: &ast.Document{Internals: []ast.Internal{{Event: "x"}}}}
	if !only.casesOnly() || res.casesOnly() || op.casesOnly() || ev.casesOnly() {
		t.Error("only a flow document without endpoint and internal trigger is cases-only")
	}
}
