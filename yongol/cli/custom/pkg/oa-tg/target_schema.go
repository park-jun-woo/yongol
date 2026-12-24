//ff:func feature=oatg type=util control=sequence
//ff:what targetSchema — 응답 do가 답하는 상태에 op가 선언한 응답의 application/json 스키마(NoContent·성공 상태 없음·미선언·JSON 없음은 nil)
package oatg

import "github.com/getkin/kin-openapi/openapi3"

// targetSchema returns the application/json schema of the response a's
// operation declares for the status a answers with (responseFor). Nil
// for response.NoContent, for a status the operation does not declare,
// for a JSON answer without a 2xx status and for a response without
// application/json content: the cases OATGV-003 reports.
func targetSchema(a answer) *openapi3.Schema {
	if a.Func == "NoContent" || a.Status == 0 {
		return nil
	}
	r := responseFor(a.Op.Op, a.Status)
	if r == nil || r.Value == nil {
		return nil
	}
	return jsonSchema(r.Value.Content)
}
