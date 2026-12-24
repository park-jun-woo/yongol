//go:build ignore

// 지울 파일: tangdown 범용 검사를 문서 하나(validate.Validate·Lint)가 아니라 패키지 검사(registry.DiagnosePackage, Set.packageDiags)로 돌린다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Validate — tangdown Validate 위반은 TGV, Lint 경고는 "warning: " 뗀 TGL, 깨끗하면 없음
package tangdown

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestValidate(t *testing.T) {
	dup := mustDoc(t, "p/Op.md", KindFlow, flowDoc("Op", "## tangdown:규칙\n- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n\n## tangdown:사안\n- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n\n## tangdown:업무\n- `Op` 를 한다면\n  1. `가` 이면 `외부`.`Run` 한다\n"))
	got := Validate(dup)
	if infraCodes(got) != "21:"+CodeTangdownValidate || got[0].Message != `duplicate case name "가" (first declared at line 19)` || got[0].Col != 1 || got[0].Phase != diagnostic.PhaseValidate || got[0].Level != diagnostic.LevelCheck {
		t.Errorf("duplicate case = %+v", got)
	}
	lint := mustDoc(t, "p/Op.md", KindFlow, flowDoc("Op", "## tangdown:규칙\n- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n\n## tangdown:사안\n- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n\n## tangdown:내부\n- `job.done` 발생 시\n  1. `가` 이면 `외부`.`Do` 한다\n"))
	got = Validate(lint)
	if infraCodes(got) != "24:"+CodeTangdownLint || got[0].Col != 3 || got[0].Level != diagnostic.LevelLint || got[0].Phase != diagnostic.PhaseValidate {
		t.Fatalf("unguarded do = %+v", got)
	}
	if strings.HasPrefix(got[0].Message, "warning: ") || !strings.Contains(got[0].Message, "no once guard") {
		t.Errorf("lint message = %q", got[0].Message)
	}
	clean := mustDoc(t, "p/Op.md", KindFlow, infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"))
	if got := Validate(clean); len(got) != 0 {
		t.Errorf("clean = %+v", got)
	}
}
