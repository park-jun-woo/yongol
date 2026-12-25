//ff:func feature=openapi type=test control=sequence
//ff:what extensionMessage — 모르는 확장과 자리가 틀린 확장의 문구
package openapi

import "testing"

func TestExtensionMessage(t *testing.T) {
	if got := extensionMessage("x-yongol-a", "Info", ""); got != `unknown extension "x-yongol-a" on Info` {
		t.Errorf("unknown: %q", got)
	}
	if got := extensionMessage("x-yongol-token-type", "Schema", "Operation"); got != `extension "x-yongol-token-type" belongs on Operation, not Schema` {
		t.Errorf("misplaced: %q", got)
	}
	if got := extensionMessage("x-yongol-observe", "Operation", "T"); got != `extension "x-yongol-observe" belongs on the document root, not Operation` {
		t.Errorf("misplaced root extension: %q", got)
	}
}
