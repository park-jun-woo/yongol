//ff:func feature=tangdown type=test control=sequence
//ff:what tangdownDiag — tangdown 진단의 코드·문구·수준·끝을 그대로 두고, 단계와 고치는 법을 채우며, 열이 없으면 줄의 첫 비공백 바이트
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestTangdownDiag(t *testing.T) {
	src := []byte("x\n  - y\n")
	warn := tangdownDiag(diagnostic.Diagnostic{Code: "TGL-005", Level: diagnostic.LevelLint, Pos: diagnostic.Pos{File: "a/B.md", Line: 2}, Message: "w"}, src, diagnostic.PhaseValidate)
	if !diagnostic.Equal(warn, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "a/B.md", Line: 2, Col: 3}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: "TGL-005", Message: "w", Advice: "See TGL-005 in the tangdown repository DIAGNOSTICS.ko.md (grammar: TANGEUL.ko.md)"}) {
		t.Errorf("warning = %+v", warn)
	}
	err := tangdownDiag(diagnostic.Diagnostic{Code: "TGV-030", Level: diagnostic.LevelCheck, Pos: diagnostic.Pos{File: "a/B.md", Line: 2, Col: 5}, End: diagnostic.Pos{Line: 2, Col: 9}, Message: "e"}, src, diagnostic.PhaseValidate)
	if !diagnostic.Equal(err, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "a/B.md", Line: 2, Col: 5}, End: diagnostic.Pos{Line: 2, Col: 9}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: "TGV-030", Message: "e", Advice: "See TGV-030 in the tangdown repository DIAGNOSTICS.ko.md (grammar: TANGEUL.ko.md)"}) {
		t.Errorf("error = %+v", err)
	}
}
