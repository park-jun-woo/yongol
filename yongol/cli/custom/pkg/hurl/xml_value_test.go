//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what xmlValue — "<"로 시작하는 XML 본문(원문 Text, 다바이트 커서), "<"가 아니면 회복 가능, 틀린 XML은 마지막 읽은 글자에서 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestXMLValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"<a>x</a>\nrest", "1:1 xml \"<a>x</a>\"", "1:9"},
		{"<a>é</a> # c", "1:1 xml \"<a>é</a>\"", "1:10"},
		{"<?xml version=\"1.0\"?>\n<r><i/></r>\n", "1:1 xml \"<?xml version=\\\"1.0\\\"?>\\n<r><i/></r>\"", "2:12"},
		{"x", "1:1 recoverable Parsing XML: invalid XML", "1:1"},
		{"", "1:1 recoverable Parsing XML: invalid XML", "1:1"},
		{"<a><b>\n", "1:7 fatal Parsing XML: invalid XML", "1:1"},
		{"<a></b>", "1:7 fatal Parsing XML: invalid XML", "1:1"},
		{"<a>é", "1:4 fatal Parsing XML: invalid XML", "1:1"},
		{"<", "1:1 fatal Parsing XML: invalid XML", "1:1"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := xmlValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Text)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("xmlValue(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
