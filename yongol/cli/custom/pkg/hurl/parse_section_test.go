//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what section — 빈 줄·공백 뒤 구역 이름·종류·위치와 항목, 이름 회복 가능 실패, 줄 끝 오류, 표에 없는 이름(열+1), 항목 오류
package hurl

import (
	"fmt"
	"testing"
)

func TestSection(t *testing.T) {
	cases := []struct {
		text    string
		kinds   map[string]SectionKind
		nameErr errKind
		want    string // name kind pos params asserts|error|cursor
	}{
		{"\n# c\n  [Query]\na: 1\n", requestSectionKinds, errRequestSectionName, "Query query 3:3 1 0||5:1"},
		{"[Query] # note\n", requestSectionKinds, errRequestSectionName, "Query query 1:1 0 0||2:1"},
		{"[Asserts]\nstatus == 200", responseSectionKinds, errResponseSectionName, "Asserts asserts 1:1 0 1||2:14"},
		{"[1, 2]", requestSectionKinds, errRequestSectionName, "  0:0 0 0|1:3 recoverable Parsing literal: expecting ']'|1:3"},
		{"[]\n", requestSectionKinds, errRequestSectionName, "  0:0 0 0|1:1 recoverable Parsing literal: expecting 'a valid section name'|1:2"},
		{"[Query] x\n", requestSectionKinds, errRequestSectionName, "  0:0 0 0|1:9 fatal Parsing literal: expecting 'line_terminator'|1:10"},
		{"  [Foo]\n", requestSectionKinds, errRequestSectionName, "  0:0 0 0|1:4 fatal Parsing request section name: the section is not valid. Valid values are QueryStringParams, FormParams, MultipartFormData, Cookies, Options|2:1"},
		{"[Query]\n", responseSectionKinds, errResponseSectionName, "  0:0 0 0|1:2 fatal Parsing response section name: the section is not valid. Valid values are Captures or Asserts|2:1"},
		{"[Options]\nretri: 1\n", requestSectionKinds, errRequestSectionName, "Options options 1:1 0 0|2:1 fatal Parsing option: the option name is not valid. Did you mean retry?|2:8"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		s, err := parseSection(r, c.kinds, c.nameErr)
		got := fmt.Sprintf("%s %s %d:%d %d %d|%s|%d:%d", s.Name, s.Kind, s.Line, s.Col, len(s.Params), len(s.Asserts), describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("section(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
