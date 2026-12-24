//ff:func feature=tangdown type=test control=sequence
//ff:what Document.endpointSpan — 업무가 있으면 첫 업무 이름 위치, 없으면 주제 줄
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentEndpointSpan(t *testing.T) {
	d := &Document{AST: &ast.Document{SubjectSpan: ast.Span{Line: 4}}}
	if got := d.endpointSpan(); got != (ast.Span{Line: 4}) {
		t.Errorf("no endpoint: got %+v", got)
	}
	d.AST.Provides = []ast.Endpoint{{Name: "Run", Line: 9}}
	if got := d.endpointSpan(); got != (ast.Span{Line: 9}) {
		t.Errorf("endpoint without name span: got %+v", got)
	}
}
