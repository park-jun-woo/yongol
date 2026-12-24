//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what lineTerminator — 공백·주석·\n·\r\n·글 끝으로 줄을 끝내고, 다른 글자면 회복 불가 "expecting 'line_terminator'"와 위치
package hurl

import "testing"

func TestLineTerminator(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		wantIdx int
		wantErr string
	}{
		{in: "", wantIdx: 0},
		{in: "\nx", wantIdx: 1},
		{in: "  \t\r\nx", wantIdx: 5},
		{in: "  # c\nx", wantIdx: 6},
		{in: "#c\r\nx", wantIdx: 4},
		{in: "  # c", wantIdx: 5},
		{in: " \t", wantIdx: 2},
		{in: "  x", wantIdx: 3, wantErr: "1:3 fatal Parsing literal: expecting 'line_terminator'"},
		{in: "\r", wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting 'line_terminator'"},
		{in: "# c\rx", wantIdx: 5},
		{in: "a\n b", skip: 2, wantIdx: 4, wantErr: "2:2 fatal Parsing literal: expecting 'line_terminator'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		err := lineTerminator(r)
		if r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("lineTerminator(%q at %d): idx %d, err %q; want idx %d, err %q",
				c.in, c.skip, r.idx, describeError(err), c.wantIdx, c.wantErr)
		}
	}
}
