//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-010 — tangdown:내부 줄(`발생 시`, `매 …마다`)은 yongol 프로필에서 check(구독은 features topics의 처리기 엔드포인트로)
package tangdown

// tg10Internal finds every tangdown:내부 trigger. The yongol profile has no
// internal entries: a queue subscription is a features topic whose
// handler is a tangdown:업무 endpoint, and the runtime has no scheduler.
// The trigger stays a tangdown language feature.
func tg10Internal(d *Document) []finding {
	var out []finding
	for _, in := range d.AST.Internals {
		out = append(out, finding{At: stmtSpan(in.Line, in.Col, in.EndLine, in.EndCol), Message: "tangdown:내부 triggers (발생 시, 매 … 마다) are not used in the yongol profile", Advice: "Subscribe in features.yaml (topics: topic, handle, message) and write the handler as the tangdown:업무 endpoint `<handle>` 를 한다면 in services/<feature>/<handle>.md"})
	}
	return out
}
