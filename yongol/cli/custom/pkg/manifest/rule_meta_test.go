//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what rule meta — codes.yaml의 규칙 메타: 규칙 코드에만 있고, 불변식·면제는 Go에 정의된 이름, 우선순위 대상은 살아 있는 규칙, 근거는 규칙과 은퇴 코드에
package manifest

import (
	"slices"
	"testing"
)

func TestRuleMeta(t *testing.T) {
	table := map[string]bool{}
	byCode := map[string]rule{}
	for _, r := range rules {
		table[string(r.ID)] = true
		byCode[string(r.ID)] = r
	}
	for _, c := range CodeInfos() {
		checkCodeMeta(t, c, table)
		r := byCode[c.Code]
		if !slices.EqualFunc(r.Except, c.Except, func(x Cond, name string) bool { return string(x) == name }) {
			t.Errorf("%s: TANGDOWN exemptions %v, catalog %v", c.Code, r.Except, c.Except)
		}
		got, want := ruleIDs(r.Supersedes), slices.Clone(c.Supersedes)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: TANGDOWN priorities %v, catalog %v", c.Code, got, want)
		}

	}
}
