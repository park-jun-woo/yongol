//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what duplicateSection — 같은 철자의 둘째 구역 위치에서 회복 불가 오류, 다른 철자의 같은 종류([Query]와 [QueryStringParams])는 허용
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDuplicateSection(t *testing.T) {
	at := func(line int, name string) Section {
		return Section{Pos: diagnostic.Pos{File: "t.hurl", Line: line, Col: 1}, Name: name}
	}
	cases := []struct {
		name     string
		sections []Section
		want     string
	}{
		{"none", nil, ""},
		{"distinct", []Section{at(1, "Query"), at(3, "Form"), at(5, "Options")}, ""},
		{"same kind other spelling", []Section{at(1, "Query"), at(3, "QueryStringParams")}, ""},
		{"duplicate", []Section{at(1, "Query"), at(3, "Form"), at(5, "Query")}, "5:1 fatal Parsing section: the section is already defined"},
		{"first duplicate wins", []Section{at(1, "Form"), at(3, "Form"), at(5, "Form")}, "3:1 fatal Parsing section: the section is already defined"},
	}
	for _, c := range cases {
		if got := describeError(duplicateSection(c.sections)); got != c.want {
			t.Errorf("%s: duplicateSection = %q, want %q", c.name, got, c.want)
		}
	}
}
