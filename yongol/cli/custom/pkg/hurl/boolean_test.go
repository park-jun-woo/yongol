//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what boolean — true/false를 읽고, 둘 다 아니면 시작 위치에서 회복 가능한 "expecting 'true|false'"(커서는 움직일 수 있음)
package hurl

import "testing"

func TestBoolean(t *testing.T) {
	cases := []struct {
		in   string
		want bool
		err  string
		idx  int
	}{
		{"true", true, "", 4},
		{"false tail", false, "", 5},
		{"truex", true, "", 4},
		{"fals", false, "1:1 recoverable Parsing literal: expecting 'true|false'", 4},
		{"trux", false, "1:1 recoverable Parsing literal: expecting 'true|false'", 1},
		{"x", false, "1:1 recoverable Parsing literal: expecting 'true|false'", 1},
		{"", false, "1:1 recoverable Parsing literal: expecting 'true|false'", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := boolean(r)
		if e := describeError(err); got != c.want || e != c.err || r.idx != c.idx {
			t.Errorf("boolean(%q) = %v, %q (idx %d), want %v, %q (idx %d)", c.in, got, e, r.idx, c.want, c.err, c.idx)
		}
	}
}
