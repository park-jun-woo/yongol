//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what quoteText — 큰따옴표로 감싸고 따옴표·역슬래시·제어 문자는 이스케이프, 출력 가능한 다바이트 글자는 그대로
package hurl

import "testing"

func TestQuoteText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", `""`},
		{"abc", `"abc"`},
		{`a"b`, `"a\"b"`},
		{`a\b`, `"a\\b"`},
		{"a\nb\tc", `"a\nb\tc"`},
		{"é한", `"é한"`},
		{"\x00", `"\x00"`},
	}
	for _, c := range cases {
		if got := quoteText(c.in); got != c.want {
			t.Errorf("quoteText(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}
