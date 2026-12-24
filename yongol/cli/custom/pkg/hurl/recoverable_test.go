//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what recoverable — 성공은 그대로, 실패는 위치·문구를 지킨 채 회복 가능으로(커서는 되돌리지 않는다)
package hurl

import "testing"

func TestRecoverable(t *testing.T) {
	lit := func(s string) parseFn[string] {
		return func(r *reader) (string, *parseError) { return s, literal(r, s) }
	}
	cases := []struct {
		in   string
		s    string
		want string
		err  string
		idx  int
	}{
		{"ab", "ab", "ab", "", 2},
		{"ab", "ax", "ax", "1:1 recoverable Parsing literal: expecting 'ax'", 2},
		{"a\nb", "a\nx", "a\nx", "1:1 recoverable Parsing literal: expecting 'a\nx'", 3},
		{"", "a", "a", "1:1 recoverable Parsing literal: expecting 'a'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := recoverable(r, lit(c.s))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("recoverable(%q on %q) = %q, %q, idx %d; want %q, %q, idx %d", c.s, c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
