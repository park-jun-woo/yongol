//ff:func feature=tangdown type=test control=sequence
//ff:what Set.readKeys — 디렉터리마다 읽는 키가 모이고, 자원 문서가 읽은 키만 참, 파싱 실패 문서는 건너뛴다
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestSetReadKeys(t *testing.T) {
	flow := mustDoc(t, "services/a/Op.md", KindFlow, flowDoc("Op", "## tangdown:업무\n- `Op` 를 한다면\n  1. {v: 맥락[\"posts\"]} 로 `외부`.`Run` 한다\n"))
	res := mustDoc(t, "services/workflows.md", KindResource, "# w\n\n## tangdown:주제\n- 이 문서는 `services` 의 `workflows` 이다\n\n## tangdown:참조\n- `외부` 는 `pkg/ext` 에서 참조한다\n\n"+
		"## tangdown:규칙\n- `있음` 은 {value: 맥락[\"workflows\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `읽기 권한` 의 경우에\n  1. `있음` 은 일반 규칙이다\n")
	s := &Set{Docs: []*Document{{Path: "services/x/Broken.md", Kind: KindFlow}, flow, res}}
	byDir, resource := s.readKeys()
	if !byDir[filepath.FromSlash("services/a")]["posts"] || !byDir["services"]["workflows"] || byDir[filepath.FromSlash("services/x")] != nil {
		t.Errorf("byDir = %v", byDir)
	}
	if resource["posts"] || !resource["workflows"] || len(resource) != 2 {
		t.Errorf("resource = %v", resource)
	}
}
