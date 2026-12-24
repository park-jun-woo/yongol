//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineJSON — ```json 여러 줄 글(언어 json, 속성, 내용)과 json이 아닐 때 회복 가능한 실패
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineJSON(t *testing.T) {
	cases := []struct {
		in   string
		want string
		at   string
	}{
		{"json\n{\"a\": {{v}}}\n```", "multiline json [] 2:1 3 \"{\\\"a\\\": {{v}}}\\n\"", "3:4"},
		{"json,escape\n\\\"\n```", "multiline json [escape] 2:1 1 \"\\\"\\n\"", "3:4"},
		{"xml\n<a/>\n```", "1:1 recoverable Parsing literal: expecting 'json'", "1:1"},
		{"jsonx\n", "1:5 fatal Parsing multiline: Invalid attribute x", "1:6"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := multilineJSON(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%s %s [%s] %d:%d %d %q", v.Kind, v.Lang, strings.Join(v.Attributes, " "), v.Template.Line, v.Template.Col, len(v.Template.Parts), v.Template.String())
		}
		if at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col); got != c.want || at != c.at {
			t.Errorf("multilineJSON(%q) = %s, cursor %s; want %s, cursor %s", c.in, got, at, c.want, c.at)
		}
	}
}
