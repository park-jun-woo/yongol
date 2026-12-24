//ff:func feature=manifest type=rule control=sequence
//ff:what mm01EncryptKeyEnv — mfa.encrypt_key_env가 비었거나 환경 변수 이름 꼴이 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mm01EncryptKeyEnv reports an empty or malformed mfa.encrypt_key_env (MFV-028).
func mm01EncryptKeyEnv(in *input) []Finding {
	m := mmBlock(in)
	if m == nil || manifestCase(policy.CheckingMFV028, map[string]any{"environment": m.EncryptKeyEnv}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.mfa.encrypt_key_env", Message: "mfa.encrypt_key_env " + quote(m.EncryptKeyEnv) + " must be an environment variable name"}}
}
