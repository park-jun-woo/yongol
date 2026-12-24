//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what hurlFile — 빈 파일, 여러 항목과 끝의 빈 줄·주석, 항목의 회복 불가 오류, 항목 뒤 남은 글은 "expecting 'eof'"
package hurl

import (
	"fmt"
	"testing"
)

func TestHurlFile(t *testing.T) {
	cases := []struct {
		text string
		want string // entries (method url response?)|error
	}{
		{"", "[]|"},
		{"\n# only a comment\n\n", "[]|"},
		{"GET http://a\nHTTP 200\n\n# next\nPOST http://b\n\n# end\n\n", "[GET http://a true POST http://b false]|"},
		{"GET http://a\n???\n", "[]|2:1 fatal Parsing method: the HTTP method <> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH"},
		{"GET {{}}\n", "[]|1:7 fatal Parsing template variable: expecting a variable"},
	}
	for _, c := range cases {
		entries, err := hurlFile(testReader(c.text))
		var parts []string
		for _, e := range entries {
			parts = append(parts, fmt.Sprintf("%s %s %t", e.Request.Method, e.Request.URL, e.Response != nil))
		}
		got := fmt.Sprintf("%v|%s", parts, describeError(err))
		if got != c.want {
			t.Errorf("hurlFile(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
