//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-005 — 확신도 관문(`확신 N% …`)은 프로파일에서 금지(업무·내부 do 문장)
package tangdown

// tg05Certainty finds do statements with a certainty gate.
func tg05Certainty(d *Document) []finding {
	var out []finding
	for _, e := range d.execs() {
		if e.Certainty != nil {
			out = append(out, finding{At: stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol), Message: "certainty gate (확신) is not allowed in the yongol profile", Advice: "Remove the gate"})
		}
	}
	return out
}
