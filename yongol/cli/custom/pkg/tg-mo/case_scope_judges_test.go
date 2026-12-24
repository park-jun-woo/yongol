//ff:func feature=tgmo type=test control=sequence
//ff:what caseScope.judges — 같은 폴더·.. 자원 문서의 사안, 판정 쓰는 노드를 따라가고, 다른 패키지·없는 사안은 읽는 것으로
package tgmo

import "testing"

func TestCaseScopeJudges(t *testing.T) {
	cs, d := scopeFixture(t, "`response`.`NoContent` 한다")
	cases := []struct {
		alias, name string
		want        bool
	}{
		{"", "공유", true},
		{"", "무관", false},
		{"", "내 판정", true},
		{"자원", "행 있음", true},
		{"자원", "위임", true},
		{"외부", "아무", true},
		{"", "없는 사안", true},
	}
	for _, c := range cases {
		if got := cs.judges(d, c.alias, c.name, "posts", map[string]bool{}); got != c.want {
			t.Errorf("%s.%s: %v", c.alias, c.name, got)
		}
	}
	if cs.judges(d, "", "무관", "posts", map[string]bool{"services/post\x00무관": true}) {
		t.Fatal("seen")
	}
}
