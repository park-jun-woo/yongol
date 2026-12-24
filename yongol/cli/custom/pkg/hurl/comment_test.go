//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what comment — "#" 뒤 줄 끝(\n, \r\n, 글 끝) 앞까지의 글, 홀로 선 \r 포함, "#"이 없으면 회복 가능한 실패
package hurl

import "testing"

func TestComment(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "# hello\nnext", want: " hello", wantIdx: 7},
		{in: "#", want: "", wantIdx: 1},
		{in: "#a\r\nb", want: "a", wantIdx: 2},
		{in: "#a\rb", want: "a\rb", wantIdx: 4},
		{in: "#é 日", want: "é 日", wantIdx: 4},
		{in: "x\n#c\n", skip: 2, want: "c", wantIdx: 4},
		{in: "x", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '#'"},
		{in: "", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '#'"},
		{in: "x\ny", skip: 2, wantIdx: 2, wantErr: "2:1 recoverable Parsing literal: expecting '#'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		got, err := comment(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("comment(%q at %d) = %q, idx %d, err %q; want %q, idx %d, err %q",
				c.in, c.skip, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
