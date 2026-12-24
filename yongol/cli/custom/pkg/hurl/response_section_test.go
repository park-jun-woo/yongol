//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what responseSection — [Captures]·[Asserts]와 그 항목, 요청 구역 이름·틀린 이름은 응답 구역 이름 오류(Did you mean 포함)
package hurl

import (
	"fmt"
	"testing"
)

func TestResponseSection(t *testing.T) {
	cases := []struct {
		text string
		want string // name kind pos captures asserts|error
	}{
		{"[Asserts]\nstatus == 200\n", "Asserts asserts 1:1 0 1|"},
		{"  [Captures]\nid: header \"X\"\n", "Captures captures 1:3 1 0|"},
		{"[Capture]\n", "  0:0 0 0|1:2 fatal Parsing response section name: the section is not valid. Did you mean Captures?"},
		{"[Query]\n", "  0:0 0 0|1:2 fatal Parsing response section name: the section is not valid. Valid values are Captures or Asserts"},
		{"[\"a\"]", "  0:0 0 0|1:1 recoverable Parsing literal: expecting 'a valid section name'"},
	}
	for _, c := range cases {
		s, err := responseSection(testReader(c.text))
		got := fmt.Sprintf("%s %s %d:%d %d %d|%s", s.Name, s.Kind, s.Line, s.Col, len(s.Captures), len(s.Asserts), describeError(err))
		if got != c.want {
			t.Errorf("responseSection(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
