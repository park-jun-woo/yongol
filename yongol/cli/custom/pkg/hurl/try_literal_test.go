//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what tryLiteral — 일치하면 읽고, 어긋나면 커서를 되돌려 시작 위치에서 회복 가능한 "expecting 's'"
package hurl

import "testing"

func TestTryLiteral(t *testing.T) {
	cases := []struct {
		in      string
		s       string
		skip    int
		wantIdx int
		wantErr string
	}{
		{in: "GET x", s: "GET", wantIdx: 3},
		{in: "#", s: "#", wantIdx: 1},
		{in: "GEX", s: "GET", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'GET'"},
		{in: "GE", s: "GET", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'GET'"},
		{in: "", s: "#", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '#'"},
		{in: "a\nGET", s: "GET", skip: 2, wantIdx: 5},
		{in: "a\nGEX", s: "GET", skip: 2, wantIdx: 2, wantErr: "2:1 recoverable Parsing literal: expecting 'GET'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		err := tryLiteral(r, c.s)
		if r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("tryLiteral(%q at %d, %q): idx %d, err %q; want idx %d, err %q",
				c.in, c.skip, c.s, r.idx, describeError(err), c.wantIdx, c.wantErr)
		}
	}
}
