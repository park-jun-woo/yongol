//ff:func feature=manifest type=test control=sequence
//ff:what mx01Port — 범위 안은 통과, 음수와 65535 초과는 backend.http.port에서 걸린다
package manifest

import "testing"

func TestMx01Port(t *testing.T) {
	expectFindings(t, mx01Port(testInput(t, "kind: Project\n")))
	expectFindings(t, mx01Port(testInput(t, "backend:\n  http:\n    port: 0\n")))
	expectFindings(t, mx01Port(testInput(t, "backend:\n  http:\n    port: 65535\n")))
	expectFindings(t, mx01Port(testInput(t, "backend:\n  http:\n    port: 65536\n")), "backend.http.port")
	expectFindings(t, mx01Port(testInput(t, "backend:\n  http:\n    port: -1\n")), "backend.http.port")
}
