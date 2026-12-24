//ff:func feature=style type=test control=sequence
//ff:what CSV-006 — breakpoint·container 크기 순서가 뒤집히면 보고하고, 같은 토큰을 다시 선언하면 마지막 값으로 판정한다
package style

import (
	"strings"
	"testing"
)

func TestStyle09BreakpointOrder(t *testing.T) {
	set := mustSet(t, "@theme {\n  --breakpoint-sm: 40rem;\n  --breakpoint-md: 30rem;\n  --container-md: 20rem;\n  --container-lg: 20rem;\n  --radius-sm: 8px;\n  --radius-md: 4px;\n}\n")
	got := style09BreakpointOrder(set)
	expectFindings(t, got, "3:3", "5:3")
	if !strings.Contains(got[0].Message, "--breakpoint-md (30rem) is not larger than --breakpoint-sm (40rem)") {
		t.Errorf("message = %q", got[0].Message)
	}
	if !strings.Contains(got[1].Message, "--container-lg (20rem) is not larger than --container-md (20rem)") {
		t.Errorf("message = %q", got[1].Message)
	}

	last := rbSet(t, "@theme {\n  --breakpoint-sm: 40rem;\n  --breakpoint-md: 48rem;\n  --breakpoint-lg: 64rem;\n  --breakpoint-lg: 40rem;\n}\n")
	got = style09BreakpointOrder(last)
	expectFindings(t, got, "5:3")
	if got[0].Pos.File != "specs/style.css" || got[0].Message != "--breakpoint-lg (40rem) is not larger than --breakpoint-md (48rem)" {
		t.Errorf("finding = %+v", got[0])
	}
}
