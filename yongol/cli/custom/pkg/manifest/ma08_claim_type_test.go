//ff:func feature=manifest type=test control=sequence
//ff:what ma08ClaimType — 허용 타입은 통과, 타입 없음과 모르는 타입은 클레임 경로에서 걸린다
package manifest

import "testing"

func TestMa08ClaimType(t *testing.T) {
	expectFindings(t, ma08ClaimType(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n      Roles: roles:[]string\n      U: u:uuid\n      A: a:string\n      B: b:bool\n      C: c:int32\n")))
	expectFindings(t, ma08ClaimType(testInput(t, "kind: Project\n")))
	expectFindings(t, ma08ClaimType(testInput(t, "backend:\n  auth:\n    claims:\n      Email: email\n      ID: id:int\n")), "backend.auth.claims.Email", "backend.auth.claims.ID")
}
