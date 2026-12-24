//ff:func feature=openapi type=rule control=iteration dimension=2
//ff:what repeatedPathParams — 한 경로에 같은 {이름}이 두 번 나오면 OAV-003
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// repeatedPathParams reports each path key that names one {param} twice
// (/a/{id}/b/{id}), once per repeated name, at the path key. kin-openapi
// compares the set of names only and lets it pass; the generated handler
// then has two arguments of one name.
func repeatedPathParams(path string, t *openapi3.T) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, key := range pathKeys(t) {
		seen := map[string]int{}
		for _, name := range pathParamNames(key) {
			seen[name]++
			ctx := tangine.NewContext()
			ctx.Set("count", seen[name])
			if score, _ := policy.CheckingOAV003(ctx, nil); score <= 0 {
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{
				Pos: originPos(path, t.Paths.Value(key).Origin), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodePathParamRepeat,
				Message: fmt.Sprintf("path %s names the parameter {%s} more than once", key, name),
				Advice:  "Give every path parameter its own name, e.g. /teams/{teamID}/members/{memberID}",
			})
		}
	}
	return diags
}
