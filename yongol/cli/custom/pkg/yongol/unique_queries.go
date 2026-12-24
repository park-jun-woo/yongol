//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what uniqueQueries — 앞선 DB가 이미 쓴 이름의 쿼리를 빼고 MOV-001을 더한다(쿼리 이름은 모든 DB를 통틀어 유일)
package yongol

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// uniqueQueries keeps the queries of one database whose name no earlier
// database used (seen: name → position of the first query, updated) and
// adds MOV-001 to diags for each dropped one. Names repeated inside the
// database itself were already reported by postgres.ParseQueryDir.
func uniqueQueries(queries []schema.Query, diags []diagnostic.Diagnostic, seen map[string]diagnostic.Pos) ([]schema.Query, []diagnostic.Diagnostic) {
	var out []schema.Query
	for _, q := range queries {
		ctx := tangine.NewContext()
		ctx.Set("names", seen)
		ctx.Set("name", q.Name)
		if score, _ := policy.CheckingMOV001(ctx, nil); score > 0 {
			p := seen[q.Name]
			diags = append(diags, diagnostic.Diagnostic{Pos: q.Pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: schema.CodeQueryDuplicate,
				Message: fmt.Sprintf("query %s is already defined at %s:%d:%d (query names are unique across all databases)", q.Name, p.File, p.Line, p.Col)})
			continue
		}
		seen[q.Name] = q.Pos
		out = append(out, q)
	}
	return out, diags
}
