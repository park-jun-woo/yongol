//ff:func feature=tangdown type=accessor control=sequence
//ff:what Set.MFAOps — yongol/mfa의 do 가운데 funcs의 하나를 부르는 업무 이름들. 같은 앱의 다른 업무를 거쳐 부르는 것도 센다
package tangdown

import "slices"

// MFAOps returns the names of the endpoints of s that call one of the
// functions funcs of yongol/mfa, themselves or through another endpoint of
// services/.
func (s *Set) MFAOps(funcs ...string) map[string]bool {
	return s.opsReaching(func(c endpointCall) bool { return c.MFA != "" && slices.Contains(funcs, c.MFA) })
}
