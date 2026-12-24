//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what innermost — 오프셋을 포함하는(mustStart면 그 오프셋에서 시작하는) 가장 좁은 요소를 목록 순서와 무관하게 고른다
package postgres

import "testing"

func TestInnermost(t *testing.T) {
	elems := []element{
		{start: 0, end: 100, what: "outer"},
		{start: 10, end: 20, what: "inner"},
		{start: 5, end: 90, what: "middle"}, // wider than inner: must not replace it
		{start: 30, end: 40, what: "other"},
	}
	cases := []struct {
		name      string
		offset    int
		mustStart bool
		want      string
		found     bool
	}{
		{"inside nested", 15, false, "inner", true},
		{"inside middle only", 50, false, "middle", true},
		{"inside outer only", 95, false, "outer", true},
		{"outside all", 101, false, "", false},
		{"starts at inner", 10, true, "inner", true},
		{"starts at outer", 0, true, "outer", true},
		{"inside but starts nothing", 15, true, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			el, found := innermost(elems, c.offset, c.mustStart)
			if el.what != c.want || found != c.found {
				t.Errorf("got (%q, %v) want (%q, %v)", el.what, found, c.want, c.found)
			}
		})
	}
}
