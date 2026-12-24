//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-015 — action이 op 요청 본문의 필수 필드를 보내지 않는다(블록 꼴 이름 없음, 맨 참조 꼴 이벤트 스키마에 없음)
package stoa

// stoav015RequiredFieldMissing reports every required request body field
// an action does not send. An action without data-in is STML's (STV-049).
func stoav015RequiredFieldMissing(in *input) []finding {
	var out []finding
	for _, u := range in.Calls {
		o, ok := opOf(in, u)
		body := bodyOf(u, o)
		if !ok || body == nil || u.El.In == nil {
			continue
		}
		for _, name := range missingFields(in, u, o, body) {
			out = append(out, finding{
				Pos:     u.El.In.Pos,
				Message: `data-action "` + u.Name + `" does not send the required request body field "` + name + `" of ` + opLabel(o),
				Advice:  "Add the field to data-in, or to the event schema of the component contract when data-in sends the whole event value.",
			})
		}
	}
	return out
}
