//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what nonRecoverable — 성공은 그대로, 회복 가능 실패도 위치·문구를 지킨 채 회복 불가로
package hurl

import "testing"

func TestNonRecoverable(t *testing.T) {
	lit := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return s, literal(r, s) }
	}
	rec := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return recoverable(r, lit(s)) }
	}
	cases := []struct {
		in   string
		f    parseFn[string]
		want string
		err  string
		idx  int
	}{
		{"ab", rec("ab"), "ab", "", 2},
		{"ab", rec("ax"), "ax", "1:1 fatal Parsing literal: expecting 'ax'", 2},
		{"ab", lit("b"), "b", "1:1 fatal Parsing literal: expecting 'b'", 1},
		{"", rec("a"), "a", "1:1 fatal Parsing literal: expecting 'a'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := nonRecoverable(r, c.f)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("nonRecoverable on %q = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
