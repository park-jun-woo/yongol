//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonObject — 빈·여러 멤버·중첩·중복 키 객체(멤버 위치), "{" 없음은 회복 가능, 끝 쉼표·키 없음·"}" 없음·끝은 회복 불가(위치)
package hurl

import "testing"

func TestJSONObject(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "{}", want: "object:{}@1:1", wantIdx: 2},
		{in: "{ \n }x", want: "object:{}@1:1", wantIdx: 5},
		{in: `{"a": 1, "b": [true]}`, want: `object:{"a"@1:2=number:1@1:7,"b"@1:10=array:[bool:true@1:16]@1:15}@1:1`, wantIdx: 21},
		{in: `{"a":{"a":null},"a":2}`, want: `object:{"a"@1:2=object:{"a"@1:7=null:null@1:11}@1:6,"a"@1:17=number:2@1:21}@1:1`, wantIdx: 22},
		{in: "{\n  \"k\": \"v\"\n}", want: `object:{"k"@2:3=string:"v"@2:8}@1:1`, wantIdx: 14},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{'"},
		{in: `{"a": 1,}`, want: ":@0:0", wantIdx: 8, wantErr: "1:8 fatal Parsing JSON: trailing comma is not allowed"},
		{in: `{"a": 1 "b": 2}`, want: ":@0:0", wantIdx: 9, wantErr: "1:9 fatal Parsing literal: expecting '}'"},
		{in: `{"a": 1`, want: ":@0:0", wantIdx: 7, wantErr: "1:8 fatal Parsing literal: expecting '}'"},
		{in: "{", want: ":@0:0", wantIdx: 1, wantErr: "1:2 fatal Parsing literal: expecting '\"'"},
		{in: `{a: 1}`, want: ":@0:0", wantIdx: 1, wantErr: "1:2 fatal Parsing literal: expecting '\"'"},
		{in: `{"a":}`, want: ":@0:0", wantIdx: 5, wantErr: "1:6 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: `{"a": 1,, "b": 2}`, want: ":@0:0", wantIdx: 8, wantErr: "1:9 fatal Parsing literal: expecting '\"'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := jsonObject(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonObject(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
