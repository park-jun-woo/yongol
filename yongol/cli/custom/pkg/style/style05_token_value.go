//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-003 — 토큰 값이 네임스페이스가 정한 꼴(색, 길이, 수 …)이고 var()·theme() 없는 리터럴인가
package style

// style05TokenValue: every token value is a literal of the form its
// namespace takes. Tokens in no namespace are CSV-002's.
func style05TokenValue(set *Set) []finding {
	var out []finding
	for _, s := range sheets(set) {
		for _, t := range s.Tokens {
			if msg := tokenValueProblem(t); msg != "" {
				out = append(out, finding{Pos: t.ValuePos, Message: msg, Advice: "write the literal value: colors as hex or oklch(), sizes with a unit"})
			}
		}
	}
	return out
}
