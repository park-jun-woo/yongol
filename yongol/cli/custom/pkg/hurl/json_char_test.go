//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonChar — 이스케이프는 해석한 글자와 원문, 보통·다바이트 글자는 그대로(위치), 날 제어 글자와 글 끝은 회복 가능, 잘못된 이스케이프는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONChar(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "ab", want: `'a' "a" 1:1`, wantIdx: 1},
		{in: "é", want: `'é' "é" 1:1`, wantIdx: 1},
		{in: `"x`, want: `'"' "\"" 1:1`, wantIdx: 1},
		{in: `\n`, want: `'\n' "\\n" 1:1`, wantIdx: 2},
		{in: `\u00e9z`, want: `'é' "\\u00e9" 1:1`, wantIdx: 6},
		{in: "x\n{", skip: 2, want: `'{' "{" 2:1`, wantIdx: 3},
		{in: "a", skip: 1, want: `'\x00' "" 0:0`, wantIdx: 1, wantErr: "1:2 recoverable Parsing literal: expecting 'char'"},
		{in: "\t", want: `'\x00' "" 0:0`, wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "\n", want: `'\x00' "" 0:0`, wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "\r", want: `'\x00' "" 0:0`, wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "\b", want: `'\x00' "" 0:0`, wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "a\f", skip: 1, want: `'\x00' "" 0:0`, wantIdx: 2, wantErr: "1:2 recoverable Parsing literal: expecting 'char'"},
		{in: `\x`, want: `'\x00' "" 0:0`, wantIdx: 2, wantErr: "1:2 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `\ud800`, want: `'\x00' "" 0:0`, wantIdx: 6, wantErr: "1:7 fatal Parsing literal: expecting '\\u'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		ch, err := jsonChar(r)
		got := fmt.Sprintf("%q %q %d:%d", ch.c, ch.s, ch.pos.Line, ch.pos.Col)
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonChar(%q at %d) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, c.skip, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
