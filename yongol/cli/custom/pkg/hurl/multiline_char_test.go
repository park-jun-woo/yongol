//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineChar — 그대로 읽기, 이스케이프 해석, "\" 없는 글자, 틀린 이스케이프 뒤 글자와 무시 진단, 글 끝
package hurl

import (
	"fmt"
	"testing"
)

func TestMultilineChar(t *testing.T) {
	cases := []struct {
		in      string
		escape  bool
		want    string
		at      string
		ignored string
	}{
		{"ab", false, "'a' \"a\" 1:1 true", "1:2", "[]"},
		{"\\n", false, "'\\\\' \"\\\\\" 1:1 true", "1:2", "[]"},
		{"éx", false, "'é' \"é\" 1:1 true", "1:3", "[]"},
		{"\nx", false, "'\\n' \"\\n\" 1:1 true", "2:1", "[]"},
		{"\\nx", true, "'\\n' \"\\\\n\" 1:1 true", "1:3", "[]"},
		{"\\u{41}x", true, "'A' \"\\\\u{41}\" 1:1 true", "1:7", "[]"},
		{"\\`", true, "'`' \"\\\\`\" 1:1 true", "1:3", "[]"},
		{"ab", true, "'a' \"a\" 1:1 true", "1:2", "[]"},
		{"\\qb", true, "'b' \"b\" 1:3 true", "1:4", "[t.hurl:1:1: HUP-003 [check]: Hurl 6.0.0 drops \"\\\\q\", not a valid escape in an escape multiline string]"},
		{"\\u{1z}b", true, "'}' \"}\" 1:6 true", "1:7", "[t.hurl:1:1: HUP-003 [check]: Hurl 6.0.0 drops \"\\\\u{1z\", not a valid escape in an escape multiline string]"},
		{"\\", true, "'\\x00' \"\\x00\" 1:2 false", "1:2", "[t.hurl:1:1: HUP-003 [check]: Hurl 6.0.0 drops \"\\\\\", not a valid escape in an escape multiline string]"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		ch, ok := multilineChar(r, c.escape)
		got := fmt.Sprintf("%q %q %d:%d %v", ch.c, ch.s, ch.pos.Line, ch.pos.Col, ok)
		at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col)
		ignored := fmt.Sprint(*r.ignored)
		if got != c.want || at != c.at || ignored != c.ignored {
			t.Errorf("multilineChar(%q, %v) = %s, cursor %s, ignored %q; want %s, cursor %s, ignored %q", c.in, c.escape, got, at, ignored, c.want, c.at, c.ignored)
		}
	}
}
