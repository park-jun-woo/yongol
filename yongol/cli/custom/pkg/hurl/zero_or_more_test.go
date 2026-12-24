//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what zeroOrMore — 빈 글, 글 끝까지 반복, 회복 가능 실패에서 되돌리고 멈춤, 회복 불가 실패는 모은 것과 함께 오류
package hurl

import (
	"slices"
	"testing"
)

func TestZeroOrMore(t *testing.T) {
	lit := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return s, literal(r, s) }
	}
	rec := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return recoverable(r, lit(s)) }
	}
	cases := []struct {
		name string
		in   string
		f    parseFn[string]
		want []string
		err  string
		idx  int
	}{
		{"empty text", "", rec("ab"), nil, "", 0},
		{"until end", "abab", rec("ab"), []string{"ab", "ab"}, "", 4},
		{"stops at recoverable failure", "abax", rec("ab"), []string{"ab"}, "", 2},
		{"none before recoverable failure", "x", rec("ab"), nil, "", 0},
		{"fatal failure", "ab\nax", lit("ab\n"), []string{"ab\n"}, "2:1 fatal Parsing literal: expecting 'ab\n'", 5},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := zeroOrMore(r, c.f)
		if !slices.Equal(got, c.want) || (got == nil) != (c.want == nil) || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("%s: zeroOrMore = %q, %q, idx %d; want %q, %q, idx %d", c.name, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
