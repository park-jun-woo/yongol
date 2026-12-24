//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what entry — 요청과 선택적 응답(없으면 nil, 다음 요청 앞에서 멈춤), 요청 오류(회복 가능 그대로), 응답의 회복 불가 오류
package hurl

import (
	"fmt"
	"testing"
)

func TestEntry(t *testing.T) {
	cases := []struct {
		text string
		want string // method url response|error|cursor
	}{
		{"GET http://a\n", "GET http://a <nil>||2:1"},
		{"GET http://a\nHTTP 200\n", "GET http://a HTTP 200 2:1||3:1"},
		{"GET http://a\n\nGET http://b\nHTTP 200\n", "GET http://a <nil>||2:1"},
		{"", "  <nil>|1:1 recoverable Parsing method: the HTTP method <<EOF>> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH|1:1"},
		{"GET http://a\nHTTP/9 200\n", "  <nil>|2:1 fatal Parsing version: HTTP version must be HTTP, HTTP/1.0, HTTP/1.1 or HTTP/2|2:5"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		e, err := parseEntry(r)
		resp := "<nil>"
		if e.Response != nil {
			resp = fmt.Sprintf("%s %d %d:%d", e.Response.Version, e.Response.Status, e.Response.Line, e.Response.Col)
		}
		got := fmt.Sprintf("%s %s %s|%s|%d:%d", e.Request.Method, e.Request.URL, resp, describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("entry(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
