//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what multilineAttributes — escape·novariable 목록, 공백·쉼표 처리, 줄 끝·글 끝에서 멈춤, 틀린 이름은 회복 불가
package hurl

import (
	"fmt"
	"strings"
	"testing"
)

func TestMultilineAttributes(t *testing.T) {
	cases := []struct {
		in    string
		attrs string
		err   string
		at    string
	}{
		{"\n", "", "", "1:1"},
		{"", "", "", "1:1"},
		{"\r\n", "", "", "1:1"},
		{"  escape\n", "escape", "", "1:9"},
		{"escape", "escape", "", "1:7"},
		{"escape,novariable\r\n", "escape|novariable", "", "1:18"},
		{" escape , novariable \nx", "escape|novariable", "", "1:22"},
		{"escape,\n", "escape", "", "1:8"},
		{"novariable,escape,escape\n", "novariable|escape|escape", "", "1:25"},
		{"foo\n", "", "1:1 fatal Parsing multiline: Invalid attribute foo", "1:4"},
		{"escape,bad\n", "", "1:8 fatal Parsing multiline: Invalid attribute bad", "1:11"},
		{",escape\n", "", "1:1 fatal Parsing multiline: Invalid attribute ", "1:1"},
		{"  Escape\n", "", "1:3 fatal Parsing multiline: Invalid attribute Escape", "1:9"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := multilineAttributes(r)
		at := fmt.Sprintf("%d:%d", r.here().Line, r.here().Col)
		if a := strings.Join(got, "|"); a != c.attrs || describeError(err) != c.err || at != c.at {
			t.Errorf("multilineAttributes(%q) = %q, %q, cursor %s; want %q, %q, cursor %s", c.in, a, describeError(err), at, c.attrs, c.err, c.at)
		}
	}
}
