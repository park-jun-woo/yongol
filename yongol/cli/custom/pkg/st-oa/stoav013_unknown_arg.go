//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-013 — data-in 이름이 op 인자가 아니다(fetch: 경로·쿼리 매개변수, action: 그것과 요청 본문 맨 위 필드)
package stoa

// stoav013UnknownArg reports every data-in name of a fetch or action that
// is not an argument of its operation.
func stoav013UnknownArg(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		if !ok || u.El.In == nil {
			continue
		}
		for _, e := range u.El.In.Entries {
			if why := argProblem(u, o, e.Name); why != "" {
				out = append(out, finding{
					Pos:     e.NamePos,
					Message: `data-in "` + e.Name + `" of ` + u.Name + ": " + why,
					Advice:  "Name a parameter or request body field of the operation (case matters), or add it to the OpenAPI document.",
				})
			}
		}
	}
	return out
}
