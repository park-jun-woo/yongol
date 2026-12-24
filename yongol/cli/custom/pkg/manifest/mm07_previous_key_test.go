//ff:func feature=manifest type=test control=sequence
//ff:what mm07PreviousKey — 이전 키가 현재 키와 같으면 걸린다
package manifest

import "testing"

func TestMm07PreviousKey(t *testing.T) {
	expectFindings(t, mm07PreviousKey(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm07PreviousKey(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      encrypt_key_env: A\n")))
	expectFindings(t, mm07PreviousKey(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      encrypt_key_env: A\n      encrypt_key_previous_env: B\n")))
	expectFindings(t, mm07PreviousKey(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      encrypt_key_env: A\n      encrypt_key_previous_env: A\n")), "backend.auth.mfa.encrypt_key_previous_env")
}
