//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what sectionItems — 구역 종류별로 알맞은 항목 목록을 채우고, 모르는 종류는 아무것도 읽지 않으며, 항목 오류를 돌려준다
package hurl

import (
	"fmt"
	"testing"
)

func TestSectionItems(t *testing.T) {
	cases := []struct {
		kind SectionKind
		text string
		want string // params multipart options captures asserts|error|cursor
	}{
		{SectionQuery, "a: 1\nb: 2\n[Form]\n", "2 0 0 0 0||3:1"},
		{SectionForm, "x: y\n", "1 0 0 0 0||2:1"},
		{SectionCookies, "c: v", "1 0 0 0 0||1:5"},
		{SectionBasicAuth, "user: pass\nother: x\n", "1 0 0 0 0||2:1"},
		{SectionBasicAuth, "[Query]\n", "0 0 0 0 0||1:1"},
		{SectionMultipart, "f: file,a.txt;\nv: 1\n", "0 2 0 0 0||3:1"},
		{SectionOptions, "insecure: true\nretry: 3\n", "0 0 2 0 0||3:1"},
		{SectionCaptures, "id: jsonpath \"$.id\"\n", "0 0 0 1 0||2:1"},
		{SectionAsserts, "status == 200\nbody contains \"x\"\n", "0 0 0 0 2||3:1"},
		{SectionKind("other"), "a: 1\n", "0 0 0 0 0||1:1"},
		{SectionOptions, "insecure: true\nretri: 3\n", "0 0 1 0 0|2:1 fatal Parsing option: the option name is not valid. Did you mean retry?|2:8"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		s := Section{Kind: c.kind}
		err := sectionItems(r, &s)
		got := fmt.Sprintf("%d %d %d %d %d|%s|%d:%d", len(s.Params), len(s.Multipart), len(s.Options), len(s.Captures), len(s.Asserts), describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("sectionItems(%s, %q) = %q, want %q", c.kind, c.text, got, c.want)
		}
	}
}
