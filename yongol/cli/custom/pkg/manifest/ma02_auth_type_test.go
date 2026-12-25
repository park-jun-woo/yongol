//ff:func feature=manifest type=test control=sequence
//ff:what ma02AuthType — jwt·tongmun과 auth 없음은 통과, none·빈 값은 걸린다
package manifest

import "testing"

func TestMa02AuthType(t *testing.T) {
	expectFindings(t, ma02AuthType(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma02AuthType(testInput(t, "backend:\n  auth:\n    type: tongmun\n")))
	expectFindings(t, ma02AuthType(testInput(t, "kind: Project\n")))
	expectFindings(t, ma02AuthType(testInput(t, "backend:\n  auth:\n    type: none\n")), "backend.auth.type")
	expectFindings(t, ma02AuthType(testInput(t, "backend:\n  auth:\n    mode: bearer\n")), "backend.auth.type")
}
