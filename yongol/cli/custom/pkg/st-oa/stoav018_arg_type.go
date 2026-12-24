//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-018 — fetch·action의 data-in 값 형이 op 매개변수·요청 본문 필드 형과 맞지 않는다
package stoa

// stoav018ArgType reports every data-in value of a fetch or action whose
// type does not fit the parameter or request body field it fills.
func stoav018ArgType(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		if !ok || u.El.In == nil {
			continue
		}
		out = append(out, argTypeFindings(in, u, o)...)
	}
	return out
}
