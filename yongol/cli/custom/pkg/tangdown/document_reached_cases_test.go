//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.reachedCases — do 조건에서 자원 공유 사안을 거쳐 전이로, 같은 패키지 사안 문서를 거쳐 전이로 이어지고, 다른 패키지 이름은 닿지 않는다
package tangdown

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestDocumentReachedCases(t *testing.T) {
	s := reachSet(t)
	index := s.caseIndex()
	want := map[string]string{
		"services/contract/Close.md":  "contracted → ended,끝낼 수 있음",
		"services/contract/Occupy.md": "contracted → occupied",
		"services/contract/cases.md":  "contracted → occupied",
		"services/other/Stray.md":     "",
	}
	for _, d := range s.Docs {
		w, ok := want[d.Path]
		if !ok {
			continue
		}
		names := map[string]bool{}
		for k := range d.reachedCases(index) {
			_, name, _ := strings.Cut(k, "\x00")
			names[name] = true
		}
		if got := strings.Join(slices.Sorted(maps.Keys(names)), ","); got != w {
			t.Errorf("%s reaches %q, want %q", d.Path, got, w)
		}
	}
}
