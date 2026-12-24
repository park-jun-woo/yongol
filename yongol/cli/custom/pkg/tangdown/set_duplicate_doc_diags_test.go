//ff:func feature=tangdown type=test control=sequence
//ff:what YGV-031 — 같은 종류·주제의 두 번째 문서마다 진단, 종류가 다르거나 파싱 실패 문서는 통과
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSetDuplicateDocDiags(t *testing.T) {
	src := infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n")
	s := &Set{Docs: []*Document{
		{Path: "services/x/Op.md", Kind: KindFlow},
		mustDoc(t, "services/a/Op.md", KindFlow, src),
		mustDoc(t, "services/a/Other.md", KindFlow, src), // same package: tangdown's TGV-031
		mustDoc(t, "services/Op.md", KindResource, src),
		mustDoc(t, "services/b/Op.md", KindFlow, src),
		mustDoc(t, "services/c/Op.md", KindFlow, src),
	}}
	got := s.duplicateDocDiags()
	if infraCodes(got) != "4:"+CodeDuplicateDoc+" 4:"+CodeDuplicateDoc {
		t.Fatalf("diags = %v", got)
	}
	if got[0].Pos != (diagnostic.Pos{File: "services/b/Op.md", Line: 4, Col: 25}) || got[0].End != (diagnostic.Pos{Line: 4, Col: 29}) || got[0].Message != `flow subject "Op" is already used by services/a/Op.md` || got[0].Advice == "" || got[0].Level != diagnostic.LevelCheck {
		t.Errorf("first duplicate = %+v", got[0])
	}
	if got[1].File != "services/c/Op.md" || got[1].Message != `flow subject "Op" is already used by services/a/Op.md` {
		t.Errorf("second duplicate = %+v", got[1])
	}
}
