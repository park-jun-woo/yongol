//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.opsReaching — 업무 본문의 do 가운데 hit인 것을 부르는 업무 이름들. 같은 앱의 다른 업무를 거쳐 부르는 것도 센다
package tangdown

// opsReaching returns the names of the endpoints of s one of whose do
// statements is a hit or calls another endpoint of services/ that has one.
func (s *Set) opsReaching(hit func(endpointCall) bool) map[string]bool {
	out := map[string]bool{}
	reached := map[string]bool{} // caseKey(package, endpoint)
	for grown := true; grown; {
		grown = false
		for _, ref := range s.endpointCalls() {
			if reached[ref.Caller] || !hit(ref) && !reached[ref.Callee] {
				continue
			}
			reached[ref.Caller], out[ref.Name], grown = true, true, true
		}
	}
	return out
}
