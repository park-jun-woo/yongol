//ff:func feature=style type=test-helper control=sequence
//ff:what bdMessage — 진단 i번째의 문구에 기대한 조각이 들어 있는지 본다(조각이 비면 보지 않음)
package style

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// bdMessage asserts that diags[i].Message contains part. An empty part
// asserts nothing.
func bdMessage(t *testing.T, diags []diagnostic.Diagnostic, i int, part string) {
	t.Helper()
	if part == "" {
		return
	}
	if i >= len(diags) || !strings.Contains(diags[i].Message, part) {
		t.Errorf("diagnostic %d of %v: message does not contain %q", i, diags, part)
	}
}
