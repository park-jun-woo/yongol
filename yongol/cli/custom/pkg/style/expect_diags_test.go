//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what expectDiags — 진단의 코드·줄·열이 기대("CSP-003 3:5")와 순서까지 같은지 본다
package style

import (
	"fmt"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// expectDiags asserts that diags are exactly want, each "CODE line:col", in order.
func expectDiags(t *testing.T, diags []diagnostic.Diagnostic, want ...string) {
	t.Helper()
	if len(diags) != len(want) {
		t.Fatalf("got %d diagnostics %v, want %v", len(diags), diags, want)
	}
	for i, d := range diags {
		if got := fmt.Sprintf("%s %d:%d", d.Code, d.Line, d.Col); got != want[i] {
			t.Errorf("diagnostic %d: %q, want %q (%s)", i, got, want[i], d.Message)
		}
	}
}
