//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonValueInside — 배열·객체 안의 값: ","는 빈 원소, 아무 값도 아니면 "expecting a boolean, ...", 다른 실패도 모두 회복 불가로
package hurl

import "testing"

func TestJSONValueInside(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "1 ", want: "number:1@1:1", wantIdx: 1},
		{in: `"s"`, want: `string:"s"@1:1`, wantIdx: 3},
		{in: "{{x}}", want: "placeholder:{{x}}@1:1", wantIdx: 5},
		{in: "[\n false]", skip: 3, want: "bool:false@2:2", wantIdx: 8},
		{in: ",1", want: ":@0:0", wantIdx: 0, wantErr: "1:1 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "[1,,2]", skip: 3, want: ":@0:0", wantIdx: 3, wantErr: "1:4 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "", want: ":@0:0", wantIdx: 0, wantErr: "1:1 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
		{in: "nul", want: ":@0:0", wantIdx: 0, wantErr: "1:1 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
		{in: "\"a\tb\"", want: ":@0:0", wantIdx: 0, wantErr: "1:1 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
		{in: "1.", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting 'digits'"},
		{in: "[1,]", want: ":@0:0", wantIdx: 3, wantErr: "1:3 fatal Parsing JSON: trailing comma is not allowed"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonValueInside(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonValueInside(%q at %d) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, c.skip, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
