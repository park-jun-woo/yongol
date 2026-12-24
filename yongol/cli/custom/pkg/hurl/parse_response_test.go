//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what response — 버전·상태·위치·헤더·구역·본문, "HTTP"가 없으면 회복 가능, 단계별 회복 불가 오류, 같은 종류 구역 무시 진단(같은 철자 두 번도 허용)
package hurl

import (
	"fmt"
	"testing"
)

func TestResponse(t *testing.T) {
	cases := []struct {
		text string
		want string // version status any pos headers sections body|error|cursor|ignored
	}{
		{"HTTP 200\n", "HTTP 200 false 1:1 h0 s0 bfalse||2:1|[]"},
		{"\n  HTTP/2 *\nX: y\n[Captures]\nid: header \"X\"\n[Asserts]\nstatus == 200\n```\nhi\n```\n", "HTTP/2 0 true 2:3 h1 s2 btrue||11:1|[]"},
		{"GET http://b\n", " 0 false 1:1 h0 s0 bfalse|1:1 recoverable Parsing literal: expecting 'HTTP'|1:1|[]"},
		{"HTTP/4 200\n", " 0 false 1:1 h0 s0 bfalse|1:1 fatal Parsing version: HTTP version must be HTTP, HTTP/1.0, HTTP/1.1 or HTTP/2|1:5|[]"},
		{"HTTP/2\n", "HTTP/2 0 false 1:1 h0 s0 bfalse|1:7 fatal Parsing space: expecting a space|1:7|[]"},
		{"HTTP abc\n", "HTTP 0 false 1:1 h0 s0 bfalse|1:6 fatal Parsing status code: HTTP status code is not valid|1:7|[]"},
		{"HTTP 200 OK\n", "HTTP 200 false 1:1 h0 s0 bfalse|1:10 fatal Parsing literal: expecting 'line_terminator'|1:11|[]"},
		{"HTTP 200\nX: {{\n", "HTTP 200 false 1:1 h0 s0 bfalse|2:6 fatal Parsing literal: expecting '}}'|2:6|[]"},
		{"HTTP 200\n[Query]\n", "HTTP 200 false 1:1 h0 s0 bfalse|2:2 fatal Parsing response section name: the section is not valid. Valid values are Captures or Asserts|3:1|[]"},
		{"HTTP 200\n```\nabc", "HTTP 200 false 1:1 h0 s0 bfalse|3:4 fatal Parsing literal: expecting '```'|3:4|[]"},
		{"HTTP 200\n[Asserts]\nstatus == 200\n[Asserts]\nstatus == 201\n", "HTTP 200 false 1:1 h0 s2 bfalse||6:1|[t.hurl:4:1: HUP-003 [check]: Hurl 6.0.0 uses only the first [Asserts] section and ignores this [Asserts] section]"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		p, err := parseResponse(r)
		got := fmt.Sprintf("%s %d %t %d:%d h%d s%d b%t|%s|%d:%d|%v", p.Version, p.Status, p.StatusAny, p.Line, p.Col, len(p.Headers), len(p.Sections), p.Body != nil, describeError(err), r.here().Line, r.here().Col, *r.ignored)
		if got != c.want {
			t.Errorf("response(%q) =\n %q, want\n %q", c.text, got, c.want)
		}
	}
}
