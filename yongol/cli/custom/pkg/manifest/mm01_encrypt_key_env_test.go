//ff:func feature=manifest type=test control=sequence
//ff:what mm01EncryptKeyEnv — 비었거나 이름 꼴이 아니면 걸린다(enabled: false여도), mfa 없으면 없음
package manifest

import "testing"

func TestMm01EncryptKeyEnv(t *testing.T) {
	expectFindings(t, mm01EncryptKeyEnv(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm01EncryptKeyEnv(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, mm01EncryptKeyEnv(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      encrypt_key_env: MFA_KEY\n")))
	expectFindings(t, mm01EncryptKeyEnv(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      enabled: false\n")), "backend.auth.mfa.encrypt_key_env")
	expectFindings(t, mm01EncryptKeyEnv(testInput(t, "backend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      encrypt_key_env: 1bad\n")), "backend.auth.mfa.encrypt_key_env")
}
