//ff:func feature=tangdown type=test control=sequence
//ff:what opsDiag — 위치·문구를 받아 YGV-033 검사 수준 진단(조언 포함)을 만든다
package tangdown

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestOpsDiag(t *testing.T) {
	at := diagnostic.Pos{File: "f.md", Line: 2, Col: 3}
	got := opsDiag(at, "msg")
	if got.Pos != at || got.Message != "msg" || got.Code != CodeOpDocument || got.Level != diagnostic.LevelCheck || got.Phase != diagnostic.PhaseValidate || got.Advice == "" {
		t.Errorf("got %+v", got)
	}
}
