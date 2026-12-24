//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-015 — tables 키(DDL 테이블 이름)가 snake_case가 아니면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft18TableKeyFormat finds a table key that is not snake_case. The key is
// the DDL table name and appears in key paths and in the lock, so it is
// kept to [a-z][a-z0-9_]*.
func ft18TableKeyFormat(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		if featureVerdict(policy.CheckingFTV015, map[string]any{"key": key}) {
			out = append(out, finding{Path: "tables." + key, Message: fmt.Sprintf("table %q must be a snake_case DDL table name", key), Advice: "Use the DDL table name, e.g. post_images"})
		}
	}
	return out
}
