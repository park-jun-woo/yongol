//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what body — 빈 줄 건너뛰고 본문 종류(여러 줄, `글`, JSON, XML, base64, hex, file) 고르기와 줄 끝, 본문 없음은 회복 가능, 줄 끝 오류는 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestBody(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"\n# c\n  ```\nx\n```\nnext", "3:3 multiline \"x\\n\"", "6:1"},
		{"`abc` # c\nnext", "1:1 string \"abc\"", "2:1"},
		{"{\"a\": 1}\nnext", "1:1 json object", "2:1"},
		{"[1, 2]", "1:1 json array", "1:7"},
		{"<a/>  \r\nnext", "1:1 xml <a/>", "2:1"},
		{"base64,AAAA;\n", "1:1 base64 AAAA", "2:1"},
		{"hex,0aff;\n", "1:1 hex 0aff", "2:1"},
		{"file,a.txt;\n", "1:1 file \"a.txt\"", "2:1"},
		{"GET http://x\n", "1:1 recoverable Parsing literal: expecting 'file'", "1:1"},
		{"\n\n", "3:1 recoverable Parsing literal: expecting 'file'", "3:1"},
		{"{\"a\": 1} x\n", "1:10 fatal Parsing literal: expecting 'line_terminator'", "1:11"},
		{"```json\nabc", "2:4 fatal Parsing literal: expecting '```'", "2:4"},
		{"hex,abc;\n", "1:8 fatal Parsing hex bytearray: expecting an even number of hex digits", "1:8"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := body(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %s", v.Line, v.Col, v.Kind, v.Text)
		}
		if err == nil && v.Template != nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Template.String())
		}
		if err == nil && v.JSON != nil {
			got = fmt.Sprintf("%d:%d %s %s", v.Line, v.Col, v.Kind, v.JSON.Kind)
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("body(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
