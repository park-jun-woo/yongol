//ff:func feature=oatg type=rule control=iteration dimension=1
//ff:what OATGV-004 — op 문서의 거절 do(errors Response) code를 op가 선언하지 않았거나(정확한 상태·NXX·default) 그 응답에 application/json 본문 스키마가 없다
package oatg

// oatgv004RejectNotDeclared reports each rejection do whose code literal
// the operation declares no response for, or declares one without an
// application/json schema (rejectProblem), at the code.
func oatgv004RejectNotDeclared(in *input) []finding {
	var out []finding
	for _, r := range in.Rejects {
		if msg := rejectProblem(r); msg != "" {
			out = append(out, finding{Pos: r.Pos, Message: msg,
				Advice: "declare the status with application/json content (the error body schema) in the operation's responses, or reject with a declared status"})
		}
	}
	return out
}
