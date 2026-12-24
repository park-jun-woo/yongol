//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what version — "HTTP"(뒤 공백·탭)와 HTTP/1.0·/1.1·/2·/3·/*, "HTTP"가 없으면 회복 가능, 틀린 버전·글 끝은 시작 위치에서 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestVersion(t *testing.T) {
	const bad = "Parsing version: HTTP version must be HTTP, HTTP/1.0, HTTP/1.1 or HTTP/2"
	cases := []struct {
		text string
		want string // version|error|cursor
	}{
		{"HTTP 200", "HTTP||1:5"},
		{"HTTP\t200", "HTTP||1:5"},
		{"HTTP/1.0 200", "HTTP/1.0||1:9"},
		{"HTTP/1.1 200", "HTTP/1.1||1:9"},
		{"HTTP/2 200", "HTTP/2||1:7"},
		{"HTTP/3 200", "HTTP/3||1:7"},
		{"HTTP/* 200", "HTTP/*||1:7"},
		{"HTTP/2.0 200", "HTTP/2||1:7"},
		{"HTTP/4 200", "|1:1 fatal " + bad + "|1:5"},
		{"HTTP/1.2 200", "|1:1 fatal " + bad + "|1:5"},
		{"HTTPS 200", "|1:1 fatal " + bad + "|1:5"},
		{"HTTP", "|1:1 fatal " + bad + "|1:5"},
		{"http 200", "|1:1 recoverable Parsing literal: expecting 'HTTP'|1:1"},
		{"GET /", "|1:1 recoverable Parsing literal: expecting 'HTTP'|1:1"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		v, err := version(r)
		got := fmt.Sprintf("%s|%s|%d:%d", v, describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("version(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
