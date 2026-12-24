//ff:func feature=tangdown type=test control=sequence
//ff:what YGL-006 — 어느 op·처리기도 판정하지 않는 전이 밖의 자원 사안만 그 사안 위치에 lint(전이 사안은 YGL-004 몫)
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetUnusedCaseDiags(t *testing.T) {
	s := reachSet(t)
	resource := ruleResourceDoc("members", "## tangdown:참조\n- `policy` 는 `tangstd/policy` 에서 참조한다\n\n"+
		"## tangdown:규칙\n"+
		"- `관리자` 는 {user: 맥락[\"current-claim\"], user-role: 맥락[\"current-claim\"][\"role\"], role: \"admin\"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다\n\n"+
		"## tangdown:사안\n"+
		"- `회원 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n")
	s.Docs = append(s.Docs, mustDoc(t, "services/members.md", KindResource, resource))
	got := s.unusedCaseDiags()
	if len(got) != 1 || got[0].Code != CodeUnusedCase || got[0].Level != diagnostic.LevelLint || got[0].Pos.File != "services/members.md" || got[0].Message != `case "회원 권한" of resource document "members" is judged by no operation or handler document` {
		t.Errorf("got %v", got)
	}
}
