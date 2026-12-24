//ff:func feature=manifest type=test control=sequence
//ff:what ma07ClaimsEmpty — 클레임이 있거나 auth가 없으면 통과, 비면 걸린다
package manifest

import "testing"

func TestMa07ClaimsEmpty(t *testing.T) {
	expectFindings(t, ma07ClaimsEmpty(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n")))
	expectFindings(t, ma07ClaimsEmpty(testInput(t, "kind: Project\n")))
	expectFindings(t, ma07ClaimsEmpty(testInput(t, "backend:\n  auth:\n    type: jwt\n")), "backend.auth.claims")
}
