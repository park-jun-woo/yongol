//ff:func feature=manifest type=test control=sequence
//ff:what ma18FrontendStore — localStorage/memory 외는 걸리고 cookie는 안내를 덧붙인다
package manifest

import (
	"strings"
	"testing"
)

func TestMa18FrontendStore(t *testing.T) {
	expectFindings(t, ma18FrontendStore(testInput(t, "frontend:\n  auth:\n    store: memory\n")))
	expectFindings(t, ma18FrontendStore(testInput(t, "frontend:\n  auth:\n    store: sessionStorage\n")), "frontend.auth.store")
	f := ma18FrontendStore(testInput(t, "frontend:\n  auth:\n    store: cookie\n"))
	expectFindings(t, f, "frontend.auth.store")
	if !strings.Contains(f[0].Message, "backend.auth.mode: cookie") {
		t.Errorf("no cookie hint: %s", f[0].Message)
	}
	expectFindings(t, ma18FrontendStore(testInput(t, "frontend:\n  auth:\n    token_field: t\n")))
	expectFindings(t, ma18FrontendStore(testInput(t, "frontend:\n  lang: ts\n")))
	expectFindings(t, ma18FrontendStore(testInput(t, "kind: Project\n")))
}
