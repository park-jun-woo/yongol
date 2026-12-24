//ff:func feature=oatg type=rule control=iteration dimension=1
//ff:what OATGV-003 — op 문서의 응답 do가 op가 선언하지 않은 상태로 답하거나, 선언 응답에 JSON이 없는데 JSON 본문을 보낸다
package oatg

// oatgv003AnswerNotDeclared reports each response do whose answer the
// operation does not declare (answerProblem), at the response function.
func oatgv003AnswerNotDeclared(in *input) []finding {
	var out []finding
	for _, a := range in.Answers {
		if msg := answerProblem(a); msg != "" {
			out = append(out, finding{Pos: a.Pos, Message: msg, Advice: "declare the status with application/json content for a JSON answer in the operation's responses, or answer with a declared one"})
		}
	}
	return out
}
