//ff:func feature=cli type=test control=sequence
//ff:what printDiagnostics — JSON이면 배열, 아니면 요약 줄
package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintDiagnostics(t *testing.T) {
	var j, txt bytes.Buffer
	printDiagnostics(&j, nil, true)
	printDiagnostics(&txt, nil, false)
	if strings.TrimSpace(j.String()) != "[]" || !strings.Contains(txt.String(), "check 0, lint 0") {
		t.Fatalf("json %q, text %q", j.String(), txt.String())
	}
}
