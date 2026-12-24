//ff:func feature=cli type=test control=sequence
//ff:what printText — 진단 한 줄씩, 그 아래 fix 줄(Advice 있으면 그것, 없으면 codes.yaml fix), 요약 줄
package cli

import (
	"bytes"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintText(t *testing.T) {
	var b bytes.Buffer
	printText(&b, []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 2}, Level: diagnostic.LevelCheck, Code: "FTP-002", Message: "bad", Advice: "close it"},
		{Pos: diagnostic.Pos{File: "a", Line: 3}, Level: diagnostic.LevelLint, Code: "FTL-001", Message: "meh"},
	})
	want := "a:1:2: FTP-002 [check]: bad\n  fix: close it\na:3:0: FTL-001 [lint]: meh\n  fix: " + codeFixes()["FTL-001"] + "\ncheck 1, lint 1\n"
	if b.String() != want {
		t.Errorf("got %q", b.String())
	}
}
