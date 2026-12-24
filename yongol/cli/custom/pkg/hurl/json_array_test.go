//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonArray — 빈·여러 원소·중첩·여러 줄 배열(원소 위치), "[" 없음은 회복 가능, 끝 쉼표·빈 원소·"]" 없음·끝은 회복 불가(위치)
package hurl

import "testing"

func TestJSONArray(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "[]", want: "array:[]@1:1", wantIdx: 2},
		{in: "[ \n ]x", want: "array:[]@1:1", wantIdx: 5},
		{in: "[ 1 , true ]", want: "array:[number:1@1:3,bool:true@1:7]@1:1", wantIdx: 12},
		{in: "[[1],{}]", want: "array:[array:[number:1@1:3]@1:2,object:{}@1:6]@1:1", wantIdx: 8},
		{in: "[\n  null,\n  \"x\"\n]", want: `array:[null:null@2:3,string:"x"@3:3]@1:1`, wantIdx: 17},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '['"},
		{in: "[1,]", want: ":@0:0", wantIdx: 3, wantErr: "1:3 fatal Parsing JSON: trailing comma is not allowed"},
		{in: "[1, 2 ,\n]", want: ":@0:0", wantIdx: 7, wantErr: "1:7 fatal Parsing JSON: trailing comma is not allowed"},
		{in: "[1 2]", want: ":@0:0", wantIdx: 4, wantErr: "1:4 fatal Parsing literal: expecting ']'"},
		{in: "[1", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing literal: expecting ']'"},
		{in: "[", want: ":@0:0", wantIdx: 1, wantErr: "1:2 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
		{in: "[,1]", want: ":@0:0", wantIdx: 1, wantErr: "1:2 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "[1,,2]", want: ":@0:0", wantIdx: 3, wantErr: "1:4 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "[1, x]", want: ":@0:0", wantIdx: 4, wantErr: "1:5 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := jsonArray(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonArray(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
