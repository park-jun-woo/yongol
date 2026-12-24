//ff:func feature=style type=test control=sequence
//ff:what contrastFindings — 바탕·hover·dark·dark:hover 맥락마다 대체 규칙으로 짝을 맞춰 미달 맥락만 보고한다
package style

import (
	"strings"
	"testing"
)

func TestContrastFindings(t *testing.T) {
	s := mustParse(t, "@theme {\n"+
		"  --color-white: #ffffff;\n"+
		"  --color-black: #000000;\n"+
		"  --color-blue: #3b82f6;\n"+
		"  --color-ink: #1c1b17;\n"+
		"}\n"+
		"@layer components {\n"+
		"  .btn { @apply bg-blue text-white dark:bg-black dark:text-ink dark:hover:text-white hover:bg-ink text-primary; }\n"+
		"  .plain { @apply p-4; }\n"+
		"}\n")
	th := theme{Tokens: s.Tokens}
	got := contrastFindings(th, s.Components[0])
	expectFindings(t, got, "8:25", "8:50")
	if !strings.HasPrefix(got[0].Message, ".btn: text-white (#ffffff) on bg-blue (#3b82f6) has contrast 3.68:1") {
		t.Errorf("message = %q", got[0].Message)
	}
	if !strings.HasPrefix(got[1].Message, ".btn [dark]: dark:text-ink (#1c1b17) on dark:bg-black (#000000) has contrast 1.22:1, below 4.5:1") {
		t.Errorf("message = %q", got[1].Message)
	}
	if got := contrastFindings(th, s.Components[1]); len(got) != 0 {
		t.Errorf("no color utilities: %+v", got)
	}
}
