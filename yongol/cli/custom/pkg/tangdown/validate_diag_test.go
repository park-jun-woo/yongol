//ff:func feature=tangdown type=test control=sequence
//ff:what validateDiag — V 코드는 check, L 코드는 lint, 검증 단계
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestValidateDiag(t *testing.T) {
	at := diagnostic.Pos{File: "f", Line: 2, Col: 1}
	v := validateDiag(at, CodeStateEdges, "m", "a")
	l := validateDiag(at, CodeUnusedTransition, "m", "a")
	if v.Level != diagnostic.LevelCheck || l.Level != diagnostic.LevelLint || v.Phase != diagnostic.PhaseValidate || v.Pos != at || v.Message != "m" || v.Advice != "a" {
		t.Errorf("validateDiag = %+v, %+v", v, l)
	}
}
