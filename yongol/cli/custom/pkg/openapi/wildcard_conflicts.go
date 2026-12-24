//ff:func feature=openapi type=rule control=iteration dimension=2
//ff:what wildcardConflicts — 같은 메서드의 두 경로가 같은 자리에 이름이 다른 {매개변수}를 두면 OAV-004(gin이 기동하며 panic)
package openapi

import (
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// wildcardConflicts reports each pair of paths that share an HTTP method
// and, after the same leading segments, put differently named {params} in
// one place (/users/{id} and /users/{userId}/posts; {id} and {ID} too). The
// generated gin router keeps one tree per method and panics at startup on
// two wildcard names in one place. The diagnostic sits at the later path
// key.
func wildcardConflicts(path string, t *openapi3.T) []diagnostic.Diagnostic {
	keys := pathKeys(t)
	var diags []diagnostic.Diagnostic
	for j, later := range keys {
		for _, earlier := range keys[:j] {
			an, bn, ok := wildcardConflict(earlier, later)
			if !ok {
				continue
			}
			methods := sharedMethods(t.Paths.Value(earlier), t.Paths.Value(later))
			ctx := tangine.NewContext()
			ctx.Set("methods", methods)
			if score, _ := policy.CheckingOAV004Methods(ctx, nil); score <= 0 {
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{
				Pos: originPos(path, t.Paths.Value(later).Origin), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodePathParamConflict,
				Message: fmt.Sprintf("path %s puts {%s} where %s has {%s} (%s): the router cannot hold two parameter names in one place", later, bn, earlier, an, strings.Join(methods, ", ")),
				Advice:  fmt.Sprintf("Use one name for the parameter in that place in every path, e.g. {%s} in both", an),
			})
		}
	}
	return diags
}
