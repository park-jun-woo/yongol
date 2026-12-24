//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what regexValue — "문자열"·/정규식/ 인자, 둘 다 아니거나 어느 쪽이든 실패하면 그 위치에서 회복 불가 "expecting '\" or /'"
package hurl

import (
	"fmt"
	"testing"
)

func TestRegexValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{`"a{{x}}b" tail`, "1:1 string \"a{{x}}b\"", 9},
		{`/\d+/ tail`, "1:1 regex \"\\\\d+\"", 5},
		{"x", "1:1 fatal Parsing literal: expecting '\" or /'", 0},
		{"", "1:1 fatal Parsing literal: expecting '\" or /'", 0},
		{"/a(/", "1:2 fatal Parsing literal: expecting '\" or /'", 4},
		{`"abc`, "1:5 fatal Parsing literal: expecting '\" or /'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := regexValue(r)
		text := v.Text
		if v.Template != nil {
			text = v.Template.String()
		}
		got := fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, text)
		if err != nil {
			got = describeError(err)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("regexValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
