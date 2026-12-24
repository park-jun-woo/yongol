//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what errorBodyMissing — 선언한 4xx·5xx·4XX·5XX·default 응답에 application/json 본문 스키마가 없으면 OAV-006
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// errorBodyMissing reports each error response (errorResponses) without
// an application/json schema, at the response. The generated failure()
// answers every error status with the JSON body {code, error, details?};
// a response declared without one makes the generated server write it
// outside the declared response types, so the contract and the answer
// disagree.
func errorBodyMissing(path string, t *openapi3.T) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, r := range errorResponses(t) {
		var mt *openapi3.MediaType
		if r.ref != nil && r.ref.Value != nil {
			mt = r.ref.Value.Content.Get("application/json")
		}
		var ref *openapi3.SchemaRef
		if mt != nil {
			ref = mt.Schema
		}
		ctx := tangine.NewContext()
		ctx.Set("json", mt != nil)
		ctx.Set("schema", ref != nil)
		ctx.Set("resolved", ref != nil && ref.Value != nil)
		if score, _ := policy.CheckingOAV006(ctx, nil); score <= 0 {
			continue
		}
		diags = append(diags, diagnostic.Diagnostic{
			Pos: responsePos(path, r.ref), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeErrorBodyMissing,
			Message: fmt.Sprintf("%s has no application/json body schema, but the generated server answers it with the JSON error body {code, error}", r.label),
			Advice:  "Give the response content: application/json with a schema, e.g. schema: {$ref: \"#/components/schemas/Error\"} with code and error as required strings",
		})
	}
	return diags
}
