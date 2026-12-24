//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTL-002 — B belongs_to A인데 A has_many B가 없으면 lint(일대일일 수도 있다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft22BelongsToPair finds a belongs_to with no matching has_many on the
// parent. Unlike FTV-011 this can be deliberate (a one-to-one relation, or a
// parent that never lists its children), so it is advice only. An
// undefined parent is FTV-010's finding and skipped.
func ft22BelongsToPair(doc *Document) []finding {
	var out []finding
	for _, child := range sortedKeys(doc.Tables) {
		for i, parent := range doc.Tables[child].BelongsTo {
			p, ok := doc.Tables[parent]
			if featureVerdict(policy.CheckingFTL002, map[string]any{"child": child, "parentFound": ok, "hasMany": p.HasMany}) {
				out = append(out, finding{Path: fmt.Sprintf("tables.%s.belongs_to[%d]", child, i), Message: fmt.Sprintf("table %q belongs_to %q, but %q does not has_many %q", child, parent, parent, child), Advice: fmt.Sprintf("Add %q to the has_many of %q unless the relation is one-to-one", child, parent)})
			}
		}
	}
	return out
}
