//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonValue — null·bool·문자열·수·자리표시자·배열·객체를 차례로 시도, 아무것도 아니면 회복 가능한 "expecting '{'", 안쪽 회복 불가 실패는 그대로
package hurl

import "testing"

func TestJSONValue(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "null", want: "null:null@1:1", wantIdx: 4},
		{in: "nullx", want: "null:null@1:1", wantIdx: 4},
		{in: "false", want: "bool:false@1:1", wantIdx: 5},
		{in: `"s{{v}}"`, want: `string:"s{{v}}"@1:1`, wantIdx: 8},
		{in: "-1.5e3", want: "number:-1.5e3@1:1", wantIdx: 6},
		{in: "{{v}}", want: "placeholder:{{v}}@1:1", wantIdx: 5},
		{in: "[1, [2]]", want: "array:[number:1@1:2,array:[number:2@1:6]@1:5]@1:1", wantIdx: 8},
		{in: `{"k": null}`, want: `object:{"k"@1:2=null:null@1:7}@1:1`, wantIdx: 11},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{'"},
		{in: "nul", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{'"},
		{in: "", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{'"},
		{in: "[1,]", want: ":@0:0", wantIdx: 3, wantErr: "1:3 fatal Parsing JSON: trailing comma is not allowed"},
		{in: `"a\z"`, want: ":@0:0", wantIdx: 4, wantErr: "1:4 fatal Parsing escape character: the escaping sequence is not valid"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := parseJsonValue(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonValue(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
