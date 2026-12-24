//ff:func feature=style type=test-helper control=sequence
//ff:what paExpectParse — Parse 진단이 기대 코드·위치와 같고 메시지에 msg가 들어 있는지 본다
package style

import (
	"strings"
	"testing"
)

// paExpectParse parses src as style.css, asserts the diagnostics are want
// ("CODE line:col", in order) and that some message or advice contains msg.
func paExpectParse(t *testing.T, src, msg string, want ...string) *Sheet {
	t.Helper()
	s, diags := Parse("style.css", []byte(src))
	expectDiags(t, diags, want...)
	if got := paMessages(diags); !strings.Contains(got, msg) {
		t.Errorf("messages %q do not contain %q", got, msg)
	}
	return s
}
