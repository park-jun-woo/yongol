//ff:func feature=tangdown type=accessor control=iteration dimension=2
//ff:what Set.ServingOps — yongol/serve의 Run을 부르는 업무 이름들. 같은 앱의 다른 업무를 거쳐 부르는 것도 센다
package tangdown

// ServingOps returns the names of the endpoints of s that start the
// servers of the project: a do statement of theirs calls yongol/serve.Run
// or another endpoint of services/ that does.
func (s *Set) ServingOps() map[string]bool {
	out := map[string]bool{}
	serving := map[string]bool{} // caseKey(package, endpoint)
	for grown := true; grown; {
		grown = false
		for _, ref := range s.endpointCalls() {
			if serving[ref.Caller] || !ref.Serve && !serving[ref.Callee] {
				continue
			}
			serving[ref.Caller], out[ref.Name], grown = true, true, true
		}
	}
	return out
}
