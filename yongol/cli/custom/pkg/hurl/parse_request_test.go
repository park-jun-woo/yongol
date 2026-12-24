//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what request — 메서드·URL·위치·헤더·구역·본문, 단계별 오류(메서드, 공백, URL, 줄 끝, 헤더, 구역, 본문, 같은 구역 두 번), 같은 종류 구역 무시 진단
package hurl

import (
	"fmt"
	"testing"
)

func TestRequest(t *testing.T) {
	cases := []struct {
		text string
		want string // method url pos headers sections body|error|cursor|ignored
	}{
		{"GET http://a\n", "GET http://a 1:1 h0 s0 bfalse||2:1|[]"},
		{"\n# c\n  POST http://a/{{id}} # x\nAccept: */*\n[Query]\na: 1\n[Form]\nb: 2\n{\"k\": 1}\nHTTP 200\n", "POST http://a/{{id}} 3:3 h1 s2 btrue||10:1|[]"},
		{"\n\n", "  3:1 h0 s0 bfalse|3:1 recoverable Parsing method: the HTTP method <<EOF>> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH|3:1|[]"},
		{"get http://a\n", "  1:1 h0 s0 bfalse|1:1 fatal Parsing method: the HTTP method <get> is not valid. Did you mean GET?|1:4|[]"},
		{"GET\n", "GET  1:1 h0 s0 bfalse|1:4 fatal Parsing space: expecting a space|1:4|[]"},
		{"GET http://{{a\n", "GET  1:1 h0 s0 bfalse|1:15 fatal Parsing literal: expecting '}}'|1:15|[]"},
		{"GET http://a\tb\n", "GET http://a 1:1 h0 s0 bfalse|1:14 fatal Parsing literal: expecting 'line_terminator'|1:15|[]"},
		{"GET http://a\nX: {{\n", "GET http://a 1:1 h0 s0 bfalse|2:6 fatal Parsing literal: expecting '}}'|2:6|[]"},
		{"GET http://a\n[Foo]\n", "GET http://a 1:1 h0 s0 bfalse|2:2 fatal Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options|3:1|[]"},
		{"GET http://a\n```\nabc", "GET http://a 1:1 h0 s0 bfalse|3:4 fatal Parsing literal: expecting '```'|3:4|[]"},
		{"GET http://a\n[Query]\na: 1\n[Query]\nb: 2\n", "GET http://a 1:1 h0 s2 bfalse|4:1 fatal Parsing section: the section is already defined|6:1|[]"},
		{"GET http://a\n[Query]\na: 1\n[QueryStringParams]\nb: 2\n", "GET http://a 1:1 h0 s2 bfalse||6:1|[t.hurl:4:1: HUP-003 [check]: Hurl 6.0.0 uses only the first [Query] section and ignores this [QueryStringParams] section]"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		q, err := parseRequest(r)
		got := fmt.Sprintf("%s %s %d:%d h%d s%d b%t|%s|%d:%d|%v", q.Method, q.URL, q.Line, q.Col, len(q.Headers), len(q.Sections), q.Body != nil, describeError(err), r.here().Line, r.here().Col, *r.ignored)
		if got != c.want {
			t.Errorf("request(%q) =\n %q, want\n %q", c.text, got, c.want)
		}
	}
}
