//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what isJSONWhitespace — 공백·탭·\n·\r만 JSON 공백이고 \f·\v·글자·NBSP는 아님
package hurl

import "testing"

func TestIsJSONWhitespace(t *testing.T) {
	cases := []struct {
		c    rune
		want bool
	}{
		{' ', true},
		{'\t', true},
		{'\n', true},
		{'\r', true},
		{'\f', false},
		{'\v', false},
		{'x', false},
		{' ', false},
	}
	for _, c := range cases {
		if got := isJSONWhitespace(c.c); got != c.want {
			t.Errorf("isJSONWhitespace(%q) = %v, want %v", c.c, got, c.want)
		}
	}
}
