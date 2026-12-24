//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what ruleClean — 규칙 하나가 testdata 정상 예제 모두에서 0건인지 본다
package tangdown

import "testing"

// ruleClean fails the test when detect reports anything on a clean
// example document.
func ruleClean(t *testing.T, detect func(*Document) []finding) {
	t.Helper()
	for _, d := range ruleExamples(t) {
		if got := detect(d); len(got) != 0 {
			t.Errorf("%s: want no findings, got %+v", d.Path, got)
		}
	}
}
