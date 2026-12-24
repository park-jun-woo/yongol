//ff:func feature=style type=test control=sequence
//ff:what CSL-002 — radius·text·blur·spacing 크기 순서가 뒤집히면 보고하고 breakpoint는 CSV-006에 맡긴다
package style

import (
	"strings"
	"testing"
)

func TestStyle10ScaleOrder(t *testing.T) {
	src := "@theme {\n" +
		"  --radius-sm: 8px;\n" +
		"  --radius-md: 4px;\n" +
		"  --text-sm: 1rem;\n" +
		"  --text-lg: 0.875rem;\n" +
		"  --blur-xs: 4px;\n" +
		"  --blur-sm: 2px;\n" +
		"  --spacing-md: 2rem;\n" +
		"  --spacing-lg: 1rem;\n" +
		"  --breakpoint-sm: 40rem;\n" +
		"  --breakpoint-md: 30rem;\n" +
		"}\n"
	got := style10ScaleOrder(mustSet(t, src))
	expectFindings(t, got, "3:3", "5:3", "7:3", "9:3")
	if !strings.Contains(got[1].Message, "--text-lg (0.875rem) is not larger than --text-sm (1rem)") {
		t.Errorf("message = %q", got[1].Message)
	}

	if got := style10ScaleOrder(&Set{}); len(got) != 0 {
		t.Errorf("no sheet: %+v", got)
	}
}
