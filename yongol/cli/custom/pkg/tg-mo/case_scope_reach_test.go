//ff:func feature=tgmo type=test control=sequence
//ff:what caseScope.reach — 판정 노드를 따라 자원 문서의 키 사안에 닿으면 그 테이블; 흐름 문서 사안·다른 패키지·이미 본 사안은 아님
package tgmo

import "testing"

func TestCaseScopeReach(t *testing.T) {
	cs, d := scopeFixture(t, "`response`.`NoContent` 한다")
	keys := map[string]bool{transitionKey("posts", "행 있음"): true, transitionKey("post", "공유"): true}
	cases := []struct {
		alias, name string
		want        bool
	}{
		{"", "내 판정", true},
		{"자원", "위임", true},
		{"자원", "행 있음", true},
		{"", "무관", false},
		{"", "공유", false},
		{"외부", "행 있음", false},
		{"", "없는 사안", false},
	}
	for _, c := range cases {
		out := map[string]bool{}
		cs.reach(d, c.alias, c.name, keys, map[string]bool{}, out)
		if out["posts"] != c.want || len(out) > 1 {
			t.Errorf("%s.%s: %v", c.alias, c.name, out)
		}
	}
	out := map[string]bool{}
	cs.reach(d, "자원", "행 있음", keys, map[string]bool{"services\x00행 있음": true}, out)
	if len(out) != 0 {
		t.Fatalf("seen: %v", out)
	}
}
