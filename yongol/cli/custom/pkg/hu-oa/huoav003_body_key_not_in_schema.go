//ff:func feature=huoa type=rule control=iteration dimension=1
//ff:what HUOAV-003 — Hurl JSON 본문의 최상위 키가 operation 요청 스키마의 닫힌 속성 집합에 없다(4xx 기대는 제외)
package huoa

// huoav003BodyKeyNotInSchema reports each top-level key of a JSON object
// body that the operation's closed request schema does not declare. A
// request that expects 4xx (a deliberate bad body), one without an
// operation (HUOAV-001) and an open schema are skipped.
func huoav003BodyKeyNotInSchema(in *input) []finding {
	var out []finding
	for _, c := range in.Calls {
		body := objectBody(c.Entry.Request)
		if c.Op == nil || body == nil {
			continue
		}
		props, closed := closedProps(requestSchema(c.Op.Op))

		out = append(out, unknownKeys(body, props, opLabel(*c.Op), closed, expectedClass(c))...)
	}
	return out
}
