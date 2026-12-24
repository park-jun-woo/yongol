//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what caseAt.rules — 사안의 노드가 쓰는 규칙(규칙 절의 선언, 노드에 바로 적은 인자·근거)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// rules returns what the nodes of the case judge with: the tangdown:규칙
// rule a node names, and the arguments and grounds written on the node
// itself. A node that checks another case has neither; caseAt.refs follows
// it.
func (c caseAt) rules() []ast.InlineRule {
	index := ruleIndex(c.Doc.AST)
	var out []ast.InlineRule
	for _, n := range c.Case.Nodes {
		if r := index[n.Name]; r != nil {
			out = append(out, *r)
		}
		out = append(out, ast.InlineRule{Name: n.Name, Args: n.Args, Grounds: n.Grounds, Line: n.Line, Col: n.Col, EndLine: n.EndLine, EndCol: n.EndCol})
	}
	return out
}
