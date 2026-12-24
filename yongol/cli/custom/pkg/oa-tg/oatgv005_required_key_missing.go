//ff:func feature=oatg type=rule control=iteration dimension=1
//ff:what OATGV-005 — op 문서의 응답 do가 답하는 응답 스키마의 required 속성을 빠뜨렸다(OATGV-003 대상·키를 모르는 본문은 건너뛴다)
package oatg

// oatgv005RequiredKeyMissing reports each required property of the
// response schema a response do answers with that the do does not write.
// An answer without a schema (OATGV-003 reports it) or whose body keys
// are unknown (Opaque) is skipped.
func oatgv005RequiredKeyMissing(in *input) []finding {
	var out []finding
	for _, a := range in.Answers {
		if s := targetSchema(a); s != nil {
			out = append(out, missingRequired(a, s)...)
		}
	}
	return out
}
