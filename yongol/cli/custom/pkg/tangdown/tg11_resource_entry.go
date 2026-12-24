//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-011 — 자원 문서에 업무 절이 있다(내부 절은 어느 문서든 YGV-010)
package tangdown

// tg11ResourceEntry finds endpoints in a resource document: it is pure
// judgment, called only through checking. Internal triggers are YGV-010's
// in every document.
func tg11ResourceEntry(d *Document) []finding {
	if d.Kind != KindResource {
		return nil
	}
	var out []finding
	for _, ep := range d.AST.Provides {
		out = append(out, finding{At: stmtSpan(ep.Line, ep.Col, ep.EndLine, ep.EndCol), Message: "a resource document has no endpoints (tangdown:업무)", Advice: "Move the flow to services/<feature>/<Op>.md"})
	}
	return out
}
