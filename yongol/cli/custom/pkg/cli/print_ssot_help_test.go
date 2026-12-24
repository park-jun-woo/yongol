//ff:func feature=cli type=test control=sequence
//ff:what printSSOTHelp — 하위 명령·PATH·--json, style만 --tailwind, 끝에 문법서 안내
package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintSSOTHelp(t *testing.T) {
	var b bytes.Buffer
	printSSOTHelp(&b, findSSOT("style"))
	out := b.String()
	if !strings.Contains(out, "yongl style check [선택 사항] PATH") || !strings.Contains(out, "--tailwind CLI") || !strings.HasSuffix(out, "문법은 yongl style grammar\n") {
		t.Errorf("style:\n%s", out)
	}
	b.Reset()
	printSSOTHelp(&b, findSSOT("ddl"))
	if strings.Contains(b.String(), "--tailwind") || !strings.Contains(b.String(), "--json") {
		t.Errorf("ddl:\n%s", b.String())
	}
}
