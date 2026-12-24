//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what sectionName — "[이름]" 읽기(유니코드 이름, "[" 없음·빈 이름·"]" 없음은 회복 가능, 멈춘 위치)
package hurl

import (
	"fmt"
	"testing"
)

func TestSectionName(t *testing.T) {
	cases := []struct {
		text string
		want string // name|error|cursor
	}{
		{"[Query]\na: 1", "Query||1:8"},
		{"[Asserts]", "Asserts||1:10"},
		{"[Ünïcode1]", "Ünïcode1||1:13"},
		{"x", "|1:1 recoverable Parsing literal: expecting '['|1:1"},
		{"", "|1:1 recoverable Parsing literal: expecting '['|1:1"},
		{"  [Query]", "|1:1 recoverable Parsing literal: expecting '['|1:1"},
		{"[]", "|1:1 recoverable Parsing literal: expecting 'a valid section name'|1:2"},
		{"[1, 2]", "|1:3 recoverable Parsing literal: expecting ']'|1:3"},
		{"[Query Params]", "|1:7 recoverable Parsing literal: expecting ']'|1:7"},
		{"[Captures", "|1:10 recoverable Parsing literal: expecting ']'|1:10"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		name, err := sectionName(r)
		got := fmt.Sprintf("%s|%s|%d:%d", name, describeError(err), r.here().Line, r.here().Col)
		if got != c.want {
			t.Errorf("sectionName(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
