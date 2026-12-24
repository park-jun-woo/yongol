//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-011 — A has_many B인데 B belongs_to A가 없으면 check(한쪽만 적은 관계는 모순)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft12HasManyPair finds a has_many with no matching belongs_to on the
// child. A one-to-many relation lives in the child's foreign key, so the
// child belongs to the parent by definition; one side without the other
// contradicts itself. An undefined child is FTV-009's finding and skipped.
func ft12HasManyPair(doc *Document) []finding {
	var out []finding
	for _, parent := range sortedKeys(doc.Tables) {
		for i, child := range doc.Tables[parent].HasMany {
			c, ok := doc.Tables[child]
			if featureVerdict(policy.CheckingFTV011, map[string]any{"childFound": ok, "parent": parent, "belongsTo": c.BelongsTo}) {
				out = append(out, finding{Path: fmt.Sprintf("tables.%s.has_many[%d]", parent, i), Message: fmt.Sprintf("table %q has_many %q, but %q does not belongs_to %q", parent, child, child, parent), Advice: fmt.Sprintf("Add %q to the belongs_to of %q, or drop the has_many", parent, child)})
			}
		}
	}
	return out
}
