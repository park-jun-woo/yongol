//ff:func feature=manifest type=test control=sequence
//ff:what ma09ReservedClaimKey — 예약 키(대소문자 무시)는 걸리고 일반 키와 auth 없음은 통과한다
package manifest

import "testing"

func TestMa09ReservedClaimKey(t *testing.T) {
	expectFindings(t, ma09ReservedClaimKey(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n      Type: typ:string\n      Exp: EXP:int64\n")), "backend.auth.claims.Exp", "backend.auth.claims.Type")
	expectFindings(t, ma09ReservedClaimKey(testInput(t, "kind: Project\n")))
}
