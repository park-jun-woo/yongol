//ff:func feature=manifest type=test control=sequence
//ff:what ma05AuthModeEnum — 허용 값·빈 값·auth 없음은 통과, 그 밖의 값은 걸린다
package manifest

import "testing"

func TestMa05AuthModeEnum(t *testing.T) {
	expectFindings(t, ma05AuthModeEnum(testInput(t, "backend:\n  auth:\n    mode: hybrid\n")))
	expectFindings(t, ma05AuthModeEnum(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma05AuthModeEnum(testInput(t, "kind: Project\n")))
	expectFindings(t, ma05AuthModeEnum(testInput(t, "backend:\n  auth:\n    mode: session\n")), "backend.auth.mode")
}
