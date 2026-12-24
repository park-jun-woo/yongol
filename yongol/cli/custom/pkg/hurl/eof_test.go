//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what eof — 글 끝이면 성공, 아니면 커서 위치에서 회복 불가 "expecting 'eof'"
package hurl

import "testing"

func TestEOF(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		wantErr string
	}{
		{in: ""},
		{in: "a", skip: 1},
		{in: "é", skip: 1},
		{in: "a", wantErr: "1:1 fatal Parsing literal: expecting 'eof'"},
		{in: "a\nb", skip: 2, wantErr: "2:1 fatal Parsing literal: expecting 'eof'"},
		{in: "éx", skip: 1, wantErr: "1:3 fatal Parsing literal: expecting 'eof'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		if got := describeError(eof(r)); got != c.wantErr || r.idx != c.skip {
			t.Errorf("eof(%q at %d) = %q, idx %d; want %q, idx %d", c.in, c.skip, got, r.idx, c.wantErr, c.skip)
		}
	}
}
