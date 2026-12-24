//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-003 — 어떤 op data에도 나오지 않는 테이블은 lint
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft23UnusedTable finds a table no op touches. It may be written by a
// batch job or exist only as a relation end, so this is advice only; its
// definition is still locked through the whole-file hash (FTV-023).
func ft23UnusedTable(doc *Document) []finding {
	var out []finding
	used := usedTables(doc)
	for _, key := range sortedKeys(doc.Tables) {
		if featureVerdict(policy.CheckingFTL003, map[string]any{"used": used[key]}) {
			out = append(out, finding{Path: "tables." + key, Message: fmt.Sprintf("table %q is not in the data of any op", key), Advice: "Add it to the data of the ops that touch it, or drop it from tables"})
		}
	}
	return out
}
