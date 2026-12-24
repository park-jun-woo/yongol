//ff:func feature=style type=test-helper control=sequence
//ff:what bdBasis — 첫 진단의 Basis(줄바꿈으로 이음)에 기대한 조각이 들어 있는지 본다(진단이 없으면 보지 않음)
package style

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// bdBasis asserts that the Basis of diags[0], joined by newlines, contains
// part. No diagnostics asserts nothing.
func bdBasis(t *testing.T, diags []diagnostic.Diagnostic, part string) {
	t.Helper()
	if len(diags) > 0 && !strings.Contains(strings.Join(diags[0].Basis, "\n"), part) {
		t.Errorf("basis of %v = %q, want it to contain %q", diags[0], diags[0].Basis, part)
	}
}
