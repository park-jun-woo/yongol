//ff:func feature=manifest type=test control=sequence
//ff:what syntaxDiagnostic — 오류 글에서 줄 번호를 뽑고, 줄 번호가 없으면 0으로 둔다(열은 늘 0)
package manifest

import (
	"errors"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSyntaxDiagnostic(t *testing.T) {
	d := syntaxDiagnostic("m.yaml", errors.New("yaml: line 12: did not find expected key"))
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "m.yaml", Line: 12}, Code: CodeSyntax, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Message: "yaml: line 12: did not find expected key"}
	if !diagnostic.Equal(d, want) {
		t.Errorf("got %+v, want %+v", d, want)
	}
	if d := syntaxDiagnostic("m.yaml", errors.New("yaml: control characters are not allowed")); d.Line != 0 || d.Col != 0 || d.Code != CodeSyntax {
		t.Errorf("no line: %+v", d)
	}
	_, diags := Parse("m.yaml", []byte("\t- x\n"))
	expectDiags(t, diags, "MFP-002 0:0")
}
