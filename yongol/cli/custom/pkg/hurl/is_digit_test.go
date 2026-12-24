//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isDigit — ASCII 0-9만 참(경계 '/'·':', 글자, 아라비아 숫자는 거짓)
package hurl

import "testing"

func TestIsDigit(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'0', true},
		{'5', true},
		{'9', true},
		{'/', false},
		{':', false},
		{'a', false},
		{'٣', false},
	}
	for _, c := range cases {
		if got := isDigit(c.c); got != c.want {
			t.Errorf("isDigit(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
