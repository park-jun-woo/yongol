//ff:func feature=style type=test control=iteration dimension=1
//ff:what nodePath 시험 — NodePath가 주어지면 그것, 아니면 CLI가 든 .bin의 위 폴더
package style

import "testing"

func TestNodePath(t *testing.T) {
	cases := []struct {
		tw   Tailwind
		want string
	}{
		{Tailwind{CLI: "/work/node_modules/.bin/tailwindcss"}, "/work/node_modules"},
		{Tailwind{CLI: "/work/node_modules/.bin/tailwindcss", NodePath: "/other/node_modules"}, "/other/node_modules"},
	}
	for _, tc := range cases {
		if got := nodePath(tc.tw); got != tc.want {
			t.Errorf("nodePath(%+v) = %q, want %q", tc.tw, got, tc.want)
		}
	}
}
