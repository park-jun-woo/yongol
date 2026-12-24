//ff:func feature=style type=test control=iteration dimension=1
//ff:what 규칙 표 — 규칙 코드가 모두 <CS><V|L>-<세 자리> 꼴이고 수준(코드 글자)과 맞으며 겹치지 않는다(diagnostic.CheckCode)
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRules(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range rules {
		level, _ := diagnostic.CodeLevel(r.ID)
		if err := diagnostic.CheckCode(r.ID, level); err != nil || seen[r.ID] || r.Detect == nil {
			t.Errorf("rule %s: err %v, duplicate %v, detect nil %v", r.ID, err, seen[r.ID], r.Detect == nil)
		}
		seen[r.ID] = true
	}
	if len(rules) != 14 {
		t.Errorf("%d rules, want 14", len(rules))
	}
}
