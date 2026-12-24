//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what passwordMinLength — 요청 본문의 비밀번호 문자열 필드에 minLength가 없으면 OAL-001
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// passwordMinLength reports each request body string field that holds a
// password (format: password, or a name ending in "password": password,
// newPassword, current_password) and sets no minLength: the generated
// validation then takes a one-letter password.
func passwordMinLength(path string, t *openapi3.T) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, f := range requestBodyFields(t) {
		s := f.schema
		ctx := tangine.NewContext()
		ctx.Set("name", fieldWord(f.name))
		ctx.Set("format", s.Format)
		ctx.Set("minimum", s.MinLength)
		ctx.Set("stringType", s.Type.Includes("string"))
		if score, _ := policy.CheckingOAL001(ctx, nil); score <= 0 {
			continue
		}
		diags = append(diags, diagnostic.Diagnostic{
			Pos: originPos(path, s.Origin), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: CodePasswordMinLength,
			Message: fmt.Sprintf("request field %q is a password with no minLength", f.name),
			Advice:  "Set minLength (e.g. minLength: 8) so a short password is rejected before the handler",
		})
	}
	return diags
}
