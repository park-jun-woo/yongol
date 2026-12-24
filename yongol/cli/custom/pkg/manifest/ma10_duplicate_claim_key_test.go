//ff:func feature=manifest type=test control=sequence
//ff:what ma10DuplicateClaimKey — 같은 키(대소문자 무시)의 둘째 필드부터 걸리고 서로 다른 키와 auth 없음은 통과한다
package manifest

import "testing"

func TestMa10DuplicateClaimKey(t *testing.T) {
	expectFindings(t, ma10DuplicateClaimKey(testInput(t, "backend:\n  auth:\n    claims:\n      A: id:int64\n      B: id:int64\n      C: ID:int64\n      D: x:string\n")), "backend.auth.claims.B", "backend.auth.claims.C")
	expectFindings(t, ma10DuplicateClaimKey(testInput(t, "kind: Project\n")))
}
