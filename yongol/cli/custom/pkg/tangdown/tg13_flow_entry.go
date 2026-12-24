//ff:func feature=tangdown type=rule control=selection
//ff:what YGV-013 — 흐름 문서의 업무가 하나가 아니거나 이름이 주제(op·handle)와 다르다(업무 없는 문서는 뺀다: 사안 전용 문서, 내부 줄은 YGV-010)
package tangdown

import "fmt"

// tg13FlowEntry checks the entry of a flow document: an operation or
// handler document has exactly one endpoint, named after the subject (the
// features op or topic handle). A document without endpoint - a
// cases-only document, which only judges, or one with tangdown:내부
// triggers, which YGV-010 reports - is left alone.
func tg13FlowEntry(d *Document) []finding {
	a := d.AST
	switch {
	case d.Kind != KindFlow || len(a.Provides) == 0:
		return nil
	case len(a.Provides) != 1:
		return []finding{{At: d.AST.SubjectSpan, Message: fmt.Sprintf("a flow document has exactly one tangdown:업무 endpoint; it has %d", len(a.Provides)), Advice: "Keep one endpoint per operation or handler document"}}
	case len(a.Provides) == 1 && a.Provides[0].Name != a.Subject:
		return []finding{{At: orLine(a.Provides[0].NameSpan, a.Provides[0].Line), Message: fmt.Sprintf("endpoint %q must be named after the subject %q (the op or handle)", a.Provides[0].Name, a.Subject), Advice: "Write `<주제>` 를 한다면"}}
	default:
		return nil
	}
}
