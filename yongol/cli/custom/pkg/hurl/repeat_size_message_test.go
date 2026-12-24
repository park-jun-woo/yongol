//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what repeatSizeMessage — 1000 초과는 "", 거꾸로 된 범위는 범위 오류, u32를 넘는 수는 "decimal literal invalid"
package hurl

import "testing"

func TestRepeatSizeMessage(t *testing.T) {
	cases := []struct{ expr, want string }{
		{"{1001}", ""},
		{"{2,1001}", ""},
		{"{1001,}", ""},
		{"{ 5 , 7 }", ""},
		{"{2,1}", "invalid repetition count range, the start must be <= the end"},
		{"{4294967296}", "decimal literal invalid"},
		{"{1,4294967296}", "decimal literal invalid"},
	}
	for _, c := range cases {
		if got := repeatSizeMessage(c.expr); got != c.want {
			t.Errorf("repeatSizeMessage(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
