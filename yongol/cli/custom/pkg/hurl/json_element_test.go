//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonElement — 앞뒤 JSON 공백과 함께 배열 원소 하나를 읽고(위치), 빈 원소·값 없음은 회복 불가
package hurl

import "testing"

func TestJSONElement(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "1", want: "number:1@1:1", wantIdx: 1},
		{in: "  true \n ]", want: "bool:true@1:3", wantIdx: 9},
		{in: "\n\t[ ] ,", want: "array:[]@2:2", wantIdx: 6},
		{in: " ,", want: ":@0:0", wantIdx: 1, wantErr: "1:2 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "  ]", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
		{in: " 1.e", want: ":@0:0", wantIdx: 3, wantErr: "1:4 fatal Parsing literal: expecting 'digits'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := jsonElement(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonElement(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
