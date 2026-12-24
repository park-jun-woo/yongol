//ff:func feature=tangdown type=test control=sequence
//ff:what YGL-001 — 아무도 읽지 않는 출력 키마다 lint, 같은 문서·같은 폴더 문서·자원 문서가 읽거나 response면 통과
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetUnreadOutputDiags(t *testing.T) {
	op := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op", "## tangdown:업무\n- `Op` 를 한다면\n"+
		"  1. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락[\"posts\"]} 에 쓴다\n"+ // read by 3
		"  2. {id: 맥락[\"request\"][\"id\"]} 로 `모델`.`LogCreate` 해서 {result: 맥락[\"logs\"]} 에 쓴다\n"+ // 18: nobody reads
		"  3. {payload: {id: 맥락[\"posts\"][\"id\"]}} 로 `외부`.`Run` 해서 {result: 맥락[\"shared\"]} 에 쓴다\n"+ // read by services/a/Other.md
		"  4. {id: 맥락[\"request\"][\"id\"]} 로 `외부`.`Load` 해서 {result: 맥락[\"workflows\"]} 에 쓴다\n"+ // read by a resource document
		"  5. {id: 맥락[\"request\"][\"id\"]} 로 `외부`.`Make` 해서 {result: 맥락[\"response\"]} 에 쓴다\n")) // the handler reads response
	other := mustDoc(t, "services/a/Other.md", KindFlow, flowDoc("Other", "## tangdown:업무\n- `Other` 를 한다면\n"+
		"  1. {v: 맥락[\"shared\"]} 로 `외부`.`Run` 한다\n"))
	far := mustDoc(t, "services/b/Far.md", KindFlow, flowDoc("Far", "## tangdown:업무\n- `Far` 를 한다면\n"+
		"  1. {v: 맥락[\"logs\"]} 로 `외부`.`Run` 한다\n")) // another package: does not count for a/Op
	res := mustDoc(t, "services/workflows.md", KindResource, "# w\n\n## tangdown:주제\n- 이 문서는 `services` 의 `workflows` 이다\n\n## tangdown:참조\n- `외부` 는 `pkg/ext` 에서 참조한다\n\n"+
		"## tangdown:규칙\n- `있음` 은 {value: 맥락[\"workflows\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `읽기 권한` 의 경우에\n  1. `있음` 은 일반 규칙이다\n")
	s := &Set{Docs: []*Document{{Path: "services/x/Broken.md", Kind: KindFlow}, op, other, far, res}}
	got := s.unreadOutputDiags()
	if infraCodes(got) != "18:"+CodeUnreadOutput {
		t.Fatalf("diags = %v", got)
	}
	if got[0].File != "services/a/Op.md" || got[0].Level != diagnostic.LevelLint || got[0].Message != `output result of 모델.LogCreate writes 맥락["logs"], which nothing reads` || got[0].Advice == "" {
		t.Errorf("diag = %+v", got[0])
	}
}
