//ff:func feature=oatg type=rule control=iteration dimension=2
//ff:what OATGV-006 — op 문서 응답 do의 값 꼴(리터럴, request·query 입력, client)이 답하는 응답 스키마 속성의 형·format과 다르다(구 XOS-67)
package oatg

// oatgv006ResponseValueType matches every body value of a response do
// with the property of the same name (fold) in the response schema it
// answers with (valueFindings): literals, request and query inputs and
// the client strings are traced, other values are not judged. An answer
// without a schema (OATGV-003) and a key the schema does not declare
// (OATGV-002) are skipped.
func oatgv006ResponseValueType(in *input) []finding {
	var out []finding
	for _, a := range in.Answers {
		s := targetSchema(a)
		if s == nil {
			continue
		}
		props := allProps(s)
		for _, k := range a.Keys {
			out = append(out, valueFindings(a, k.Name, k.Arg, propNamed(props, k.Name))...)
		}
	}
	return out
}
