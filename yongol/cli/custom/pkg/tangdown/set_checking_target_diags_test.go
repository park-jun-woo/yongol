//go:build ignore

// 지울 파일: YGV-030 은퇴(판정 대상 사안은 tangdown 패키지 검사가 TGV-009·TGV-028로 알린다, 2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-030 — 판정 대상 자원 문서가 없거나 사안이 없으면 진단, 자원 문서 아닌 별칭·있는 사안은 통과
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetCheckingTargetDiags(t *testing.T) {
	flow := mustDoc(t, "services/feat/Op.md", KindFlow, infraChecker())
	alone := &Set{Docs: []*Document{flow}}
	got := alone.checkingTargetDiags()
	if infraCodes(got) != "21:"+CodeCheckingTarget+" 22:"+CodeCheckingTarget {
		t.Fatalf("no resource document = %v", got)
	}
	if got[0].Message != `check "읽기": resource document "things" does not exist` || got[0].Advice == "" || got[0].Phase != diagnostic.PhaseValidate || got[0].Level != diagnostic.LevelCheck || got[0].Col != 3 {
		t.Errorf("missing document diag = %+v", got[0])
	}
	things := mustDoc(t, "services/things.md", KindResource, infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n"))
	both := &Set{Docs: []*Document{flow, things}}
	got = both.checkingTargetDiags()
	if infraCodes(got) != "22:"+CodeCheckingTarget || got[0].Message != `check "쓰기": resource document "things" has no case "쓰기 권한"` || got[0].File != "services/feat/Op.md" {
		t.Errorf("missing case = %v", got)
	}
}
