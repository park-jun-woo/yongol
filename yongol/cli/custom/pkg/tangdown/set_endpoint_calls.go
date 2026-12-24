//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Set.endpointCalls — 파싱된 모든 문서의 업무 본문 do 호출을 모은다
package tangdown

// endpointCalls lists the do statements of every endpoint of the parsed
// documents of s, in path then source order.
func (s *Set) endpointCalls() []endpointCall {
	var out []endpointCall
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		for _, ep := range d.AST.Provides {
			out = append(out, d.endpointCalls(ep)...)
		}
	}
	return out
}
