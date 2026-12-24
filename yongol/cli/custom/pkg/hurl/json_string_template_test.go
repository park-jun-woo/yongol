//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonStringTemplate — "..."를 이스케이프 해석·자리표시자 조각으로, 따옴표 없음·날 제어 글자는 회복 가능, 닫는 따옴표 없음·잘못된 이스케이프·닫히지 않은 {{는 회복 불가, {{a b}}는 무시 진단
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONStringTemplate(t *testing.T) {
	cases := []struct {
		in          string
		skip        int
		want        string
		wantIdx     int
		wantErr     string
		wantIgnored string
	}{
		{in: `"abc"x`, want: `"abc" 1 parts @1:1`, wantIdx: 5},
		{in: `""`, want: `"" 0 parts @1:1`, wantIdx: 2},
		{in: `"a{{x}}b"`, want: `"a{{x}}b" 3 parts @1:1`, wantIdx: 9},
		{in: `"\"q\"\n\/"`, want: `"\"q\"\n/" 1 parts @1:1`, wantIdx: 11},
		{in: `"{"`, want: `"{" 1 parts @1:1`, wantIdx: 3},
		{in: "[\n \"é\"]", skip: 3, want: `"é" 1 parts @2:2`, wantIdx: 6},
		{in: `"{{a b}}"`, want: `"{{a}}" 1 parts @1:1`, wantIdx: 9,
			wantIgnored: `[t.hurl:1:4: HUP-003 [check]: Hurl 6.0.0 reads "{{a b}}" as {{a}} and ignores the rest]`},
		{in: `x"`, want: `"" 0 parts @0:0`, wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '\"'"},
		{in: "", want: `"" 0 parts @0:0`, wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '\"'"},
		{in: `"abc`, want: `"" 0 parts @0:0`, wantIdx: 4, wantErr: "1:5 fatal Parsing literal: expecting '\"'"},
		{in: "\"a\tb\"", want: `"" 0 parts @0:0`, wantIdx: 3, wantErr: "1:3 recoverable Parsing literal: expecting 'char'"},
		{in: `"a\x"`, want: `"" 0 parts @0:0`, wantIdx: 4, wantErr: "1:4 fatal Parsing escape character: the escaping sequence is not valid"},
		{in: `"{{x"`, want: `"" 0 parts @1:1`, wantIdx: 5, wantErr: "1:5 fatal Parsing literal: expecting '}}'"},
		{in: `"{{}}"`, want: `"" 0 parts @1:1`, wantIdx: 6, wantErr: "1:4 fatal Parsing template variable: expecting a variable"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		tpl, err := jsonStringTemplate(r)
		got := fmt.Sprintf("%q %d parts @%d:%d", tpl.String(), len(tpl.Parts), tpl.Line, tpl.Col)
		ignored := ""
		if len(*r.ignored) > 0 {
			ignored = fmt.Sprint(*r.ignored)
		}
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr || ignored != c.wantIgnored {
			t.Errorf("jsonStringTemplate(%q) = %s, idx %d, err %q, ignored %q; want %s, idx %d, err %q, ignored %q",
				c.in, got, r.idx, describeError(err), ignored, c.want, c.wantIdx, c.wantErr, c.wantIgnored)
		}
	}
}
