//ff:func feature=style type=test control=sequence
//ff:what componentsContrast — 컴포넌트 순서대로 대비 발견을 잇고, 컴포넌트가 없으면 발견도 없다
package style

import (
	"strings"
	"testing"
)

func TestComponentsContrast(t *testing.T) {
	s := mustParse(t, "@theme {\n"+
		"  --color-white: #ffffff;\n"+
		"  --color-blue: #3b82f6;\n"+
		"  --color-ink: #1c1b17;\n"+
		"}\n"+
		"@layer components {\n"+
		"  .a { @apply bg-blue text-white; }\n"+
		"  .b { @apply bg-white text-ink; }\n"+
		"  .c { @apply bg-ink text-blue hover:text-ink; }\n"+
		"}\n")
	th := theme{Tokens: s.Tokens}
	got := componentsContrast(th, s.Components)
	expectFindings(t, got, "7:23", "9:32")
	if !strings.HasPrefix(got[1].Message, ".c [hover]: hover:text-ink") {
		t.Errorf("message = %q", got[1].Message)
	}
	expectFindings(t, componentsContrast(th, nil))
}
