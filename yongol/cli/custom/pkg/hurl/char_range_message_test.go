//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what charRangeMessage — \p{..}·\P{..}와 집합 연산(--, &&, ~~)은 "", 거꾸로 된 범위는 Rust 문구
package hurl

import "testing"

func TestCharRangeMessage(t *testing.T) {
	cases := []struct{ expr, want string }{
		{`\p{Letter}`, ""},
		{`\P{Letter}`, ""},
		{"a--", ""},
		{"a&&b", ""},
		{"a~~b", ""},
		{"z-a", "invalid character class range, the start must be <= the end"},
	}
	for _, c := range cases {
		if got := charRangeMessage(c.expr); got != c.want {
			t.Errorf("charRangeMessage(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
