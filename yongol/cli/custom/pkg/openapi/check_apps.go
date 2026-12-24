//ff:func feature=openapi type=rule control=iteration dimension=3
//ff:what CheckApps — 여러 app의 OpenAPI 문서에서 같은 operationId를 두 app이 쓰면 OAV-008(뒤 app의 operation에)
package openapi

import (
	"fmt"
	"maps"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckApps is the cross-app rule of the OpenAPI documents of one
// project, keyed by app name (ParseApps): an operationId is declared by
// one app only (OAV-008). The first app in name order keeps the name; each
// operation of a later app that repeats it is reported at its operationId,
// naming the app that has it. A repeat inside one document is not this
// rule's (kin-openapi reports it, OAV-001). A nil document or one without
// a model is skipped.
func CheckApps(docs map[string]*Document) []diagnostic.Diagnostic {
	owner := map[string]string{}
	var diags []diagnostic.Diagnostic
	for _, app := range slices.Sorted(maps.Keys(docs)) {
		doc := docs[app]
		if doc == nil || doc.T == nil {
			continue
		}
		src := readSource(doc.File)
		for _, key := range pathKeys(doc.T) {
			ops := doc.T.Paths.Value(key).Operations()
			for _, method := range slices.Sorted(maps.Keys(ops)) {
				id := ops[method].OperationID
				first, taken := owner[id]
				ctx := tangine.NewContext()
				ctx.Set("operation", id)
				ctx.Set("owners", owner)
				ctx.Set("app", app)
				ctx.Set("first", first)
				if score, _ := policy.CheckingOAV008(ctx, nil); score <= 0 {
					if !taken {
						owner[id] = app
					}
					continue
				}
				pos := operationIDPos(doc.File, ops[method])
				pos.Col = diagnostic.ByteCol(src, pos.Line, pos.Col)
				diags = append(diags, diagnostic.Diagnostic{
					Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeOperationIDApps,
					Message: fmt.Sprintf("operationId %s (%s %s of app %s) is already declared by app %s", id, method, key, app, first),
					Advice:  "Give the operation a name of its own in this app (operationIds are unique across apps: they name the generated handlers and the features ops)",
				})
			}
		}
	}
	diagnostic.Sort(diags)
	return diags
}
