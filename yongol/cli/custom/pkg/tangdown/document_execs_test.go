//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.execs — 업무 본문의 do를 먼저, 내부 본문의 do를 다음에 소스 순서로 모으고 본문이 없으면 nil
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentExecs(t *testing.T) {
	d := bindDoc(KindFlow, "Run")
	if got := d.execs(); got != nil {
		t.Errorf("no body: %+v", got)
	}
	d.AST.Provides = []ast.Endpoint{{Execs: []ast.Exec{{Line: 1}, {Line: 2}}}, {Execs: []ast.Exec{{Line: 3}}}}
	d.AST.Internals = []ast.Internal{{Execs: []ast.Exec{{Line: 4}}}, {}}
	got := d.execs()
	if len(got) != 4 {
		t.Fatalf("execs = %+v", got)
	}
	for i, e := range got {
		if e.Line != i+1 {
			t.Errorf("exec %d at line %d", i, e.Line)
		}
	}
}
