//ff:func feature=style type=test control=iteration dimension=1
//ff:what quoteOr — 빈 글은 (none), 나머지는 Go 따옴표로 감싸는지 본다
package style

import "testing"

func TestQuoteOr(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "(none)"},
		{".a .b", `".a .b"`},
		{`say "x"`, `"say \"x\""`},
	}
	for _, tc := range cases {
		if got := quoteOr(tc.in); got != tc.want {
			t.Errorf("quoteOr(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
