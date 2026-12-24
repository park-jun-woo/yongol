//ff:func feature=features type=test control=iteration dimension=1
//ff:what rules — 규칙 표: ID는 유일하고 codes.yaml의 살아 있는 FTV·FTL 코드이며 탐지 함수가 있다
package features

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRules(t *testing.T) {
	infos := CodeInfos()
	seen := map[string]bool{}
	for _, r := range rules {
		known := slices.ContainsFunc(infos, func(c diagnostic.CodeInfo) bool { return c.Code == r.ID && !c.Retired })
		if seen[r.ID] || !known || r.ID[2] == 'P' || r.Findings == nil {
			t.Errorf("rule %s: seen %v, in codes.yaml %v", r.ID, seen[r.ID], known)
		}
		seen[r.ID] = true
	}
}
