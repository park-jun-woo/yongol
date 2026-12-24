//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what null — "null"을 읽고, 아니면 커서를 되돌려 회복 가능한 "expecting 'null'"
package hurl

import "testing"

func TestNull(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"null", "", 4},
		{"nullx", "", 4},
		{"nul", "1:1 recoverable Parsing literal: expecting 'null'", 0},
		{"Null", "1:1 recoverable Parsing literal: expecting 'null'", 0},
		{"", "1:1 recoverable Parsing literal: expecting 'null'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		_, err := null(r)
		if got := describeError(err); got != c.want || r.idx != c.idx {
			t.Errorf("null(%q) = %q (idx %d), want %q (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
