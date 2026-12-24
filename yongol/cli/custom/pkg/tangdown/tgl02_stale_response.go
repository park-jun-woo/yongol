//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGL-002 — 모델 do가 id로 행을 바꾸고 결과를 다시 쓰지 않았는데 뒤의 응답 do가 그 행 키를 읽는다
package tangdown

// tgl02StaleResponse finds, in every endpoint, a tangstd response do
// that reads a row key after a yongol/model do changed that row by its id
// with no output (Document.staleResponses; legacy S-36).
func tgl02StaleResponse(d *Document) []finding {
	var out []finding
	for _, ep := range d.AST.Provides {
		out = append(out, d.staleResponses(ep.Execs)...)
	}
	return out
}
