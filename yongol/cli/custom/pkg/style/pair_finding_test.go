//ff:func feature=style type=test control=iteration dimension=1
//ff:what pairFinding — 맥락의 글자·바탕 색 대비가 AA(4.5:1, 큰 글자 3:1)에 못 미치면 글자 유틸리티 위치에 보고하고 disabled·한쪽 없음·반투명·계산 못 하는 색은 판정하지 않는다
package style

import (
	"fmt"
	"strings"
	"testing"
)

func TestPairFinding(t *testing.T) {
	s := mustParse(t, "@theme {\n"+
		"  --color-white: #FFFFFF;\n"+
		"  --color-blue: #3B82F6;\n"+
		"  --color-ink: #1C1B17;\n"+
		"  --color-gold: #FDB801;\n"+
		"  --color-half: #ffffff80;\n"+
		"  --color-mist: lab(50% 0 0);\n"+
		"  --text-2xl: 24px;\n"+
		"}\n"+
		"@layer components {\n"+
		"  .btn { @apply bg-blue text-white; }\n"+
		"  .gold { @apply bg-gold text-ink; }\n"+
		"  .big { @apply bg-blue text-white text-2xl; }\n"+
		"  .ghost { @apply bg-blue text-half; }\n"+
		"  .lone { @apply bg-blue; }\n"+
		"  .fog { @apply bg-mist text-white; }\n"+
		"  .tl { @apply text-white; }\n"+
		"}\n")
	cases := []struct {
		comp int
		ctx  string
		pos  string // "" = no finding
		msg  string
	}{
		{0, "", "11:25", ".btn: text-white (#FFFFFF) on bg-blue (#3B82F6) has contrast 3.68:1, below 4.5:1"},
		{0, "hover", "11:25", ".btn [hover]: text-white (#FFFFFF) on bg-blue (#3B82F6) has contrast 3.68:1, below 4.5:1"},
		{0, "disabled", "", ""},
		{0, "dark:group-disabled", "", ""},
		{1, "", "", ""},
		{2, "", "", ""},
		{3, "", "", ""},
		{4, "", "", ""},
		{5, "", "", ""},
		{6, "", "", ""},
	}
	colors := tokenValues(s.Tokens, "color")
	for _, tc := range cases {
		c := s.Components[tc.comp]
		f, ok := pairFinding(theme{Tokens: s.Tokens}, c, tc.ctx, prefixed(c, "bg-", colors), prefixed(c, "text-", colors))
		got := ""
		if ok {
			got = fmt.Sprintf("%d:%d", f.Pos.Line, f.Pos.Col)
		}
		if got != tc.pos || f.Message != tc.msg || ok != strings.Contains(f.Advice, "WCAG AA") {
			t.Errorf(".%s %q: %q %q (advice %q), want %q %q", c.Name, tc.ctx, got, f.Message, f.Advice, tc.pos, tc.msg)
		}
	}
}
