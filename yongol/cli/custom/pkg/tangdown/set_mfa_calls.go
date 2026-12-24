//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Set.mfaCalls — 업무들이 부르는 yongol/mfa의 함수 이름들(집합이 없으면 빈 집합)
package tangdown

// mfaCalls returns the names of the yongol/mfa functions the endpoints of s
// call; none for a nil s.
func (s *Set) mfaCalls() map[string]bool {
	out := map[string]bool{}
	if s == nil {
		return out
	}
	for _, c := range s.endpointCalls() {
		if c.MFA != "" {
			out[c.MFA] = true
		}
	}
	return out
}
