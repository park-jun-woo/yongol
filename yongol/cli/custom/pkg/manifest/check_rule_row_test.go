//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what checkRuleRow — 규칙 표 한 줄의 일관성(경로 판단 근거, 탐지 함수, 우선순위 대상)
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkRuleRow asserts one rules-table row is consistent: a graph rule has a
// graph reason (exception, priority or lint waiver), a simple rule has none,
// and every supersede target is a graph rule.
func checkRuleRow(t *testing.T, r rule, all map[RuleID]rule) {
	t.Helper()
	needsGraph := len(r.Except) > 0 || len(r.Supersedes) > 0 || r.level() == diagnostic.LevelLint || supersededBy(r.ID) != ""
	if r.Graph != needsGraph || r.Detect == nil || r.Why == "" || r.Invariant == "" {
		t.Errorf("%s: graph=%v needsGraph=%v detect/why/invariant must be set", r.ID, r.Graph, needsGraph)
	}
	for _, target := range r.Supersedes {
		if !all[target].Graph {
			t.Errorf("%s supersedes %s, which is not a graph rule", r.ID, target)
		}
	}
}
