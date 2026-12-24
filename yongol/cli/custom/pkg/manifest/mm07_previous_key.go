//ff:func feature=manifest type=rule control=sequence
//ff:what mm07PreviousKey — encrypt_key_previous_env가 비지 않고 encrypt_key_env와 같으면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mm07PreviousKey reports a previous key variable equal to the current one (MFL-010).
func mm07PreviousKey(in *input) []Finding {
	m := mmBlock(in)
	if m == nil || !manifestCase(policy.CheckingMFL010, map[string]any{"previous": m.EncryptKeyPreviousEnv, "current": m.EncryptKeyEnv}) {
		return nil
	}
	return []Finding{{Path: "backend.auth.mfa.encrypt_key_previous_env", Message: "mfa.encrypt_key_previous_env " + quote(m.EncryptKeyPreviousEnv) + " equals encrypt_key_env; rotation needs a different previous key"}}
}
