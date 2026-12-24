//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what literal — 일치하면 읽고, 어긋남·끝이면 시작 위치에서 회복 불가 "expecting 's'"(커서는 멈춘 곳)
package hurl

import "testing"

func TestLiteral(t *testing.T) {
	cases := []struct {
		in      string
		s       string
		skip    int
		wantIdx int
		wantErr string
	}{
		{in: "GET /", s: "GET", wantIdx: 3},
		{in: "GEX", s: "GET", wantIdx: 3, wantErr: "1:1 fatal Parsing literal: expecting 'GET'"},
		{in: "XET", s: "GET", wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting 'GET'"},
		{in: "GE", s: "GET", wantIdx: 2, wantErr: "1:1 fatal Parsing literal: expecting 'GET'"},
		{in: "", s: "", wantIdx: 0},
		{in: "abc", s: "", wantIdx: 0},
		{in: "a\nHTTP", s: "HTTP", skip: 2, wantIdx: 6},
		{in: "a\nHTTX", s: "HTTP", skip: 2, wantIdx: 6, wantErr: "2:1 fatal Parsing literal: expecting 'HTTP'"},
		{in: "éé", s: "é", wantIdx: 1},
		{in: "é", s: "éx", skip: 0, wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting 'éx'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		err := literal(r, c.s)
		if r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("literal(%q at %d, %q): idx %d, err %q; want idx %d, err %q",
				c.in, c.skip, c.s, r.idx, describeError(err), c.wantIdx, c.wantErr)
		}
	}
}
