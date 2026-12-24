//ff:func feature=manifest type=test control=sequence
//ff:what mc02CORSIgnored — enabled가 없고 설정만 있으면 걸리고, 명시적 false나 설정 없음은 통과한다
package manifest

import "testing"

func TestMc02CORSIgnored(t *testing.T) {
	expectFindings(t, mc02CORSIgnored(testInput(t, "kind: Project\n")))
	expectFindings(t, mc02CORSIgnored(testInput(t, "backend:\n  cors: {}\n")))
	expectFindings(t, mc02CORSIgnored(testInput(t, "backend:\n  cors:\n    enabled: false\n    allow_origins: [a]\n")))
	expectFindings(t, mc02CORSIgnored(testInput(t, "backend:\n  cors:\n    enabled: true\n    allow_origins: [a]\n")))
	expectFindings(t, mc02CORSIgnored(testInput(t, "backend:\n  cors:\n    allow_origins: [a]\n")), "backend.cors")
	expectFindings(t, mc02CORSIgnored(testInput(t, "backend:\n  cors:\n    max_age: 1h\n")), "backend.cors")
}
