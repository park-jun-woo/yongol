//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isOptionNameChar — 옵션 이름 글자 판정(ASCII 글자·숫자, - . _ 와 범위 바로 밖 글자, 다바이트 글자)
package hurl

import "testing"

func TestIsOptionNameChar(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'a', true},
		{'z', true},
		{'A', true},
		{'Z', true},
		{'0', true},
		{'9', true},
		{'-', true},
		{'.', true},
		{'_', true},
		{'`', false},
		{'{', false},
		{'@', false},
		{'[', false},
		{':', false},
		{' ', false},
		{'é', false},
	}
	for _, c := range cases {
		if got := isOptionNameChar(c.c); got != c.want {
			t.Errorf("isOptionNameChar(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
