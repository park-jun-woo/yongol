//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what newline — "\n"·"\r\n"을 읽고, 홀로 선 "\r"·다른 글자·끝이면 시작 위치에서 회복 불가 "expecting 'newline'"
package hurl

import "testing"

func TestNewline(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		wantIdx int
		wantErr string
	}{
		{in: "\n", wantIdx: 1},
		{in: "\nx", wantIdx: 1},
		{in: "\r\nx", wantIdx: 2},
		{in: "a\n", skip: 1, wantIdx: 2},
		{in: "\r", wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting 'newline'"},
		{in: "", wantIdx: 0, wantErr: "1:1 fatal Parsing literal: expecting 'newline'"},
		{in: "x", wantIdx: 1, wantErr: "1:1 fatal Parsing literal: expecting 'newline'"},
		{in: "é\nab", skip: 3, wantIdx: 4, wantErr: "2:2 fatal Parsing literal: expecting 'newline'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		err := newline(r)
		if r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("newline(%q at %d): idx %d, err %q; want idx %d, err %q",
				c.in, c.skip, r.idx, describeError(err), c.wantIdx, c.wantErr)
		}
	}
}
