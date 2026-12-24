//ff:func feature=tangdown type=util control=sequence
//ff:what Document.checkedKind — 노드가 다른 문서 사안을 판정하면 대상 사안 종류(전이, 빈 값은 일반 공유 판정)와 true
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// checkedKind returns the kind of the case n checks in another document
// (alias-qualified checking) and true; local checking and plain nodes
// give false.
func (d *Document) checkedKind(n ast.Node) (CaseKind, bool) {
	if n.Checking == nil || n.Checking.Alias == "" {
		return "", false
	}
	return caseKindOf(n.Checking.Name), true
}
