//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-016 — 한 자원 문서의 전이 사안들이 서로 다른 상태 열을 본다
package tangdown

import "fmt"

// tg16StateColumn finds transitions that test another state column than
// the first transition of the document: a table has one state column.
func tg16StateColumn(d *Document) []finding {
	first := ""
	var out []finding
	for _, t := range d.transitions() {
		if t.Column == "" {
			continue
		}
		if first == "" {
			first = t.Column
		} else if t.Column != first {
			out = append(out, finding{At: posSpan(t.Pos), Message: fmt.Sprintf("transition %q tests column %q, but earlier transitions test %q", t.From+arrow+t.To, t.Column, first), Advice: "Use one state column per table"})
		}
	}
	return out
}
