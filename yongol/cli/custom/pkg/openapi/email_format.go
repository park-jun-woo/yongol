//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what emailFormat — 요청 본문의 이메일 문자열 필드에 format: email이 없으면 OAL-002
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// emailFormat reports each request body string field whose name ends in
// "email" (email, newEmail, contact_email) and whose format is not email:
// the generated validation then takes any text as an address.
func emailFormat(path string, t *openapi3.T) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, f := range requestBodyFields(t) {
		s := f.schema
		ctx := tangine.NewContext()
		ctx.Set("name", fieldWord(f.name))
		ctx.Set("format", s.Format)
		ctx.Set("stringType", s.Type.Includes("string"))
		if score, _ := policy.CheckingOAL002(ctx, nil); score <= 0 {
			continue
		}
		diags = append(diags, diagnostic.Diagnostic{
			Pos: originPos(path, s.Origin), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: CodeEmailFormat,
			Message: fmt.Sprintf("request field %q is an email address with no format: email", f.name),
			Advice:  "Add format: email so a malformed address is rejected before the handler",
		})
	}
	return diags
}
