//ff:func feature=cli type=test control=sequence
//ff:what printDiagnostic — 진단 줄, 들여쓴 fix 줄(Advice 또는 codes.yaml fix, 여러 줄은 네 칸 들여 잇는다), 근거마다 basis 줄. 제안이 없으면 fix 줄 없음
package cli

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintDiagnostic(t *testing.T) {
	var b strings.Builder
	d := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 2}, Level: diagnostic.LevelCheck, Code: "CSV-012", Message: "bad", Advice: "one\ntwo\n", Basis: []string{"tailwind: x\ny"}}
	printDiagnostic(&b, d, nil)
	if want := "a:1:2: CSV-012 [check]: bad\n  fix: one\n    two\n  basis: tailwind: x\n    y\n"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
	b.Reset()
	printDiagnostic(&b, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "a"}, Level: diagnostic.LevelLint, Code: "FTL-001", Message: "meh"}, map[string]string{})
	if want := "a:0:0: FTL-001 [lint]: meh\n"; b.String() != want {
		t.Errorf("no fix: %q", b.String())
	}
}
