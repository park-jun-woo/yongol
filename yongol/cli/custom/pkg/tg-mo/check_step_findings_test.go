//ff:func feature=tgmo type=test-helper control=iteration dimension=1
//ff:what checkStepFindings — 흐름 문서 GetPost의 단계마다(12번 줄부터) 진단이 기대 메시지 조각을 담는지, 기대가 빈 값이면 진단이 없는지
package tgmo

import (
	"strings"
	"testing"
)

// checkStepFindings checks the findings all of services/post/GetPost.md,
// whose flow steps start at line 12: step i has a finding whose message
// holds wants[i], or none when wants[i] is "", and no step has two.
func checkStepFindings(t *testing.T, name string, all []finding, wants []string) {
	t.Helper()
	got := map[int]finding{}
	for _, f := range all {
		if f.Pos.File != "services/post/GetPost.md" {
			t.Errorf("%s: file %s", name, f.Pos.File)
		}
		got[f.Pos.Line] = f
	}
	if len(got) != len(all) {
		t.Errorf("%s: two findings on one step: %+v", name, all)
	}
	for i, want := range wants {
		f, ok := got[12+i]
		if ok != (want != "") || !strings.Contains(f.Message, want) {
			t.Errorf("%s: step %d: got %+v, want %q", name, i+1, f, want)
		}
	}
}
