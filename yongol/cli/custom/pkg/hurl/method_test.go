//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what method — 대문자 메서드(알려지지 않은 이름도), 글 끝은 회복 가능 "<EOF>", 소문자·빈 이름은 회복 불가(Did you mean 포함)
package hurl

import (
	"fmt"
	"testing"
)

func TestMethod(t *testing.T) {
	cases := []struct {
		text string
		want string // name|error|cursor
	}{
		{"GET http://a", "GET||1:4"},
		{"PATCH", "PATCH||1:6"},
		{"FOO /", "FOO||1:4"},
		{"PÜT /", "P||1:2"},
		{"", "|1:1 recoverable Parsing method: the HTTP method <<EOF>> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH|1:1"},
		{"get /", "|1:1 fatal Parsing method: the HTTP method <get> is not valid. Did you mean GET?|1:4"},
		{"Post /", "|1:1 fatal Parsing method: the HTTP method <Post> is not valid. Did you mean POST?|1:5"},
		{"1GET", "|1:1 fatal Parsing method: the HTTP method <> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH|1:1"},
		{"  GET", "|1:1 fatal Parsing method: the HTTP method <> is not valid. Valid values are GET, HEAD, POST, PUT, DELETE, CONNECT, OPTIONS, TRACE, PATCH|1:1"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		name, err := method(r)
		got := fmt.Sprintf("%s|%s|%d:%d", name, describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("method(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
