//ff:func feature=features type=util control=iteration dimension=1
//ff:what undefinedRefs — 관계 목록의 대상 테이블 중 tables에 없는 것마다 발견을 만든다
package features

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// undefinedRefs reports every non-empty item of the relation list at path
// (owned by table owner) that is not a key of doc.Tables.
func undefinedRefs(doc *Document, owner, path string, items []string) []finding {
	var out []finding
	tableExists := keyPresent(doc.Tables)
	judge := policy.CheckingFTV009
	if strings.HasSuffix(path, ".belongs_to") {
		judge = policy.CheckingFTV010
	}
	for i, target := range items {
		if !featureVerdict(judge, map[string]any{"tableFound": tableExists(target), "target": target}) {
			continue
		}
		out = append(out, finding{Path: fmt.Sprintf("%s[%d]", path, i), Message: fmt.Sprintf("table %q refers to %q, which is not in tables", owner, target), Advice: fmt.Sprintf("Add %q to tables or remove the reference", target)})
	}
	return out
}
