//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what backtickTemplate — `...` 템플릿(자리표시자, \` 이스케이프, 여는 ` 없음은 회복 가능, 줄바꿈·닫히지 않은 {{는 회복 불가)
package hurl

import (
	"fmt"
	"testing"
)

func TestBacktickTemplate(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"`a{{x}}b`!", `1:1 ["a" {{x@1:5}} "b"]`, "", 9},
		{"`a\"\\`b`", "1:1 [\"a\\\"`b\"]", "", 7},
		{"``", "1:1 []", "", 2},
		{"x`", "0:0 []", "1:1 recoverable Parsing literal: expecting '`'", 0},
		{"`ab\ncd`", "0:0 []", "1:4 fatal Parsing literal: expecting '`'", 4},
		{"`{{x`", "1:1 []", "1:5 fatal Parsing literal: expecting '}}'", 5},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := backtickTemplate(r)
		got := fmt.Sprintf("%d:%d %s", tpl.Line, tpl.Col, g3DescribeParts(tpl.Parts))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("backtickTemplate(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
