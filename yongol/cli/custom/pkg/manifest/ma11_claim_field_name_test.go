//ff:func feature=manifest type=test control=sequence
//ff:what ma11ClaimFieldName — 대문자로 시작하는 식별자는 통과, 소문자·기호는 걸린다
package manifest

import "testing"

func TestMa11ClaimFieldName(t *testing.T) {
	expectFindings(t, ma11ClaimFieldName(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n      user_id: u:int64\n      bad-name: b:string\n")), "backend.auth.claims.bad-name", "backend.auth.claims.user_id")
	expectFindings(t, ma11ClaimFieldName(testInput(t, "kind: Project\n")))
}
