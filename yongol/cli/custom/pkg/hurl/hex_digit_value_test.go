//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what hexDigitValue — 0-9, a-f, A-F의 값과 경계 밖 글자(/ : ` g @ G)의 -1
package hurl

import "testing"

func TestHexDigitValue(t *testing.T) {
	cases := []struct {
		c    rune
		want int
	}{
		{'0', 0}, {'9', 9}, {'a', 10}, {'f', 15}, {'A', 10}, {'F', 15},
		{'/', -1}, {':', -1}, {'`', -1}, {'g', -1}, {'@', -1}, {'G', -1}, {'é', -1},
	}
	for _, c := range cases {
		if got := hexDigitValue(c.c); got != c.want {
			t.Errorf("hexDigitValue(%q) = %d, want %d", c.c, got, c.want)
		}
	}
}
