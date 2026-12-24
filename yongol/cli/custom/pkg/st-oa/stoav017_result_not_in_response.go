//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-017 — fetch·action의 data-out 결과 이름이 op 2xx 응답 본문의 필드가 아니다(맨 참조 꼴은 응답 본문이 없을 때)
package stoa

import "github.com/park-jun-woo/stml"

// stoav017ResultNotInResponse reports every data-out result of a fetch or
// action that the 2xx response of its operation does not have: a result
// name is a top-level field of the response body, and the bare form needs
// a response body.
func stoav017ResultNotInResponse(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		if !ok || u.El.Out == nil {
			continue
		}
		entries := u.El.Out.Entries
		if u.El.Out.Whole != nil {
			entries = []stml.Entry{{NamePos: u.El.Out.Pos}}
		}
		for _, e := range entries {
			if why := resultProblem(u, o, e.Name); why != "" {
				out = append(out, finding{
					Pos:     e.NamePos,
					Message: outLabel(e.Name) + " of " + u.Name + ": " + why,
					Advice:  "Name a top-level field of the 2xx response body, or add it to the response schema.",
				})
			}
		}
	}
	return out
}
