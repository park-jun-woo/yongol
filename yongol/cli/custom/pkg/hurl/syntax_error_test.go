//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what 문법 오류 — 위치(줄:바이트 열)와 문구가 hurlfmt 6.0.0이 낸 위치와 같고, 항목 없이 HUP-002 하나만 남는다
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// TestSyntaxError checks malformed inputs against the positions hurlfmt
// 6.0.0 reports for them (`hurlfmt --out json`, "--> file:line:col"). Hurl
// counts columns in characters; these are byte columns, so the "é" case is
// one column further right than hurlfmt prints.
func TestSyntaxError(t *testing.T) {
	cases := []struct{ src, want string }{
		{"GET http://a\nHTTP 200\n[Captures]\nx jsonpath \"$\"\n",
			"4:1 Parsing method: the HTTP method <x> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH"},
		{"GET http://a\nHTTP 200\n[Asserts]\ncookie \"a[Foo]\" == 1\n",
			"4:11 Parsing cookie attribute: the cookie attribute is not valid"},
		{"GET http://a\n[Query]\na: 1\n[Query]\nb: 2\n",
			"4:1 Parsing section: the section is already defined"},
		{"GET http://a\n[Options]\ndelay: 3x\n",
			"3:9 Parsing duration: the duration unit is not valid. Did you mean s?"},
		{"GET http://a\nHTTP 200\nfoo\n",
			"3:1 Parsing method: the HTTP method <foo> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"\\q\" == 1\n",
			"4:12 Parsing escape character: the escaping sequence is not valid"},
		{"POST http://a\n```graphql\nquery { a }\nvariables [1]\n```\n",
			"4:11 Parsing GraphQL variables: GraphQL variables is not a valid JSON object"},
		{"GET http://a\nX-A 1\n",
			"2:2 Parsing space: expecting a space"},
		{"POST http://a\nhex,abc;\n",
			"2:8 Parsing hex bytearray: expecting an even number of hex digits"},
		{"POST http://a\n{\"a\": }\n",
			"2:6 Parsing JSON: expecting an element; found empty element instead"},
		{"POST http://a\n{\"a\": 1,}\n",
			"2:8 Parsing JSON: trailing comma is not allowed"},
		{"get http://a\n",
			"1:1 Parsing method: the HTTP method <get> is not valid. Did you mean GET?"},
		{"POST http://a\n```json,foo\n{}\n```\n",
			"2:9 Parsing multiline: Invalid attribute foo"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"$\" nth x == 1\n",
			"4:14 Parsing predicate: expecting a predicate"},
		{"GET http://a\n[Options]\ninsecure: maybe\n",
			"3:11 Parsing literal: expecting 'true|false'"},
		{"GET http://a\n[Options]\nfoo: 1\n",
			"3:1 Parsing option: the option name is not valid. Valid values are aws-sigv4, cacert, cert, compressed, connect-to, delay, insecure, http1.0, http1.1, http2, http3, ipv4, ipv6, key, location, max-redirs, output, path-as-is, proxy, resolve, retry, retry-interval, skip, unix-socket, variable, verbose, very-verbose"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"$.a\" equalz 1\n",
			"4:16 Parsing predicate: expecting a predicate"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"$.a\" == \n",
			"4:19 Parsing predicate value: invalid predicate value"},
		{"GET http://a\nHTTP 200\n[Asserts]\nfoo \"$.a\" == 1\n",
			"4:1 Parsing method: the HTTP method <foo> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"$.a\" matches /a(/\n",
			"4:25 Parsing regex: invalid Regex expression: unclosed group"},
		{"GET http://a\n[Asserts]\n",
			"2:2 Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options"},
		{"GET http://a\n[Foo]\n",
			"2:2 Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath\"$\" == 1\n",
			"4:9 Parsing space: expecting a space"},
		{"GET http://a\nHTTP 2x0\n",
			"2:7 Parsing literal: expecting 'line_terminator'"},
		{"GET http://a/{{x\n",
			"1:17 Parsing literal: expecting '}}'"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"\\u{110000}\" == 1\n",
			"4:20 Parsing unicode literal: Invalid unicode literal"},
		{"GET\n",
			"1:4 Parsing space: expecting a space"},
		{"GET http://a\nHTTP 200\n[Asserts]\njsonpath \"é\" équal 1\n",
			"4:15 Parsing predicate: expecting a predicate"},
		{"GET http://a\n[Options]\nvariable: =1\n",
			"3:11 Parsing literal: expecting 'variable name'"},
		{"GET http://a\nHTTP/4 200\n",
			"2:1 Parsing version: HTTP version must be HTTP, HTTP/1.0, HTTP/1.1 or HTTP/2"},
		{"POST http://a\n<a><b></a>\n",
			"2:10 Parsing XML: invalid XML"},
	}
	for _, c := range cases {
		f, diags := Parse("t.hurl", []byte(c.src))
		if len(diags) != 1 || len(f.Entries) != 0 {
			t.Errorf("%q: want one diagnostic and no entries, got %v and %d entries", c.src, diags, len(f.Entries))
			continue
		}
		d := diags[0]
		got := fmt.Sprintf("%d:%d %s", d.Line, d.Col, d.Message)
		if d.Code != CodeSyntax || d.Phase != diagnostic.PhaseParse || d.Level != diagnostic.LevelCheck || d.File != "t.hurl" || got != c.want {
			t.Errorf("%q:\n got  %s %s %s\n want %s", c.src, d.Code, d.Level, got, c.want)
		}
	}
}
