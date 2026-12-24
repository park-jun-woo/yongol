//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonBoolean — true·false를 원문 글과 위치로 읽고, 아니면 회복 가능한 "expecting 'true|false'"
package hurl

import "testing"

func TestJSONBoolean(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "true", want: "bool:true@1:1", wantIdx: 4},
		{in: "false,", want: "bool:false@1:1", wantIdx: 5},
		{in: "[\n false]", skip: 3, want: "bool:false@2:2", wantIdx: 8},
		{in: "True", want: ":@0:0", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'true|false'"},
		{in: "fals", want: ":@0:0", wantIdx: 4, wantErr: "1:1 recoverable Parsing literal: expecting 'true|false'"},
		{in: "", want: ":@0:0", wantErr: "1:1 recoverable Parsing literal: expecting 'true|false'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonBoolean(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonBoolean(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
