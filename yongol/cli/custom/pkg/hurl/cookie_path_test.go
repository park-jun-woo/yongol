//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what cookiePath — "이름[속성]"을 Value들로(위치는 따옴표 다음부터), 버려지는 뒷글 진단, 따옴표·이름·속성 오류
package hurl

import (
	"fmt"
	"testing"
)

func TestCookiePath(t *testing.T) {
	cases := []struct {
		in, want, err, ignored string
	}{
		{`"cookie1"`, `[1:2 string "cookie1"/1]`, "", "[]"},
		{`"c[ Domain ]"`, `[1:2 string "c"/1 1:5 string "Domain"/1]`, "", "[]"},
		{`"{{n}}[path]"`, `[1:2 string "{{n}}"/1 1:8 string "Path"/1]`, "", "[]"},
		{`"c # x"`, `[1:2 string "c"/1]`, "", `[t.hurl:1:3: HUP-003 [check]: Hurl 6.0.0 ignores " # x" after the cookie name]`},
		{`"c[Path] x"`, `[1:2 string "c"/1 1:4 string "Path"/1]`, "", `[t.hurl:1:9: HUP-003 [check]: Hurl 6.0.0 ignores " x" after the cookie path]`},
		{`c`, `[]`, "1:1 fatal Parsing literal: expecting '\"'", "[]"},
		{`"a\q"`, `[]`, "1:4 fatal Parsing escape character: the escaping sequence is not valid", "[]"},
		{`"c[bad]"`, `[]`, "1:4 fatal Parsing cookie attribute: the cookie attribute is not valid", "[]"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		vs, err := cookiePath(r)
		shown := make([]string, 0, len(vs))
		for _, v := range vs {
			shown = append(shown, g7ShowValue(v))
		}
		got, gotErr, gotIgnored := fmt.Sprint(shown), describeError(err), fmt.Sprint(*r.ignored)
		if got != c.want || gotErr != c.err || gotIgnored != c.ignored {
			t.Errorf("cookiePath(%q) = %s, %q, ignored %s; want %s, %q, ignored %s", c.in, got, gotErr, gotIgnored, c.want, c.err, c.ignored)
		}
	}
}
