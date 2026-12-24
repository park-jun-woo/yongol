//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.fromStateColumn — 전이 사안의 유일한 일반 규칙이 from 상태를 보는 호스트 규칙이면 그 상태 열
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// fromStateColumn returns the state column a transition case tests when
// its single general node is bound to a tangdown:규칙 host rule of a
// from-state form (see fromStateCompare). Other conditions of the
// transition (a requested target state, say) are exception or counter
// nodes of the case, not part of that rule. ok is false otherwise.
func (d *Document) fromStateColumn(c ast.Case, from string, rules map[string]*ast.InlineRule) (string, bool) {
	var general []ast.Node
	for _, n := range c.Nodes {
		if n.Role == ast.GeneralRule {
			general = append(general, n)
		}
	}
	if len(general) != 1 || general[0].Using != nil || general[0].Checking != nil || rules[general[0].Name] == nil {
		return "", false
	}
	return d.fromStateCompare(rules[general[0].Name], from)
}
