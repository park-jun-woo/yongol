//ff:func feature=tangdown type=test control=sequence
//ff:what Set.caseIndex — 자원 사안은 .. 패키지, 흐름 사안은 그 폴더 패키지로 색인하고 파싱 못 한 문서는 건너뛴다
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestSetCaseIndex(t *testing.T) {
	s := reachSet(t)
	s.Docs = append(s.Docs, &Document{Path: "services/broken.md", Kind: KindResource})
	index := s.caseIndex()
	r, okR := index[caseKey("services", "끝낼 수 있음")]
	f, okF := index[caseKey(filepath.FromSlash("services/contract"), "입주 가능")]
	_, okX := index[caseKey(filepath.FromSlash("services/other"), "입주 가능")]
	if len(index) != 5 || !okR || r.Doc.Path != "services/contracts.md" || !okF || f.Doc.Path != "services/contract/cases.md" || okX {
		t.Errorf("caseIndex = %v", index)
	}
}
