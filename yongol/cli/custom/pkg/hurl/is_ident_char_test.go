//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isIdentChar — 글자·숫자·_·-는 이름 글자, 점·쌍점·중괄호·공백은 아님
package hurl

import "testing"

func TestIsIdentChar(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{'a', true},
		{'9', true},
		{'é', true},
		{'_', true},
		{'-', true},
		{'.', false},
		{':', false},
		{'}', false},
		{' ', false},
	}
	for _, c := range cases {
		if got := isIdentChar(c.c); got != c.want {
			t.Errorf("isIdentChar(%q) = %t, want %t", c.c, got, c.want)
		}
	}
}
