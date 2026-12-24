//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTL-005 — GET op가 data에 C·U·D를 적으면 lint(안전한 메서드가 데이터를 바꾼다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft25GetWrites finds a GET op that declares C, U or D on a table. GET is
// meant to be safe; a write is either a slip in data or a real side effect
// (a view counter) worth a second look.
func ft25GetWrites(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		path, routed := doc.PathAt(r.Op, DoorHTTP)
		method, _, _ := SplitPath(path)
		for _, table := range sortedKeys(r.Op.Data) {
			if featureVerdict(policy.CheckingFTL005, map[string]any{
				"crud":    string(r.Op.Data[table]),
				"openCLI": !routed,
				"method":  method,
			}) {
				out = append(out, finding{Path: r.Path + ".data." + table, Message: fmt.Sprintf("GET op %q writes table %q (%s)", r.Op.OperationID, table, r.Op.Data[table]), Advice: "Use a non-GET method for an op that changes data, or keep only R"})
			}
		}
	}
	return out
}
