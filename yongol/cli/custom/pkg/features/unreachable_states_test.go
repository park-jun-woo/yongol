//ff:func feature=features type=test control=sequence
//ff:what unreachableStates — 상태 순서로 시작 상태에서 닿지 않는 상태를 찾고(시작 상태 이름을 메시지에), 이름이 빈 상태는 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestUnreachableStates(t *testing.T) {
	tb := Table{States: []State{{Name: "pending", Next: []string{"resolved"}}, {Name: "resolved"}, {Name: "dismissed"}, {Name: ""}, {Name: "archived", Next: []string{"pending"}}}}
	got := unreachableStates("reports", tb)
	expectFindings(t, got, "tables.reports.states.dismissed", "tables.reports.states.archived")
	if !strings.Contains(got[0].Message, `table "reports": state "dismissed" cannot be reached from the initial state "pending"`) {
		t.Errorf("message: %s", got[0].Message)
	}
	expectFindings(t, unreachableStates("x", Table{}))
}
