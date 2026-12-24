//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isKeyStringChar — 글자·숫자·_ - . [ ] @ $는 키 글자, 쌍점·공백·#·중괄호·역빗금·따옴표는 아님
package hurl

import "testing"

func TestIsKeyStringChar(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'a', true},
		{'0', true},
		{'é', true},
		{'_', true},
		{'-', true},
		{'.', true},
		{'[', true},
		{']', true},
		{'@', true},
		{'$', true},
		{':', false},
		{' ', false},
		{'#', false},
		{'{', false},
		{'\\', false},
		{'"', false},
	}
	for _, c := range cases {
		if got := isKeyStringChar(c.c); got != c.want {
			t.Errorf("isKeyStringChar(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
