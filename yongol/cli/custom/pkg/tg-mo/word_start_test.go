//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what wordStart — 처음·구분자 뒤는 아님, 소문자·숫자 뒤나 약어 끝은 낱말 시작
package tgmo

import "testing"

func TestWordStart(t *testing.T) {
	rs := []rune("aB_CDe1F")
	for i, want := range map[int]bool{1: true, 3: false, 4: true, 7: true} {
		if got := wordStart(rs, i); got != want {
			t.Errorf("%d: %v", i, got)
		}
	}
	if wordStart([]rune("A"), 0) {
		t.Error("first")
	}
}
