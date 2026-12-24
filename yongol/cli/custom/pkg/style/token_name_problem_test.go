//ff:func feature=style type=test control=iteration dimension=1
//ff:what tokenNameProblem — 네임스페이스 없음·초기화 꼴·키 없음·키 꼴·모르는 하위 속성마다 알맞은 문제를, 정상 이름은 ""를 돌려주는가
package style

import (
	"strings"
	"testing"
)

func TestTokenNameProblem(t *testing.T) {
	cases := []struct{ name, want string }{
		{"--brand", "--brand is in no Tailwind v4 theme namespace"},
		{"--*", ""},
		{"--color-*--x", "--color-*--x is not a namespace reset (write --color-*: initial)"},
		{"--color-*", ""},
		{"--color", "--color has no key (write --color-<name>)"},
		{"--spacing", ""},
		{"--blur", ""},
		{"--color-Primary", `key "Primary" of --color-Primary is not lowercase kebab-case`},
		{"--color-a_b", "is not lowercase kebab-case"},
		{"--text-xl--line-height", ""},
		{"--font-sans--font-feature-settings", ""},
		{"--text-xl--foo", "--text-xl--foo: --foo is not a sub-property Tailwind reads for --text-*"},
		{"--color-a--line-height", "--line-height is not a sub-property Tailwind reads for --color-*"},
		{"--color-primary", ""},
		{"--font-weight-bold", ""},
	}
	for _, tc := range cases {
		ns, key, sub, reset := classify(tc.name)
		got := tokenNameProblem(Token{Name: tc.name, Namespace: ns, Key: key, Sub: sub, Reset: reset})
		if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
			t.Errorf("tokenNameProblem(%s) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
