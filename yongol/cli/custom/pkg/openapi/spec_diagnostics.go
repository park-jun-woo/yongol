//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what specDiagnostics — kin-openapi T.Validate 오류를 하나씩 OAV-001 진단으로(위치는 오류의 Origin, 같은 곳 같은 오류는 한 번, 다른 문구는 Basis에)
package openapi

import (
	"slices"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// specDiagnostics turns the error of T.Validate (run with
// EnableMultiError) into one OAV-001 diagnostic per reported problem.
// kin-openapi reports a broken $ref'd schema once at its declaration and
// again under every operation that uses it; those repeats (same position,
// same innermost error) are reported once, under the message that sorts
// first ("invalid components: ..." before "invalid paths: ..."). The
// texts of the repeats that differ from it are kept in its Basis, so no
// path kin-openapi reported is lost.
func specDiagnostics(path string, err error) []diagnostic.Diagnostic {
	errs := flattenErrors(err)
	slices.SortStableFunc(errs, func(a, b error) int { return strings.Compare(a.Error(), b.Error()) })
	at := map[specKey]int{}
	var diags []diagnostic.Diagnostic
	for _, e := range errs {
		k := specKey{pos: errorPos(path, e), leaf: leafError(e).Error()}
		i, ok := at[k]
		ctx := tangine.NewContext()
		ctx.Set("issues", errs)
		ctx.Set("reported", ok)
		if score, _ := policy.CheckingOAV001(ctx, nil); score > 0 {
			at[k] = len(diags)
			diags = append(diags, diagnostic.Diagnostic{Pos: k.pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeSpec, Message: e.Error()})
			continue
		}
		if b := "also reported as: " + e.Error(); e.Error() != diags[i].Message && !slices.Contains(diags[i].Basis, b) {
			diags[i].Basis = append(diags[i].Basis, b)
		}
	}
	return diags
}
