//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what tryLiterals — 첫째·둘째 글 중 맞는 것을 읽어 돌려주고, 둘 다 아니면 되돌려 회복 가능한 "expecting '<s1> or <s2>'"
package hurl

import "testing"

func TestTryLiterals(t *testing.T) {
	cases := []struct {
		in      string
		s1, s2  string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "true x", s1: "true", s2: "false", want: "true", wantIdx: 4},
		{in: "false", s1: "true", s2: "false", want: "false", wantIdx: 5},
		{in: "\n", s1: "\r\n", s2: "\n", want: "\n", wantIdx: 1},
		{in: "\r\n", s1: "\r\n", s2: "\n", want: "\r\n", wantIdx: 2},
		{in: "nope", s1: "true", s2: "false", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '<true> or <false>'"},
		{in: "", s1: "a", s2: "b", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '<a> or <b>'"},
		{in: "x\ntru", s1: "true", s2: "false", skip: 2, wantIdx: 2, wantErr: "2:1 recoverable Parsing literal: expecting '<true> or <false>'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		got, err := tryLiterals(r, c.s1, c.s2)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("tryLiterals(%q at %d, %q, %q) = %q, idx %d, err %q; want %q, idx %d, err %q",
				c.in, c.skip, c.s1, c.s2, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
