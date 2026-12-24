//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-006 — 배제(`배제한다`, `순서로 배제한다`)는 OpenAPI 프로파일에서 금지(임시)
package tangdown

// tg06Supersede finds supersede edges and chains in the OpenAPI profile. A chain is reported once, at its first
// expanded edge.
func tg06Supersede(d *Document) []finding {
	if d.OpenCLI {
		return nil
	}
	var out []finding
	for _, c := range d.AST.Cases {
		for i, s := range c.Supersedes {
			if i > 0 && s.Line == c.Supersedes[i-1].Line {
				continue
			}
			out = append(out, finding{At: stmtSpan(s.Line, s.Col, s.EndLine, s.EndCol), Message: "supersede (배제한다) is not allowed in the OpenAPI profile", Advice: "Use an except rule (예외 규칙) and `무효다`"})
		}
	}
	return out
}
