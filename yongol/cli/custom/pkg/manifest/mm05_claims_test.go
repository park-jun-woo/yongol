//ff:func feature=manifest type=test control=sequence
//ff:what mm05Claims — 사용자 키·역할 키를 못 정하거나 명시 클레임이 틀리면 걸린다
package manifest

import "testing"

func TestMm05Claims(t *testing.T) {
	expectFindings(t, mm05Claims(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm05Claims(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      required_roles: [admin]\n")))
	expectFindings(t, mm05Claims(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      account_claim: nope\n      user_id_claim: id\n")), "backend.auth.mfa.account_claim")
	bare := "backend:\n  auth:\n    type: jwt\n    claims: {Name: \"name:string\"}\n    mfa:\n      required_roles: [\"*\"]\n"
	expectFindings(t, mm05Claims(testInput(t, bare)), "backend.auth.mfa.user_id_claim", "backend.auth.mfa.role_claim")
}
