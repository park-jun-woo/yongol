//ff:func feature=features type=test-helper control=iteration dimension=1
//ff:what expectDiags — 진단의 코드·줄·열이 기대("FTP-003 3:5")와 순서까지 같고, 수준·단계(P→parse, V→validate)가 코드 글자와 맞는지 본다
package features

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// expectDiags asserts that diags are exactly want, each "CODE line:col", in
// order. Each must also carry the level its code letter demands and a phase:
// parse for P, validate for V, either for L (the stage that reported it).
func expectDiags(t *testing.T, diags []diagnostic.Diagnostic, want ...string) {
	t.Helper()
	if len(diags) != len(want) {
		t.Fatalf("got %d diagnostics %v, want %v", len(diags), diags, want)
	}
	for i, d := range diags {
		if got := fmt.Sprintf("%s %d:%d", d.Code, d.Line, d.Col); got != want[i] {
			t.Errorf("diagnostic %d: %q, want %q (%s)", i, got, want[i], d.Message)
		}
		if level, _ := diagnostic.CodeLevel(d.Code); d.Level != level {
			t.Errorf("diagnostic %d %s: level %q, want %q", i, d.Code, d.Level, level)
		}
		if want, fixed := map[byte]diagnostic.Phase{'P': diagnostic.PhaseParse, 'V': diagnostic.PhaseValidate}[d.Code[2]]; d.Phase == "" || fixed && d.Phase != want {
			t.Errorf("diagnostic %d %s: phase %q", i, d.Code, d.Phase)
		}
	}
}
