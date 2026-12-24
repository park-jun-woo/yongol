//ff:func feature=tangdown type=util control=sequence
//ff:what Document.checkRef — 흐름 문서가 다른 문서 사안 하나를 쓰는 자리를 CheckRef로 만든다(표 = .. 패키지에서 그 사안을 선언한 자원 문서, 전이면 from/to)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// checkRef builds the CheckRef of one use of case target of the package
// alias in a flow document: by node of flow case c, or by a do condition
// (c and node empty), at the span at. For an alias of the resource documents' package ".."
// Table is owners[key] (Set.caseOwners); it is empty otherwise. From/To
// are set for a transition target.
func (d *Document) checkRef(c, node, alias, target string, at ast.Span, owners map[string]string) CheckRef {
	key, ok := d.caseRefKey(alias, target)
	pos, _ := d.at(at)
	ref := CheckRef{Op: d.AST.Subject, Case: c, Node: node, Alias: alias, Target: target, Kind: caseKindOf(target), Pos: pos}
	if ok {
		ref.Table = owners[key]
	}
	ref.From, ref.To, _ = transitionName(target)
	return ref
}
