//ff:func feature=style type=test control=sequence
//ff:what CSV-005 — breakpoint·container 이름공간마다 단위가 섞이면 보고하고, 앱 시트가 없으면 판정하지 않는다
package style

import (
	"strings"
	"testing"
)

func TestStyle08MixedUnits(t *testing.T) {
	set := mustSet(t, "@theme {\n  --breakpoint-sm: 40rem;\n  --breakpoint-md: 768px;\n  --container-sm: 20rem;\n  --container-md: 30em;\n  --radius-sm: 4px;\n  --radius-md: 1rem;\n}\n")
	got := style08MixedUnits(set)
	expectFindings(t, got, "3:3", "5:3")
	if !strings.Contains(got[0].Message, "--breakpoint-md is in px but --breakpoint-sm is in rem") {
		t.Errorf("message = %q", got[0].Message)
	}
	if !strings.Contains(got[1].Message, "--container-md is in em but --container-sm is in rem") {
		t.Errorf("message = %q", got[1].Message)
	}

	if got := style08MixedUnits(&Set{}); len(got) != 0 {
		t.Errorf("no sheet: %+v", got)
	}
}
