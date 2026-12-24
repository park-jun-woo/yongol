//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what backtickValue — `...` 한 줄 템플릿을 문자열 Value로, 여는 ` 없음은 회복 가능, 줄바꿈·끝에서 닫히지 않으면 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestBacktickValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"`a\\`b{{x}}` tail", "1:1 string \"a`b{{x}}\"", 11},
		{"``", "1:1 string \"\"", 2},
		{"x`a`", "1:1 recoverable Parsing literal: expecting '`'", 0},
		{"`abc", "1:5 fatal Parsing literal: expecting '`'", 4},
		{"`ab\ncd`", "1:4 fatal Parsing literal: expecting '`'", 4},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := backtickValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Template.String())
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("backtickValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
