//ff:func feature=manifest type=test control=sequence
//ff:what mfe03EnabledMissing — 블록 없음·빈 블록·enabled 없는 블록은 걸리고, true·false로 적으면 통과
package manifest

import "testing"

func TestMfe03EnabledMissing(t *testing.T) {
	expectFindings(t, mfe03EnabledMissing(testInput(t, "kind: Project\n")), "frontend.enabled")
	expectFindings(t, mfe03EnabledMissing(testInput(t, "frontend: {}\n")), "frontend.enabled")
	expectFindings(t, mfe03EnabledMissing(testInput(t, "frontend:\n  lang: typescript\n  framework: react\n")), "frontend.enabled")
	expectFindings(t, mfe03EnabledMissing(testInput(t, "frontend:\n  enabled: true\n")))
	expectFindings(t, mfe03EnabledMissing(testInput(t, "frontend:\n  enabled: false\n")))
}
