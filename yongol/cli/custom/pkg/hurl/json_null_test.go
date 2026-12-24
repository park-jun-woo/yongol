//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonNull — "null"을 읽고(위치·글), 어긋나면 커서를 되돌린 회복 가능한 "expecting 'null'"
package hurl

import "testing"

func TestJSONNull(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "null", want: "null:null@1:1", wantIdx: 4},
		{in: "[ null]", skip: 2, want: "null:null@1:3", wantIdx: 6},
		{in: "nul", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'null'"},
		{in: "Null", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'null'"},
		{in: "", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'null'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonNull(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonNull(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
