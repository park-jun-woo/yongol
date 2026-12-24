//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what optionalBody — 본문이 있으면 포인터, 없으면 nil과 처음 자리로 되돌림(빈 줄 포함), 회복 불가 오류는 그대로
package hurl

import (
	"fmt"
	"testing"
)

func TestOptionalBody(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"```\nx\n```\nHTTP 200", "1:1 multiline \"x\\n\"", "4:1"},
		{"\n\n`b`\n", "3:1 string \"b\"", "4:1"},
		{"GET http://x", "none", "1:1"},
		{"\n\nHTTP 200\n", "none", "1:1"},
		{"", "none", "1:1"},
		{"{\"a\": 1} x", "1:10 fatal Parsing literal: expecting 'line_terminator'", "1:11"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := optionalBody(r)
		got := describeError(err)
		if v != nil {
			got = fmt.Sprintf("%d:%d %s %q", v.Line, v.Col, v.Kind, v.Template.String())
		}
		if err == nil && v == nil {
			got = "none"
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("optionalBody(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
