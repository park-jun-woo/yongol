//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-006 — [Captures]·[Asserts]의 jsonpath가 기대 상태의 응답 스키마에서 닿지 않는 필드를 읽는다
package huoa

// huoav006JSONPathUnreachable reports each jsonpath query of a request's
// [Captures] and [Asserts] that reads a field the JSON schema of the
// expected response does not have. A request without an operation
// (HUOAV-001), a status the operation does not declare (HUOAV-002), HTTP *
// and a response without a JSON schema are skipped.
func huoav006JSONPathUnreachable(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		if c.Op == nil {
			continue
		}
		s := responseSchema(c)
		if s == nil {
			continue
		}
		out = append(out, unreachableQueries(jsonPathQueries(c.Entry.Response), s, c)...)
	}
	return out
}
