//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-020 — 컴포넌트 계약의 $ref가 같은 app OpenAPI 문서의 components.schemas에 없다
package stoa

import (
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/st-oa/internal/stoa"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// stoav020RefNotInOpenAPI reports every $ref of a component contract that
// names no schema under components.schemas of the OpenAPI document of the
// same app: the generated props type reads that schema.
func stoav020RefNotInOpenAPI(in *input) []finding {
	var out []finding
	for _, cu := range in.Contracts {
		for _, s := range contractRefs(cu.Contract) {
			_, ok := refSchema(in.Docs[cu.App], s.Ref)
			ctx := tangine.NewContext()
			ctx.Set("resolved", ok)
			if score, _ := policy.CheckingSTOAV020(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{
				Pos:     s.Pos,
				Message: filepath.Base(cu.Contract.File) + `: $ref "` + s.Ref + `" names no schema of the OpenAPI document`,
				Advice:  "Name a schema under components.schemas of this app's OpenAPI document, or add the schema there.",
			})
		}
	}
	return out
}
