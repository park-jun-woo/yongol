//ff:func feature=tangdown type=test control=sequence
//ff:what Set.docsByPath — 문서마다(파싱 실패 포함) 경로 → 문서
package tangdown

import "testing"

func TestSetDocsByPath(t *testing.T) {
	a, b := &Document{Path: "services/a.md"}, bindDoc(KindFlow, "Op")
	got := (&Set{Docs: []*Document{a, b}}).docsByPath()
	if len(got) != 2 || got["services/a.md"] != a || got["services/x.md"] != b {
		t.Errorf("docsByPath = %v", got)
	}
}
