//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonBodyValue — JSON 본문을 json 종류 Value로(위치·내용), JSON이 아니면 회복 가능, 깨진 JSON은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONBodyValue(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "{\"a\": [1, true]}\n", want: `json@1:1 object:{"a"@1:2=array:[number:1@1:8,bool:true@1:11]@1:7}@1:1`, wantIdx: 16},
		{in: "[]", want: "json@1:1 array:[]@1:1", wantIdx: 2},
		{in: "x", want: "@0:0 <nil>", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{'"},
		{in: "[", want: "@0:0 <nil>", wantIdx: 1, wantErr: "1:2 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := jsonBodyValue(r)
		got := fmt.Sprintf("%s@%d:%d <nil>", v.Kind, v.Line, v.Col)
		if v.JSON != nil {
			got = fmt.Sprintf("%s@%d:%d %s", v.Kind, v.Line, v.Col, g4DescribeJSON(*v.JSON))
		}
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonBodyValue(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
