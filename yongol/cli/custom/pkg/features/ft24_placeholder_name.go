//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-004 — 테이블 표시 이름이 테이블 키와 같으면 lint(임시 이름, 사람에게 보일 이름이 아니다)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft24PlaceholderName finds a table whose display name is its key. That
// is what a conversion from the legacy format fills in; the GUI would show
// the DDL name the design keeps away from people.
func ft24PlaceholderName(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		if featureVerdict(policy.CheckingFTL004, map[string]any{"name": doc.Tables[key].Name, "key": key}) {
			out = append(out, finding{Path: "tables." + key + ".name", Message: fmt.Sprintf("table %q shows its DDL name as its display name", key), Advice: "Write the name people see, e.g. 판매글 for posts"})
		}
	}
	return out
}
