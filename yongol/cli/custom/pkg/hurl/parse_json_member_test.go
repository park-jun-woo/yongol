//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonMember — 앞뒤 공백과 "키": 값(키 템플릿·위치), 키·":" 없음과 ":" 뒤 값 없음("}"·끝은 ":" 뒤 위치)은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONMember(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantIdx int
		wantErr string
	}{
		{in: `"a": 1`, want: `"a"@1:1=number:1@1:6`, wantIdx: 6},
		{in: ` "a" : "b" }`, want: `"a"@1:2=string:"b"@1:8`, wantIdx: 11},
		{in: `"{{k}}":true,`, want: `"{{k}}"@1:1=bool:true@1:9`, wantIdx: 12},
		{in: "\"a\"\n:\n 2\n}", want: `"a"@1:1=number:2@3:2`, wantIdx: 9},
		{in: `a: 1`, want: `""@0:0=:@0:0`, wantIdx: 0, wantErr: "1:1 fatal Parsing literal: expecting '\"'"},
		{in: `"a\x": 1`, want: `""@0:0=:@0:0`, wantIdx: 4, wantErr: "1:4 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `"a" 1`, want: `""@0:0=:@0:0`, wantIdx: 5, wantErr: "1:5 fatal Parsing literal: expecting ':'"},
		{in: `"a":}`, want: `""@0:0=:@0:0`, wantIdx: 4, wantErr: "1:5 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: "\"a\":\n ", want: `""@0:0=:@0:0`, wantIdx: 6, wantErr: "1:5 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: `"a": ,`, want: `""@0:0=:@0:0`, wantIdx: 5, wantErr: "1:6 fatal Parsing JSON: expecting an element; found empty element instead"},
		{in: `"a": x`, want: `""@0:0=:@0:0`, wantIdx: 5, wantErr: "1:6 fatal Parsing JSON: expecting a boolean, number, string, array, object or null"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		m, err := parseJsonMember(r)
		got := fmt.Sprintf("%q@%d:%d=%s", m.Key.String(), m.Line, m.Col, g4DescribeJSON(m.Value))
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonMember(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
