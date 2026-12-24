//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Document.implicitNodeFindings — 규칙 선언·판정·using 없는 사안 노드(같은 패키지 함수)를 찾는다
package tangdown

import "fmt"

// implicitNodeFindings finds case nodes that tangdown binds to a same-package
// function of the same name: no tangdown:규칙 declaration, no checking, no
// using clause.
func (d *Document) implicitNodeFindings() []finding {
	rules := ruleIndex(d.AST)
	var out []finding
	for _, c := range d.AST.Cases {
		for _, n := range c.Nodes {
			if n.Using == nil && n.Checking == nil && rules[n.Name] == nil {
				out = append(out, finding{At: orLine(n.NameSpan, n.Line), Message: fmt.Sprintf("node %q is not declared in tangdown:규칙, so it names a same-package function", n.Name), Advice: "Declare the rule in tangdown:규칙"})
			}
		}
	}
	return out
}
