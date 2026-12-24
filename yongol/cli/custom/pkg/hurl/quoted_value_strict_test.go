//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what quotedValueStrict — "..." 템플릿을 읽고, 여는 " 없음까지 모든 실패가 회복 불가인지
package hurl

import (
	"fmt"
	"testing"
)

func TestQuotedValueStrict(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{`"$.name" tail`, "1:1 string \"$.name\"", 8},
		{`"{{h}}"`, "1:1 string \"{{h}}\"", 7},
		{"x", "1:1 fatal Parsing literal: expecting '\"'", 0},
		{"", "1:1 fatal Parsing literal: expecting '\"'", 0},
		{`"abc`, "1:5 fatal Parsing literal: expecting '\"'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := quotedValueStrict(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Template.String())
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("quotedValueStrict(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
