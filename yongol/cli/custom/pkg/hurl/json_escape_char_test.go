//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonEscapeChar — \" \\ \/ \b \f \n \r \t \uXXXX를 글자로, "\"가 없으면 회복 가능, 모르는 이스케이프·끝은 둘째 글자에서 회복 불가
package hurl

import "testing"

func TestJSONEscapeChar(t *testing.T) {
	cases := []struct {
		in      string
		want    rune
		wantIdx int
		wantErr string
	}{
		{in: `\"`, want: '"', wantIdx: 2},
		{in: `\\x`, want: '\\', wantIdx: 2},
		{in: `\/`, want: '/', wantIdx: 2},
		{in: `\b`, want: '\b', wantIdx: 2},
		{in: `\f`, want: '\f', wantIdx: 2},
		{in: `\n`, want: '\n', wantIdx: 2},
		{in: `\r`, want: '\r', wantIdx: 2},
		{in: `\t`, want: '\t', wantIdx: 2},
		{in: `\u00e9`, want: 'é', wantIdx: 6},
		{in: "x", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '\\'"},
		{in: "", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '\\'"},
		{in: `\x`, wantIdx: 2, wantErr: "1:2 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `\'`, wantIdx: 2, wantErr: "1:2 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `\`, wantIdx: 1, wantErr: "1:2 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `\u12`, wantIdx: 4, wantErr: "1:5 fatal Parsing hexadecimal number: expecting a valid hexadecimal number"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := jsonEscapeChar(r)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonEscapeChar(%q) = %q, idx %d, err %q; want %q, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
