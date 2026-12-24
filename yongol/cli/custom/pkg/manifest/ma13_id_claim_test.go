//ff:func feature=manifest type=test control=sequence
//ff:what ma13IDClaim — ID 클레임이 없으면 걸리고 있거나 claims가 비었거나 auth가 없으면 통과
package manifest

import "testing"

func TestMa13IDClaim(t *testing.T) {
	expectFindings(t, ma13IDClaim(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n")))
	expectFindings(t, ma13IDClaim(testInput(t, "backend:\n  auth:\n    claims:\n      Email: email:string\n")), "backend.auth.claims.ID")
	expectFindings(t, ma13IDClaim(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, ma13IDClaim(testInput(t, "kind: Project\n")))
}
