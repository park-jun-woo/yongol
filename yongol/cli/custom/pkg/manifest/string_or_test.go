//ff:func feature=manifest type=test control=sequence
//ff:what stringOr — 빈 문자열이면 기본값
package manifest

import "testing"

func TestStringOr(t *testing.T) {
	if stringOr("", "d") != "d" {
		t.Error("empty must return the default")
	}
	if stringOr("x", "d") != "x" {
		t.Error("non-empty must win")
	}
}
