//ff:func feature=openapi type=rule control=iteration dimension=2
//ff:what errorBodyFields — 오류 응답의 JSON 본문 스키마($ref 따라감)가 code·error를 required string으로 갖지 않으면 OAV-007(같은 스키마·필드는 한 번)
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// errorBodyFields reports each error response (errorResponses) whose
// application/json schema does not hold code and error as required string
// properties (errorFieldProblem). The generated failure() sends both; the
// response type built from the schema drops a field it does not declare,
// so the answer would lose it. A schema shared by several responses is
// reported once per field, naming the first response. A response without
// a JSON schema is OAV-006's and is skipped; details is not required.
func errorBodyFields(path string, t *openapi3.T) []diagnostic.Diagnostic {
	seen := map[errorFieldKey]bool{}
	var diags []diagnostic.Diagnostic
	for _, r := range errorResponses(t) {
		ref := errorBodySchema(r.ref)
		if ref == nil {
			continue
		}
		for _, field := range []string{"code", "error"} {
			key := errorFieldKey{schema: ref.Value, field: field}
			msg, origin := errorFieldProblem(ref.Value, field)
			if msg == "" || seen[key] {
				continue
			}
			seen[key] = true
			diags = append(diags, diagnostic.Diagnostic{
				Pos: originPos(path, origin), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeErrorBodyFields,
				Message: fmt.Sprintf("the JSON body schema of %s %s; the generated error body always carries %q as a string", r.label, msg, field),
				Advice:  fmt.Sprintf("Declare %s: {type: string} under properties and list %q in required", field, field),
			})
		}
	}
	return diags
}
