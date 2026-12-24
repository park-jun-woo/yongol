//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isBase64Char — A-Z a-z 0-9 + / 는 참, 경계 밖 글자(@ [ ` { = - 공백)는 거짓
package hurl

import "testing"

func TestIsBase64Char(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'A', true}, {'Z', true}, {'a', true}, {'z', true}, {'0', true}, {'9', true}, {'+', true}, {'/', true},
		{'@', false}, {'[', false}, {'`', false}, {'{', false}, {'=', false}, {'-', false}, {' ', false},
	}
	for _, c := range cases {
		if got := isBase64Char(c.c); got != c.want {
			t.Errorf("isBase64Char(%q) = %v, want %v", c.c, got, c.want)
		}
	}
}
