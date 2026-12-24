//ff:func feature=oatg type=rule control=iteration dimension=1
//ff:what OATGV-002 — op 문서의 응답 do 본문 키가 답하는 응답 스키마의 속성이 아니다(OATGV-003 대상·열린 스키마는 건너뛴다)
package oatg

// oatgv002ResponseKeyUnknown reports each body key of a response do that
// is not a property of the response schema it answers with. An answer
// without a schema (OATGV-003 reports it) or with an open property set
// (closedProps) is skipped.
func oatgv002ResponseKeyUnknown(in *input) []finding {
	var out []finding
	for _, a := range in.Answers {
		props, _ := closedProps(targetSchema(a))
		out = append(out, unknownKeys(a, props)...)
	}
	return out
}
