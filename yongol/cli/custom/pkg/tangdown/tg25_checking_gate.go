//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-023 — 다른 문서 사안이 관문 꼴(do 조건 `별칭`.`사안` 이 아니면 거절, 또는 관문 사안의 일반 규칙) 밖에서 쓰였다
package tangdown

import "fmt"

// tg25CheckingGate finds uses of another document's case outside the gate
// pattern: cross-document checking nodes (see checkingProblem) and do
// conditions that name such a case directly (see aliasGateProblem).
func tg25CheckingGate(d *Document) []finding {
	var out []finding
	for _, c := range d.AST.Cases {
		for _, n := range c.Nodes {
			kind, cross := d.checkedKind(n)
			if !cross {
				continue
			}
			if p := d.checkingProblem(c, n, kind); p != "" {
				out = append(out, finding{At: stmtSpan(n.Line, n.Col, n.EndLine, n.EndCol), Message: fmt.Sprintf("check %q: %s", n.Name, p), Advice: "See the gate pattern in GRAMMAR.md"})
			}
		}
	}
	for _, e := range d.execs() {
		if p := d.aliasGateProblem(e); p != "" {
			out = append(out, finding{At: orLine(e.CondSpan, e.Line), Message: fmt.Sprintf("do condition `%s`.`%s`: %s", e.NodeAlias, e.Node, p), Advice: "See the gate pattern in GRAMMAR.md"})
		}
	}
	return out
}
