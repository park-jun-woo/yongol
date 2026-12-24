//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-007 — 상태가 하나뿐이면 lint(값이 바뀌지 않는 상태 열)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft29SingleState finds a table that declares exactly one state: its
// status never changes, so either states are unfinished or the table is
// not stateful.
func ft29SingleState(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		if featureVerdict(policy.CheckingFTL007, map[string]any{"stateCount": len(doc.Tables[key].States)}) {
			out = append(out, finding{Path: "tables." + key + ".states", Message: fmt.Sprintf("table %q declares a single state, so its status never changes", key), Advice: "Add the states it moves to, or remove states"})
		}
	}
	return out
}
