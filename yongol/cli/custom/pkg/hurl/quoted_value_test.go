//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what quotedValue — "..." 템플릿을 문자열 Value로(이스케이프·자리표시자), 여는 " 없음은 회복 가능, 닫는 " 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestQuotedValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{`"a\"b{{ x }}" tail`, "1:1 string \"a\\\"b{{x}}\"", 13},
		{`""`, "1:1 string \"\"", 2},
		{"\"é\"", "1:1 string \"é\"", 3},
		{"x\"a\"", "1:1 recoverable Parsing literal: expecting '\"'", 0},
		{`"abc`, "1:5 fatal Parsing literal: expecting '\"'", 4},
		{`"a\q"`, "1:4 fatal Parsing escape character: the escaping sequence is not valid", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := quotedValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Template.String())
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("quotedValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
