//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what anyChar — 이스케이프·보통 글자·다바이트 글자, except·제어 글자·끝의 회복 가능 실패, 잘못된 이스케이프의 회복 불가 실패와 위치
package hurl

import "testing"

func TestAnyChar(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		except  string
		wantC   rune
		wantS   string
		wantIdx int
		wantErr string
	}{
		{in: `\n`, wantC: '\n', wantS: `\n`, wantIdx: 2},
		{in: `\"x`, except: `"`, wantC: '"', wantS: `\"`, wantIdx: 2},
		{in: `\u{41}x`, wantC: 'A', wantS: `\u{41}`, wantIdx: 6},
		{in: `\z`, wantIdx: 2, wantErr: "1:2 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: "ab", wantC: 'a', wantS: "a", wantIdx: 1},
		{in: "é", wantC: 'é', wantS: "é", wantIdx: 1},
		{in: "", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: `"`, except: `"`, wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "\t", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "\r", wantIdx: 1, wantErr: "1:1 recoverable Parsing literal: expecting 'char'"},
		{in: "x\n\b", skip: 2, wantIdx: 3, wantErr: "2:1 recoverable Parsing literal: expecting 'char'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		gotC, gotS, err := anyChar(r, c.except)
		if gotC != c.wantC || gotS != c.wantS || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("anyChar(%q, except %q) = %q, %q, idx %d, err %q; want %q, %q, idx %d, err %q",
				c.in, c.except, gotC, gotS, r.idx, describeError(err), c.wantC, c.wantS, c.wantIdx, c.wantErr)
		}
	}
}
