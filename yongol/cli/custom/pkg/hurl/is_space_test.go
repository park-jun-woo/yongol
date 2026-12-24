//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isSpace — 공백·탭만 참, 줄바꿈·\r·보통 글자·NBSP는 거짓
package hurl

import "testing"

func TestIsSpace(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{' ', true},
		{'\t', true},
		{'\n', false},
		{'\r', false},
		{'a', false},
		{' ', false},
		{0, false},
	}
	for _, c := range cases {
		if got := isSpace(c.c); got != c.want {
			t.Errorf("isSpace(%q) = %v, want %v", c.c, got, c.want)
		}
	}
}
