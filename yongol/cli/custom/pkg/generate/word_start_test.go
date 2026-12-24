//ff:func feature=generate type=test control=iteration dimension=1
//ff:what wordStart 시험 — 처음, 구분자 뒤, 소문자·숫자 뒤, 약어 끝, 약어 안
package generate

import "testing"

func TestWordStart(t *testing.T) {
	rs := []rune("aB_C2DEFg")
	for i, want := range map[int]bool{0: false, 1: true, 3: false, 5: true, 6: false, 7: true} {
		if got := wordStart(rs, i); got != want {
			t.Errorf("wordStart(%q, %d) = %v, want %v", string(rs), i, got, want)
		}
	}
	if wordStart([]rune("AB"), 1) {
		t.Error("acronym end at the last letter: want false")
	}
}
