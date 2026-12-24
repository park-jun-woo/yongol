//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what dedupeQueries — 앞서 나온 이름의 쿼리를 빼고 중복 진단을 낸다
package postgres

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// dedupeQueries keeps the first query of each name and reports the rest.
func dedupeQueries(queries []schema.Query) ([]schema.Query, []diagnostic.Diagnostic) {
	first := map[string]diagnostic.Pos{}
	var out []schema.Query
	var diags []diagnostic.Diagnostic
	for _, q := range queries {
		ctx := tangine.NewContext()
		ctx.Set("names", first)
		ctx.Set("name", q.Name)
		if score, _ := policy.CheckingMOV001(ctx, nil); score > 0 {
			p := first[q.Name]
			diags = append(diags, newDiagnostic(q.Pos, schema.CodeQueryDuplicate, fmt.Sprintf("query %s is already defined at %s:%d:%d", q.Name, p.File, p.Line, p.Col)))
			continue
		}
		first[q.Name] = q.Pos
		out = append(out, q)
	}
	return out, diags
}
