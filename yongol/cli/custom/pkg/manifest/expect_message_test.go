//ff:func feature=manifest type=test-helper control=sequence
//ff:what expectMessage — i번째 진단 메시지에 기대한 글귀가 들어 있는지 본다
package manifest

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// expectMessage asserts that diagnostic i exists and its message contains sub.
func expectMessage(t *testing.T, diags []diagnostic.Diagnostic, i int, sub string) {
	t.Helper()
	if i >= len(diags) {
		t.Fatalf("no diagnostic %d in %v", i, diags)
	}
	if !strings.Contains(diags[i].Message, sub) {
		t.Errorf("diagnostic %d message %q does not contain %q", i, diags[i].Message, sub)
	}
}
