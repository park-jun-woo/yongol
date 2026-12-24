//ff:func feature=features type=test control=sequence
//ff:what selfTransitions — 상태 순서로 자기 자신을 다음 상태로 적은 곳을 찾고, 이름이 빈 상태의 빈 항목은 FTV-008 몫으로 건너뛴다
package features

import (
	"strings"
	"testing"
)

func TestSelfTransitions(t *testing.T) {
	tb := Table{States: []State{{Name: "draft", Next: []string{"active"}}, {Name: "active", Next: []string{"paused", "active"}}, {Name: "", Next: []string{""}}, {Name: "paused", Next: []string{"active"}}}}
	got := selfTransitions("workflows", tb)
	expectFindings(t, got, "tables.workflows.states.active[1]")
	if !strings.Contains(got[0].Message, `table "workflows": state "active" lists itself`) || !strings.Contains(got[0].Advice, "TANGDOWN") {
		t.Errorf("finding: %+v", got[0])
	}
	expectFindings(t, selfTransitions("x", Table{}))
}
