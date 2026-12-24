//ff:func feature=style type=test control=iteration dimension=1
//ff:what resolve — dark:hover → dark → 바탕 순으로 마지막 변형을 떼며 대체하고 바탕도 없으면 실패한다
package style

import "testing"

func TestResolve(t *testing.T) {
	full := map[string]Utility{"": {Text: "base"}, "dark": {Text: "d"}, "dark:hover": {Text: "dh"}}
	noBase := map[string]Utility{"dark": {Text: "d"}}
	cases := []struct {
		m    map[string]Utility
		ctx  string
		want string
		ok   bool
	}{
		{full, "dark:hover", "dh", true},
		{full, "dark:focus", "d", true},
		{full, "dark", "d", true},
		{full, "hover", "base", true},
		{full, "md:dark:focus", "base", true},
		{full, "", "base", true},
		{noBase, "dark:hover", "d", true},
		{noBase, "hover", "", false},
		{noBase, "", "", false},
		{nil, "dark", "", false},
	}
	for _, tc := range cases {
		if u, ok := resolve(tc.m, tc.ctx); u.Text != tc.want || ok != tc.ok {
			t.Errorf("resolve(%v, %q) = %q, %v; want %q, %v", tc.m, tc.ctx, u.Text, ok, tc.want, tc.ok)
		}
	}
}
