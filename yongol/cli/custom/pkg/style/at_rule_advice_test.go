//ff:func feature=style type=test control=iteration dimension=1
//ff:what atRuleAdvice — 부분집합 밖 at-rule마다 대신 쓸 것을 알려 주는 조언을 고르는지 본다
package style

import (
	"strings"
	"testing"
)

func TestAtRuleAdvice(t *testing.T) {
	cases := []struct{ name, want string }{
		{"@utility", "one @apply of existing utilities"},
		{"@apply", "one @apply of existing utilities"},
		{"@keyframes", "animate-*"},
		{"@media", "variants in @apply"},
		{"@container", "variants in @apply"},
		{"@supports", "variants in @apply"},
		{"@variant", "variants in @apply"},
		{"@tailwind", `@import "tailwindcss"`},
		{"@config", "JavaScript configuration"},
		{"@plugin", "JavaScript configuration"},
		{"@font-face", "the subset is @import, @theme, @layer components and @custom-variant dark"},
		{"", "the subset is"},
	}
	for _, tc := range cases {
		if got := atRuleAdvice(tc.name); !strings.Contains(got, tc.want) {
			t.Errorf("atRuleAdvice(%q) = %q, want it to contain %q", tc.name, got, tc.want)
		}
	}
}
