//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what joinComma — 없음·하나·여럿을 ", "로 잇는다
package hurl

import "testing"

func TestJoinComma(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{nil, ""},
		{[]string{"ms"}, "ms"},
		{[]string{"ms", "s"}, "ms, s"},
		{[]string{"Captures", "", "Asserts"}, "Captures, , Asserts"},
	}
	for _, c := range cases {
		if got := joinComma(c.names); got != c.want {
			t.Errorf("joinComma(%q) = %q, want %q", c.names, got, c.want)
		}
	}
}
