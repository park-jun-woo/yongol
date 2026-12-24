//ff:func feature=manifest type=test control=sequence
//ff:what ms02CSRFOffBearer — csrf.enabled: false 명시를 bearer 메시지로 낸다
package manifest

import "testing"

func TestMs02CSRFOffBearer(t *testing.T) {
	expectFindings(t, ms02CSRFOffBearer(testInput(t, "backend:\n  auth:\n    mode: bearer\n    csrf:\n      enabled: false\n")), "backend.auth.csrf.enabled")
	expectFindings(t, ms02CSRFOffBearer(testInput(t, "backend:\n  auth:\n    csrf:\n      enabled: true\n")))
	expectFindings(t, ms02CSRFOffBearer(testInput(t, "kind: Project\n")))
}
