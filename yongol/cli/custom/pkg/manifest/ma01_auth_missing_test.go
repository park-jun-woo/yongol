//ff:func feature=manifest type=test control=sequence
//ff:what ma01AuthMissing — auth가 있으면 통과, 없으면 backend.auth에서 걸린다
package manifest

import "testing"

func TestMa01AuthMissing(t *testing.T) {
	expectFindings(t, ma01AuthMissing(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma01AuthMissing(testInput(t, "kind: Project\n")), "backend.auth")
}
