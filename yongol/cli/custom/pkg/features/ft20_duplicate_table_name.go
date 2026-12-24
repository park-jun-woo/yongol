//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-017 — 두 테이블이 같은 표시 이름을 쓰면 check(GUI에서 구별할 수 없다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft20DuplicateTableName finds two tables with one display name. People
// see only the name, never the table key, so the two would look like one
// table to the approver. Tables are visited in key order; the later one
// is reported.
func ft20DuplicateTableName(doc *Document) []finding {
	var out []finding
	seen := map[string]string{} // display name → first table key
	declared := keyPresent(seen)
	for _, key := range sortedKeys(doc.Tables) {
		name := doc.Tables[key].Name
		if featureVerdict(policy.CheckingFTV017, map[string]any{"name": name, "seen": declared(name)}) {
			first := seen[name]
			out = append(out, finding{Path: "tables." + key + ".name", Message: fmt.Sprintf("display name %q is also used by table %q", name, first), Advice: "Give each table a name people can tell apart"})
			continue
		}
		seen[name] = key
	}
	return out
}
