//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what ignoreRepeatedSections — 같은 종류의 둘째 구역부터 HUP-003 진단(첫 구역 이름과 무시된 구역 이름, 위치)
package hurl

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestIgnoreRepeatedSections(t *testing.T) {
	at := func(line int, name string, kind SectionKind) Section {
		return Section{Pos: diagnostic.Pos{File: "t.hurl", Line: line, Col: 1}, Name: name, Kind: kind}
	}
	cases := []struct {
		name     string
		sections []Section
		want     string
	}{
		{"none", nil, "[]"},
		{"distinct kinds", []Section{at(1, "Query", SectionQuery), at(3, "Form", SectionForm)}, "[]"},
		{"alias", []Section{at(1, "Query", SectionQuery), at(3, "QueryStringParams", SectionQuery)},
			"[t.hurl:3:1: HUP-003 [check]: Hurl 6.0.0 uses only the first [Query] section and ignores this [QueryStringParams] section]"},
		{"three asserts", []Section{at(1, "Asserts", SectionAsserts), at(2, "Captures", SectionCaptures), at(4, "Asserts", SectionAsserts), at(6, "Asserts", SectionAsserts)},
			"[t.hurl:4:1: HUP-003 [check]: Hurl 6.0.0 uses only the first [Asserts] section and ignores this [Asserts] section t.hurl:6:1: HUP-003 [check]: Hurl 6.0.0 uses only the first [Asserts] section and ignores this [Asserts] section]"},
	}
	for _, c := range cases {
		r := testReader("")
		ignoreRepeatedSections(r, c.sections)
		if got := fmt.Sprint(*r.ignored); got != c.want {
			t.Errorf("%s: ignored = %q, want %q", c.name, got, c.want)
		}
	}
}
