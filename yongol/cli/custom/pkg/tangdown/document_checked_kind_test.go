//ff:func feature=tangdown type=test control=sequence
//ff:what Document.checkedKind — 판정 없음·같은 문서 판정은 false, 다른 문서 판정은 대상 종류와 true
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCheckedKind(t *testing.T) {
	d := bindDoc(KindFlow, "op")
	if _, cross := d.checkedKind(ast.Node{Name: "n"}); cross {
		t.Error("plain node is cross")
	}
	if _, cross := d.checkedKind(ast.Node{Name: "n", Checking: &ast.Ref{Name: "편집 권한"}}); cross {
		t.Error("local checking is cross")
	}
	if kind, cross := d.checkedKind(ast.Node{Name: "n", Checking: &ast.Ref{Alias: "자원", Name: "a → b"}}); !cross || kind != CaseTransition {
		t.Errorf("transition check: %q %v", kind, cross)
	}
	if kind, cross := d.checkedKind(ast.Node{Name: "n", Checking: &ast.Ref{Alias: "자원", Name: "편집 권한"}}); !cross || kind != "" {
		t.Errorf("other check: %q %v", kind, cross)
	}
}
