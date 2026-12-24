//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.gateKind — 사안 하나의 일반 규칙이 모두 같은 종류(권한·전이·일반 공유 판정)의 다른 문서 판정이면 그 종류와 true(관문 사안)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// gateKind returns the kind of resource case c gates on and true: every
// general node of c checks another document's case and all of them are
// of one kind - permission, transition or "" for a general shared case.
// It returns false when c has no general node, a general node that is a
// premise (no cross-document check) or general checks of two kinds.
func (d *Document) gateKind(c ast.Case) (CaseKind, bool) {
	var kind CaseKind
	seen := false
	for _, n := range c.Nodes {
		if n.Role != ast.GeneralRule {
			continue
		}
		k, cross := d.checkedKind(n)
		if !cross || (seen && k != kind) {
			return "", false
		}
		kind, seen = k, true
	}
	return kind, seen
}
